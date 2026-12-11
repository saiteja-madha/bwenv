// Command bwsenv provides app-scoped environments backed by Bitwarden Secrets Manager.
package main

import (
	"os"

	"bwsenv/cmd"
)

func main() {
	os.Exit(cmd.Execute())
}
