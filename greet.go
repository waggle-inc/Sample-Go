package main

import (
	"log"
	"os"

	"github.com/rollout/rox-go/v6/server"
)

type GreetFlags struct {
	ShowPersonalizedGreeting server.RoxFlag
}

var greetFlags = &GreetFlags{
	ShowPersonalizedGreeting: server.NewRoxFlag(false),
}

func init() {
	sdkKey := os.Getenv("FM_SDK_KEY")
	if sdkKey == "" {
		return
	}
	rox := server.NewRox()
	rox.RegisterWithEmptyNamespace(greetFlags)
	<-rox.Setup(sdkKey, server.NewRoxOptions(server.RoxOptionsBuilder{}))
	log.Println(GreetUser("Alice"))
}

func GreetUser(name string) string {
	if greetFlags.ShowPersonalizedGreeting.IsEnabled(nil) {
		return "Hello, " + name + "!"
	}
	return "Hello, World!"
}
