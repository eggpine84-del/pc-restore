package main

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"os"

	"pc_restore/internal/app"
)

func main() {
	exitCode := 0
	deps := app.DefaultDeps(os.Stdin, os.Stdout)
	if err := app.Run(context.Background(), deps); err != nil {
		slog.Error("pc_restore 실행 실패", "error", err)
		exitCode = 1
	}
	fmt.Print("종료하려면 Enter 키를 누르십시오...")
	line, readErr := bufio.NewReader(os.Stdin).ReadString('\n')
	if readErr != nil && len(line) == 0 && exitCode == 0 {
		exitCode = 0
	}
	if exitCode != 0 {
		os.Exit(exitCode)
	}
}
