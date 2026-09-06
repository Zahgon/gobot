package api

import (
	"net/http"

	"github.com/bmizerany/pat"

	"gobot.io/x/gobot/v2"
)

type API struct {
	manager  *gobot.Manager
	router   *pat.PatternServeMux
	Host     string
	Port     string
	Cert     string
	Key      string
	handlers []func(http.ResponseWriter, *http.Request)
	start    func(*API)
}

func NewAPI(m *gobot.Manager) *API { _ = "STUB: not implemented"; return nil }

func (a *API) ServeHTTP(res http.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (a *API) Post(path string, f func(http.ResponseWriter, *http.Request)) {
	_ = "STUB: not implemented"
	return
}

func (a *API) Put(path string, f func(http.ResponseWriter, *http.Request)) {
	_ = "STUB: not implemented"
	return
}

func (a *API) Delete(path string, f func(http.ResponseWriter, *http.Request)) {
	_ = "STUB: not implemented"
	return
}

func (a *API) Options(path string, f func(http.ResponseWriter, *http.Request)) {
	_ = "STUB: not implemented"
	return
}

func (a *API) Get(path string, f func(http.ResponseWriter, *http.Request)) {
	_ = "STUB: not implemented"
	return
}

func (a *API) Head(path string, f func(http.ResponseWriter, *http.Request)) {
	_ = "STUB: not implemented"
	return
}

func (a *API) AddHandler(f func(http.ResponseWriter, *http.Request)) {
	_ = "STUB: not implemented"
	return
}

func (a *API) Start() { _ = "STUB: not implemented"; return }

func (a *API) StartWithoutDefaults() { _ = "STUB: not implemented"; return }

func (a *API) AddC3PIORoutes() { _ = "STUB: not implemented"; return }

func (a *API) AddRobeauxRoutes() { _ = "STUB: not implemented"; return }

func (a *API) robeaux(res http.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (a *API) mcp(res http.ResponseWriter, req *http.Request) { _ = "STUB: not implemented"; return }

func (a *API) mcpCommands(res http.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (a *API) robots(res http.ResponseWriter, req *http.Request) { _ = "STUB: not implemented"; return }

func (a *API) robot(res http.ResponseWriter, req *http.Request) { _ = "STUB: not implemented"; return }

func (a *API) robotCommands(res http.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (a *API) robotDevices(res http.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (a *API) robotDevice(res http.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (a *API) robotDeviceEvent(res http.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

//nolint:forcetypeassert // no error return value, so there is no better way

//nolint:forcetypeassert // no error return value, so there is no better way

func (a *API) robotDeviceCommands(res http.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (a *API) robotConnections(res http.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (a *API) robotConnection(res http.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (a *API) executeMcpCommand(res http.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (a *API) executeRobotDeviceCommand(res http.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

//nolint:forcetypeassert // no error return value, so there is no better way

func (a *API) executeRobotCommand(res http.ResponseWriter, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (a *API) executeCommand(f func(map[string]interface{}) interface{},
	res http.ResponseWriter,
	req *http.Request,
) {
	_ = "STUB: not implemented"
	return
}

func (a *API) writeJSON(j interface{}, res http.ResponseWriter) { _ = "STUB: not implemented"; return }

func (a *API) Debug() { _ = "STUB: not implemented"; return }

func (a *API) jsonRobotFor(name string) (*gobot.JSONRobot, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (a *API) jsonDeviceFor(robot string, name string) (*gobot.JSONDevice, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (a *API) jsonConnectionFor(robot string, name string) (*gobot.JSONConnection, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
