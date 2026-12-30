package main

import (
	"errors"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/jerry12122/mail-sender/internal/mailer"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// passwordEnv keeps the password out of the process list and shell history.
const passwordEnv = "MAIL_SENDER_PASSWORD"

var (
	configFile    string
	senderEmail   string
	receiverEmail string
	emailSubject  string
	emailBody     string
)

var rootCmd = &cobra.Command{
	Use:           "mail-sender",
	Short:         "A CLI tool to send emails using SMTP",
	Version:       version(),
	SilenceUsage:  true,
	SilenceErrors: true, // main prints the error
	RunE: func(cmd *cobra.Command, args []string) error {
		return sendEmail()
	},
}

var helpCmd = &cobra.Command{
	Use:   "help",
	Short: "Display help for the mail-sender command",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Root().Help()
	},
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&configFile, "config", "c", "", "Path to the config file")
	rootCmd.Flags().StringP("host", "H", "", "SMTP host address")
	rootCmd.Flags().IntP("port", "P", 0, "SMTP port number (465 uses implicit TLS)")
	rootCmd.Flags().StringP("user", "u", "", "SMTP username (leave empty to skip authentication)")
	rootCmd.Flags().StringP("password", "p", "", "SMTP password (prefer the "+passwordEnv+" environment variable)")
	rootCmd.Flags().StringVarP(&senderEmail, "from", "f", "", "Sender's email address")
	rootCmd.Flags().StringVarP(&receiverEmail, "to", "t", "", "Receiver's email address")
	rootCmd.Flags().StringVarP(&emailSubject, "subject", "s", "", "Email subject")
	rootCmd.Flags().StringVarP(&emailBody, "body", "b", "", "Email body")
	rootCmd.Flags().Bool("use-starttls", false, "Require STARTTLS; fail if the server does not support it")

	for _, name := range []string{"from", "to", "subject", "body"} {
		must(rootCmd.MarkFlagRequired(name))
	}

	// Precedence: flag, then environment variable, then config file.
	for key, name := range map[string]string{
		"smtp.host":         "host",
		"smtp.port":         "port",
		"smtp.user":         "user",
		"smtp.password":     "password",
		"smtp.use_starttls": "use-starttls",
	} {
		must(viper.BindPFlag(key, rootCmd.Flags().Lookup(name)))
	}
	must(viper.BindEnv("smtp.password", passwordEnv))

	rootCmd.AddCommand(helpCmd)
	rootCmd.SetHelpCommand(helpCmd) // replaces the default one
}

// must panics on errors that can only come from a typo in a flag name.
func must(err error) {
	if err != nil {
		panic(err)
	}
}

// version is the Git tag that Go records in the binary at build time.
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		return info.Main.Version
	}
	return "unknown"
}

func sendEmail() error {
	// Load config from file if provided
	if configFile != "" {
		viper.SetConfigFile(configFile)
		if err := viper.ReadInConfig(); err != nil {
			return fmt.Errorf("reading config file: %w", err)
		}
	}

	server := mailer.Server{
		Host:            viper.GetString("smtp.host"),
		Port:            viper.GetInt("smtp.port"),
		User:            viper.GetString("smtp.user"),
		Password:        viper.GetString("smtp.password"),
		RequireStartTLS: viper.GetBool("smtp.use_starttls"),
	}
	server.ImplicitTLS = server.Port == 465
	if server.Host == "" || server.Port == 0 {
		return errors.New("SMTP host and port are required (use --host/--port or --config)")
	}

	msg, err := mailer.NewMessage(senderEmail, receiverEmail, emailSubject, emailBody)
	if err != nil {
		return err
	}
	if err := server.Send(msg); err != nil {
		return fmt.Errorf("sending email: %w", err)
	}

	fmt.Println("Email sent successfully!")
	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
