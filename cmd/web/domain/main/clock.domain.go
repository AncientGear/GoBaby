package mainDomain

import (
	"net/http"

	"GoBaby/internals/models"
	"GoBaby/internals/utils"
)

var duration = 14400

var clockInstance = utils.NewClock()

func ClockFragment(w http.ResponseWriter, r *http.Request) {
	utils.CheckIfPath(w, r, models.RoutesInstance.CLOCK)

	utils.ParseTemplateFiles(w, "clock", clockInstance, utils.EmptyFuncMap, "ui/html/pages/main/clock.tmpl.html")
}

func GetClockInstance() *utils.Clock {
	return clockInstance
}

func GetDuration() int {
	return duration
}

func RestartCycle(w http.ResponseWriter, r *http.Request) {
	utils.CheckIfPath(w, r, models.RoutesInstance.RESTART_CYCLE)

	select {
	case <- clockInstance.Stop:

	default:
		utils.StopCountdown(clockInstance)
		clockInstance.CountDown = "04:00:00"
		utils.SetDuration(duration)
		go utils.StartCountDown(clockInstance, duration)

		w.Write([]byte("Cycle Restarted"))
	}
}