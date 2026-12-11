package mailjet

type Config struct {
	Sender  string `env:"MAILJET_SENDER"  env-required:"true" yaml:"sender"`
	Public  string `env:"MAILJET_PUBLIC"  env-required:"true" yaml:"public"`
	Private string `env:"MAILJET_PRIVATE" env-required:"true" yaml:"private"`
}
