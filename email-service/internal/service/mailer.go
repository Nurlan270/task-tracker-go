package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Nurlan270/task-tracker-go/common/closer"
	"github.com/Nurlan270/task-tracker-go/common/logger"
	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/Nurlan270/task-tracker-go/email-service/internal/entity"
	"github.com/Nurlan270/task-tracker-go/email-service/internal/kafka"
	"github.com/Nurlan270/task-tracker-go/email-service/internal/templates"
	"github.com/Nurlan270/task-tracker-go/email-service/internal/templates/renderer"

	ctxlib "github.com/Nurlan270/task-tracker-go/common/context"
	taskV1 "github.com/Nurlan270/task-tracker-go/protos/gen/proto/task/v1"
	userV1 "github.com/Nurlan270/task-tracker-go/protos/gen/proto/user/v1"
	mj "github.com/mailjet/mailjet-apiv3-go/v4"
	cron "github.com/netresearch/go-cron"
)

type ProcessedEventRepository interface {
	CreateIfNotExists(ctx context.Context, id uuid.UUID) (bool, error)
}

type MailerService struct {
	mjClient           *mj.Client
	kfkClient          *kgo.Client
	evDispatcher       *kafka.Dispatcher
	taskService        taskV1.TaskServiceClient
	userService        userV1.UserServiceClient
	emailRenderer      *renderer.EmailRenderer
	db                 *gorm.DB
	processedEventRepo ProcessedEventRepository
	senderEmail        string
}

func NewMailerService(
	mjClient *mj.Client,
	kfkClient *kgo.Client,
	evDispatcher *kafka.Dispatcher,
	taskService taskV1.TaskServiceClient,
	userService userV1.UserServiceClient,
	emailRenderer *renderer.EmailRenderer,
	db *gorm.DB,
	processedEventRepo ProcessedEventRepository,
	senderEmail string,
) *MailerService {
	return &MailerService{
		mjClient:           mjClient,
		kfkClient:          kfkClient,
		evDispatcher:       evDispatcher,
		taskService:        taskService,
		userService:        userService,
		emailRenderer:      emailRenderer,
		db:                 db,
		processedEventRepo: processedEventRepo,
		senderEmail:        senderEmail,
	}
}

// StartMidnightSender starts midnight sender, which will send email to user
// about uncompleted tasks and general progress of the day by the midnight.
func (s *MailerService) StartMidnightSender(ctx context.Context) { //nolint:gocyclo
	log := logger.Get().SetOp("service.mailer.StartMidnightSender")

	log.Info("Starting midnight sender")

	c := cron.New(cron.WithContext(ctx))

	_, err := c.AddJob("@daily", cron.FuncJobWithContext(func(ctx context.Context) {
		select {
		case <-ctx.Done():
			log.Info("Shutting down midnight sender")
			return

		default:
			//	Get a list of users
			usersList, err := s.userService.GetAllUsers(ctx, nil)
			if err != nil {
				log.Error("failed to get list of user ids", zap.Error(err))
				return
			}

			ids := make([]uint64, 0, len(usersList.GetUsers()))
			for _, u := range usersList.GetUsers() {
				ids = append(ids, u.Id)
			}

			//	Get a list of tasks associated with list of user ids
			tasksList, err := s.taskService.ListByUserIDs(ctx, &taskV1.ListByUserIDsRequest{
				Ids:   ids,
				Types: []taskV1.TaskType{taskV1.TaskType_UNCOMPLETED, taskV1.TaskType_COMPLETED},
			})
			if err != nil {
				log.Error("failed to list tasks", zap.Error(err))
				return
			}

			users := make([]entity.User, 0, len(usersList.GetUsers()))

			userIndex := make(map[uint64]int, len(usersList.GetUsers()))

			//	Store user indexes
			for _, u := range usersList.GetUsers() {
				userIndex[u.Id] = len(users)

				users = append(users, entity.User{
					Name:  u.Name,
					Email: u.Email,
					Tasks: make([]entity.Task, 0),
				})
			}

			for _, t := range tasksList.GetTasks() {
				//	Check whether user with this task id exists
				idx, ok := userIndex[t.UserId]
				if !ok {
					continue
				}

				var completedAt *time.Time

				if t.CompletedAt != nil {
					cat := t.CompletedAt.AsTime()
					completedAt = &cat
				}

				users[idx].Tasks = append(users[idx].Tasks, entity.Task{
					Title:       t.Title,
					CreatedAt:   t.CreatedAt.AsTime(),
					CompletedAt: completedAt,
				})
			}

			messageEnvelopes := make([]mj.InfoMessagesV31, 0, len(usersList.GetUsers()))
			for _, u := range users {
				if len(u.Tasks) == 0 {
					continue // Skip report generation if a user does not have any tasks
				}

				htmlPart, err := s.getEmailHTMLPart(&u)
				if err != nil {
					log.Error("failed to get email html part", zap.Error(err))

					// If one of the mail generation's failed, it should not stop other generations
					continue
				}

				messageEnvelopes = append(messageEnvelopes, mj.InfoMessagesV31{
					From: &mj.RecipientV31{
						Email: s.senderEmail,
						Name:  "Task Tracker",
					},
					To: &mj.RecipientsV31{
						mj.RecipientV31{
							Email: u.Email,
							Name:  u.Name,
						},
					},
					Subject:  "Daily Summary",
					HTMLPart: htmlPart,
				})
			}

			_, err = s.mjClient.SendMailV31(&mj.MessagesV31{
				Info: messageEnvelopes,
			})
			if err != nil {
				log.Error("failed to send daily reports", zap.Error(err))
				return
			}

			log.Info("Daily reports sent successfully")
		}
	}))
	if err != nil {
		panic(fmt.Errorf("failed to add job: %w", err))
	}

	c.Start()

	closer.Add("cron / Midnight sender", func(_ context.Context) error {
		if !c.StopWithTimeout(2 * time.Second) {
			return errors.New("cron: midnight sender does not stop gracefully")
		}

		return nil
	})
}

