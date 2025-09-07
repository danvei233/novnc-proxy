package main

import (
	"github.com/danvei233/novnc-porxy/utils"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/koding/websocketproxy"
	"net/http"
	"net/url"
)

var baseUrl string

func main() {
	utils.InitLog()
	log := utils.GetLog()
	r := gin.Default()
	log.Info().Msg("Server is starting...")

	config, err := utils.InitAppConfig("config/app.ini")

	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load config file.")
		panic(err)
	}
	log.Info().Msg("Config loaded.")
	if config.App.Addr == "" {
		log.Fatal().Err(err).Msg("No addr.")
		return
	}
	if config.App.Port == "" {
		log.Fatal().Err(err).Msg("No Port.")
		return
	}
	if config.SSL.Enabled == true && (config.SSL.CrtPath == "" || config.SSL.KeyPath == "") {
		log.Fatal().Err(err).Msg("No SSL Cert.")
		return
	}
	baseUrl = config.App.Base
	addr := config.App.Addr + ":" + config.App.Port
	// /proxy?backend=ws://127.0.0.1:9000/ws
	r.GET("/proxy", handler)
	if config.SSL.Enabled {
		err = r.RunTLS(addr, config.SSL.CrtPath, config.SSL.KeyPath)
	} else {
		err = r.Run(addr)
	}
	if err != nil {
		return

	} // 监听 8088
}
func handler(c *gin.Context) {
	backend := c.Query(baseUrl)
	if backend == "" {
		c.String(http.StatusBadRequest, "missing backend query param")
		return
	}

	u, err := url.Parse(backend)
	if err != nil {
		c.String(http.StatusBadRequest, "invalid backend url: %v", err)
		return
	}
	proxy := websocketproxy.NewProxy(u)
	proxy.Upgrader = &websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
	proxy.ServeHTTP(c.Writer, c.Request)
}
