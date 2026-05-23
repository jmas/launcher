//go:build unix || windows

// Лаунчер меню (Raylib): type "navigation" — меню; будь-який інший type — runners/<type>.sh.
// Документація: docs/content.md, docs/runners.md
// Збірка: CGO_ENABLED=1 go build -o launcher ./src  або  ./build.sh
// Запуск: ./run.sh  або  ./launcher content/menu.json

package main

import "runtime"

func main() {
	runtime.LockOSThread()
	runLauncher()
}
