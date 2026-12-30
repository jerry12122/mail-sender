package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

// Flags beat the environment variable, which beats the config file.
func TestSettingPrecedence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("smtp:\n  host: file\n  port: 587\n  password: file\n  use_starttls: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	viper.SetConfigFile(path)
	if err := viper.ReadInConfig(); err != nil {
		t.Fatal(err)
	}
	check := func(want string) {
		t.Helper()
		if got := viper.GetString("smtp.password"); got != want {
			t.Errorf("password = %q, want %q", got, want)
		}
	}
	check("file")
	t.Setenv(passwordEnv, "env")
	check("env")
	if err := rootCmd.Flags().Set("password", "flag"); err != nil {
		t.Fatal(err)
	}
	check("flag")
	if viper.GetString("smtp.host") != "file" || viper.GetInt("smtp.port") != 587 || !viper.GetBool("smtp.use_starttls") {
		t.Error("settings without a flag must come from the config file")
	}
}

func TestHelpListsFlags(t *testing.T) {
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{"help"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "--use-starttls") {
		t.Errorf("flags missing from help:\n%s", out.String())
	}
}
