package utils

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Clock struct {
	Stop chan struct {}
	CountDown string
	mu sync.Mutex
	running bool
}

var currentDuration = 0

func SetDuration(duration int) {
	currentDuration = duration
}

func FormatCountDownToTimeStamp(countDown string) int {
	parts := strings.Split(countDown, ":")

	if len(parts) != 3 {
		return 0
	}

	hours, hourError := strconv.Atoi(parts[0])

	if hourError != nil {
		return 0
	}

	minutes, minutesError := strconv.Atoi(parts[1])

	if minutesError != nil {
		return 0
	}

	seconds, secondsError := strconv.Atoi(parts[2])

	if secondsError != nil {
		return 0
	}

	totalSeconds := (hours * 3600) + (minutes * 60) + seconds

	return totalSeconds
}

func FormatDuration(seconds int) string {
	hours := seconds / 3600
	minutes := (seconds % 3600) / 60
	seconds = seconds % 60

	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
}

func NewClock() *Clock {
	return &Clock{
		Stop: make(chan struct {}, 1),
		CountDown: "04:00:00",
		mu: sync.Mutex{},
	}
}

func StartCountDown(clock *Clock, duration int) {
	clock.mu.Lock()
	defer clock.mu.Unlock()

	if clock.running {
		fmt.Println("Clock is Already Running")
		return
	}

	clock.running = true

	ticker := time.NewTicker(1 * time.Second)

	for range ticker.C {
		clock.CountDown = FormatDuration(currentDuration)

		currentDuration--

		if currentDuration < 0 {
			currentDuration = duration
		}

		select {
		case <- clock.Stop:
			clock.running = false
			return
		default:

		}
	}
}

func StopCountdown(clock *Clock) {
	clock.Stop <- EmptyStruct
}