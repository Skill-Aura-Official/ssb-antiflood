package main

import (
	"fmt"
	flood "github.com/Skill-Aura-Official/ssb-antiflood"
	"time"
)

func main() {
	limit, err := flood.New(1, time.Minute, 100)
	if err != nil {
		panic(err)
	}
	for i := 0; i < 2; i++ {
		wait, err := limit.Allow(-10, 7)
		if err != nil {
			panic(err)
		}
		fmt.Println(wait == 0) // true, then false
	}
}
