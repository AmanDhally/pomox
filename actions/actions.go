// Package actions provides functionality to run post actions after a task is completed.
package actions

import (
	"context"
	"log"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/AmanDhally/pomox/config"
	"github.com/gen2brain/beeep"
)

var CommandTimeout = 5 * time.Second

// RunPostActions sends task notification, plays sound, and runs post commands using goroutines.
// Returns a wait group to wait for their completion.
func RunPostActions(ctx context.Context, task config.Task) *sync.WaitGroup {
	var wg sync.WaitGroup

	wg.Go(func() {
		sendNotification(task.Notification)
	})

	wg.Go(func() {
		playSound(config.C.Sound)
	})

	wg.Go(func() {
		runPostCommands(ctx, task.Then)
	})

	return &wg
}

// sends a notification using the beeep package
func sendNotification(notification config.Notification) {
	if !notification.Enabled {
		log.Println("notification disabled")
		return
	}

	log.Println("sending notification")

	// use the embedded icon
	var icon any = config.Icon

	// if the user has specified an icon
	// use that instead
	if len(notification.Icon) > 0 {
		icon = notification.Icon
	}

	var err error
	if notification.Urgent {
		err = beeep.Alert(notification.Title, notification.Message, icon)
	} else {
		err = beeep.Notify(notification.Title, notification.Message, icon)
	}

	if err != nil {
		log.Println("failed to send notification:", err)
	}
}

// playSound plays a chime sound when a session ends.
// Uses a user-specified file or falls back to a platform system sound.
func playSound(sound config.Sound) {
	if !sound.Enabled {
		log.Println("sound disabled")
		return
	}

	var cmd *exec.Cmd

	if sound.File != "" {
		cmd = platformPlayer(sound.File)
	} else {
		cmd = defaultSound()
	}

	if cmd == nil {
		log.Println("no sound player available for this platform")
		return
	}

	log.Println("playing sound:", cmd.Args)
	if err := cmd.Run(); err != nil {
		log.Println("failed to play sound:", err)
	}
}

func defaultSound() *exec.Cmd {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("afplay", "/System/Library/Sounds/Glass.aiff")
	case "linux":
		return exec.Command("paplay", "/usr/share/sounds/freedesktop/stereo/complete.oga")
	default:
		return nil
	}
}

func platformPlayer(file string) *exec.Cmd {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("afplay", file)
	case "linux":
		return exec.Command("paplay", file)
	default:
		return nil
	}
}

// runs the post commands specified in the task
func runPostCommands(ctx context.Context, cmds [][]string) {
	log.Println("running post commands")

	for _, cmd := range cmds {
		c := exec.CommandContext(ctx, cmd[0], cmd[1:]...)

		if err := c.Run(); err != nil {
			// TODO: show error message
			log.Printf("failed to run command '%q': %v\n", cmd, err)
		}
	}
}
