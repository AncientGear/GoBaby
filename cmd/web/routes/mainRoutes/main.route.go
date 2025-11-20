package mainRoute

import (

	mainDomain "GoBaby/cmd/web/domain/main"
	"GoBaby/cmd/web/routes"
	"GoBaby/internals/models"
)

func MainRender() {
	routes.GetMuxInstance().HandleFunc("GET " + models.RoutesInstance.MAIN, mainDomain.MainView)
}