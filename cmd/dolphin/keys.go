package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// secretEnvKeys are the secrets key:generate fills in.
var secretEnvKeys = []string{"APP_KEY", "JWT_SECRET", "SESSION_KEY"}

// randomSecret returns a URL-safe random string encoding n bytes of entropy.
func randomSecret(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// setEnvValues sets KEY=value lines in dotenv content, replacing existing
// assignments and appending missing ones. Other lines are left untouched.
func setEnvValues(content string, values map[string]string, order []string) string {
	lines := strings.Split(content, "\n")
	seen := map[string]bool{}
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		for _, key := range order {
			if strings.HasPrefix(trimmed, key+"=") {
				lines[i] = key + "=" + values[key]
				seen[key] = true
			}
		}
	}
	out := strings.Join(lines, "\n")
	for _, key := range order {
		if seen[key] {
			continue
		}
		if out != "" && !strings.HasSuffix(out, "\n") {
			out += "\n"
		}
		out += key + "=" + values[key] + "\n"
	}
	return out
}

func keyGenerate(cmd *cobra.Command, args []string) {
	show, _ := cmd.Flags().GetBool("show")
	envFile, _ := cmd.Flags().GetString("env")

	values := map[string]string{}
	for _, key := range secretEnvKeys {
		secret, err := randomSecret(32)
		if err != nil {
			fmt.Fprintln(os.Stderr, "❌ Failed to generate key:", err)
			os.Exit(1)
		}
		values[key] = secret
	}

	if show {
		for _, key := range secretEnvKeys {
			fmt.Printf("%s=%s\n", key, values[key])
		}
		return
	}

	existing, err := os.ReadFile(envFile)
	if err != nil && !os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr, "❌ Failed to read", envFile+":", err)
		os.Exit(1)
	}
	updated := setEnvValues(string(existing), values, secretEnvKeys)
	if err := os.WriteFile(envFile, []byte(updated), 0600); err != nil {
		fmt.Fprintln(os.Stderr, "❌ Failed to write", envFile+":", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Wrote %s to %s\n", strings.Join(secretEnvKeys, ", "), envFile)
	fmt.Println("   Existing sessions and tokens signed with the old keys are now invalid.")
}
