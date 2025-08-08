/*
Copyright © 2025 Jacson Curtis <justjcurtis@gmail.com>
*/
package main

import (
	"fmt"
	"github.com/justjcurtis/jea/prebuilt"
	"time"
)

func clearTerminal() {
	fmt.Print("\033[H\033[2J")
}
func sleep(ms int) {
	time.Sleep(time.Duration(ms) * time.Millisecond)
}

var mug = `⢀⣤⣤⣤⣤⣤⣶⣶⣶⣶⣶⣤⣤⣤⣴⣶⣶⣶⣶⣶⣶⣶⣶⣤⣤⣤⣤⣤⣤⣤⣤⣀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
⣿⣿⠛⠛⠛⠛⠛⠛⠛⠛⠛⠛⠛⠛⠛⠛⠛⠛⠛⠛⠛⠛⠛⠛⠛⠛⠛⠛⢛⣯⣭⣿⡇⠀⠀⣀⣀⣀⣀⠀⠀⠀⠀
⣿⣿⠀⠀⢠⣤⣀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢀⠀⠀⠈⣀⣈⣿⣧⡶⠛⠛⠛⠛⠻⣿⣶⡄⠀
⣿⣿⠀⠀⣾⡏⢻⡇⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠈⠛⠛⣉⣭⣭⣿⣧⣤⣶⣶⣶⣤⡀⠀⢻⣿⡄
⣿⣿⡇⠀⣿⡇⢸⡇⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣤⣤⣤⣤⣼⣿⡿⠁⠀⠀⠉⢿⣷⠀⢸⣿⡇
⠹⣿⣧⠀⢿⣇⢸⣷⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠉⠉⠉⢹⣿⡇⠀⠀⠀⣠⣿⡟⢀⣿⣿⠃
⠀⢸⣿⣆⠘⣿⣿⣿⡄⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠛⠿⠷⢺⣿⣿⣀⣠⣴⣾⡿⠟⣠⣾⣿⠏⠀
⠀⠀⢿⣿⣆⠹⣿⣿⣧⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠠⣤⣤⣴⣾⣿⡟⠻⠛⠛⣉⣤⣾⣿⡿⠁⠀⠀
⠀⠀⠘⣿⣿⣦⠘⠿⣿⣧⡀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢠⣿⣿⣿⣶⣶⣶⣿⣿⡿⠟⠉⠀⠀⠀⠀
⠀⠀⠀⠘⢿⣿⣷⣄⠀⠉⠤⣤⣀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠒⠾⠿⣿⣿⣿⡿⠋⠉⠛⠛⠋⠉⠀⠀⠀⠀⠀⠀⠀⠀
⠀⠀⠀⠀⠈⢻⣿⣿⣷⣤⡈⠷⠿⠂⠀⠀⠀⠀⠀⢤⣤⣤⣀⣠⣶⣿⣿⣿⣤⣄⡀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
⠀⣠⣾⣿⣿⠿⠿⠿⣿⣿⣿⣿⣶⣤⣤⣤⣤⣤⣤⣶⣿⣿⣿⡿⠟⠉⠛⣿⣿⢿⣿⣦⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
⠀⢿⣿⣅⣀⠀⠀⠀⠀⠀⠈⠉⠉⠉⠛⠛⠻⠟⠛⠛⠋⠉⠁⠀⠀⠀⣙⣛⣿⣿⣿⡟⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
⠀⠈⠙⠻⠿⠿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠿⠟⠉⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
`

func main() {
	steam := prebuilt.NewSteam(32, 7, 320)
	steam.Init()
	//ticker
	ticker := time.NewTicker(125 * time.Millisecond)
	for {
		<-ticker.C
		clearTerminal()
		steam.Update()
		result := steam.Display()
		fmt.Print(result)
		fmt.Print(mug)
	}
}
