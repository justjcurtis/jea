/*
Copyright © 2025 Jacson Curtis <justjcurtis@gmail.com>
*/
package main

import (
	"fmt"
	"jea/prebuilt"
	"time"
)

func clearTerminal() {
	fmt.Print("\033[H\033[2J")
}
func sleep(ms int) {
	time.Sleep(time.Duration(ms) * time.Millisecond)
}

func printMug() {
	mug := `⢀⣤⣤⣤⣤⣤⣶⣶⣶⣶⣶⣤⣤⣤⣴⣶⣶⣶⣶⣶⣶⣶⣶⣤⣤⣤⣤⣤⣤⣤⣤⣀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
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
	fmt.Println(mug)
}

func main() {
	steam := prebuilt.NewSteam(32, 7, 300)
	steam.Init()
	//ticker
	ticker := time.NewTicker(100 * time.Millisecond)
	for {
		<-ticker.C
		clearTerminal()
		steam.Update()
		result := steam.Display()
		fmt.Print(result)
		printMug()
	}
}
