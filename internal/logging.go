package internal

import "fmt"

// Infof writes an informational message to standard output.
//
// Traefik logs what a plugin writes to standard output at debug level and
// what it writes to standard error at error level. log.Printf always writes
// to standard error, so every message sent through it shows up as an error in
// the Traefik log. Use Infof for messages that do not report a problem and
// keep log.Printf for warnings and errors.
//
// Infof uses fmt.Printf on purpose: under Yaegi, fmt.Printf is bound to the
// output Traefik assigns to the plugin, while os.Stdout is not.
func Infof(format string, args ...interface{}) {
	fmt.Printf(format+"\n", args...)
}
