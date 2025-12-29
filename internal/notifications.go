package internal

import (
	"fmt"
	"log"
	"os/exec"
)

type Notification interface {
	notify() error
}

type NativeNotification struct {
	Link string
}

func (n NativeNotification) notify() error {
    go exec.Command("paplay", "/usr/share/sounds/freedesktop/stereo/complete.oga").Run() // TODO Use a more appropriate sound
    
    cmd := exec.Command("zenity",
        "--question",
        "--title=Read Later Reminder",
        "--text="+fmt.Sprintf("Time to open:\n\n%s", n.Link),
        "--ok-label=Open Link",
        "--cancel-label=Dismiss",
        "--width=400",
    )
    
    err := cmd.Run()
    if err == nil {
		log.Println("Command executed")
        exec.Command("xdg-open", n.Link).Start()
    }
    return nil
}

func NewNativeNotification(link string) NativeNotification {
	return NativeNotification{Link: link}
}