// StartEventSender starts Kafka event sender, which will consume events
// from Kafka and send appropriate email to user on specific event.
func (s *MailerService) StartEventSender(ctx context.Context) {
	log := logger.Get().SetOp("service.mailer.StartEventSender")

	log.Info("Starting event sender")

	go func() {
		defer log.Info("Event sender has been stopped")

		for {
			if ctx.Err() != nil {
				log.Info("Shutting down event sender")
				return
			}

			fetches := s.kfkClient.PollFetches(ctx)

			if ctx.Err() != nil {
				log.Info("Shutting down event sender")
				return
			}

			if errs := fetches.Errors(); len(errs) > 0 {
				log.Error("failed to fetch records from Kafka", zap.Any("errors", errs))
				//	We will not break here as some of the fetched
				//	partitions can have NO errors and should be processed
			}

			fetches.EachPartition(func(p kgo.FetchTopicPartition) {
				for _, record := range p.Records {
					// fixme: everything within this loop should be moved to
					//  separate service method and called from here
					if ctx.Err() != nil {
						return // context canceled, exit
					}

					var event kafka.EventEnvelope

					//	Deserialize record into event
					if err := json.Unmarshal(record.Value, &event); err != nil {
						log.Error("failed to deserialize event", zap.Error(err))

						//	Do not commit this offset
						return
					}

					//	Dispatch event
					if err := s.dispatchEvent(ctx, &event); err != nil {
						log.Error("failed to dispatch event", zap.Error(err))

						//	Do not handle later offsets in this partition
						return
					}

					// Commit only after successful processing
					if err := s.kfkClient.CommitRecords(ctx, record); err != nil {
						log.Error("failed to commit Kafka offset", zap.Error(err))
						return
					}
				}
			})
		}
	}()
}

func (s *MailerService) dispatchEvent(ctx context.Context, event *kafka.EventEnvelope) error {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		txCtx := ctxlib.NewTXCtx(ctx, tx)

		//	Check whether the event was already created/dispatched
		created, err := s.processedEventRepo.CreateIfNotExists(txCtx, event.ID)
		if err != nil {
			return fmt.Errorf("create processed event: %w", err)
		}

		if created {
			//	Event was just created, it was not dispatched yet
			//	Dispatch event using the appropriate handler
			if err = s.evDispatcher.Dispatch(txCtx, event); err != nil {
				return fmt.Errorf("dispatch event: %w", err)
			}
		}

		//	Commit transaction
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to handle record: %w", err)
	}

	return nil
}

// fixme: this method should not be here, it should be moved to some other part of the app
//
//	which determines which email template to pick based on event information
func (s *MailerService) getEmailHTMLPart(user *entity.User) (string, error) {
	uncompletedTasks := make([]string, 0)
	completedTasks := make([]string, 0)

	for _, task := range user.Tasks {
		if task.CompletedAt != nil {
			completedTasks = append(completedTasks, task.Title)
		} else {
			uncompletedTasks = append(uncompletedTasks, task.Title)
		}
	}

	const tmplPrefix = "daily_report_" // prefix of HTML templates

	const listLimit = 10 // max shown number of items

	var (
		tmplName string
		data     templates.DailyReportData
	)

	data.UserName = user.Name
	data.CompletedCount = len(completedTasks)
	data.UncompletedCount = len(uncompletedTasks)

	switch {
	case data.CompletedCount > 0 && data.UncompletedCount > 0:
		tmplName = "mixed.html"
	case data.CompletedCount > 0:
		tmplName = "completed.html"
	case data.UncompletedCount > 0:
		tmplName = "uncompleted.html"
	default:
		panic("no matching template exists")
	}

	data.CompletedTasks = completedTasks[:min(len(completedTasks), listLimit)]
	data.UncompletedTasks = uncompletedTasks[:min(len(uncompletedTasks), listLimit)]

	html, err := s.emailRenderer.Render(tmplPrefix+tmplName, data)
	if err != nil {
		return "", err
	}

	return html, nil
}
