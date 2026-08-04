package fix

import "os"

// FixLogRedirect redirects sensitive log output (like token refresh)
// to stderr instead of stdout to prevent credential leakage in
// command output that may be captured by CI/CD pipelines.
func LogSensitive(msg string) {
    os.Stderr.WriteString(msg + "\n")
}
