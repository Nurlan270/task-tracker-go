package templates

type DailyReportData struct {
	UserName string

	UncompletedTasks []string
	CompletedTasks   []string

	UncompletedCount int
	CompletedCount   int
}
