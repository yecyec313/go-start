package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	wd, _ := os.Getwd()
	root := filepath.Dir(wd)

	fmt.Println("═══ MAIN 1 ═══")
	runIn(root) // اول main1، تمام

	fmt.Println("\n═══ MAIN 2 ═══")
	runIn(filepath.Join(root, "FunctionalOptionsPattern")) // بعد main2
}

func runIn(dir string) {
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()
}
