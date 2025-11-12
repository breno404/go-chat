package app

import (
	"fmt"
	"gochat/internal/lib/files"
	template_utils "gochat/internal/lib/templates"
	router "gochat/internal/routes"
	apiR "gochat/internal/routes/api"
	webR "gochat/internal/routes/web"
	websocketR "gochat/internal/routes/websocket"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// Run initializes the application.
func Run() {
	fmt.Println("Hello, GoChat!")

	fileInfoChannel := make(chan files.FileInfoWithPath)
	var templatesInfo []template_utils.TemplateInfo

	go files.Scan("./templates/", fileInfoChannel)

	for fileInfo := range fileInfoChannel {
		cleanName := strings.TrimSuffix(fileInfo.Name(), ".html")
		path := filepath.ToSlash(fileInfo.Path)

		if strings.Contains(path, "/pages/") {
			cleanName = fmt.Sprintf("page/%s", cleanName)
		} else if strings.Contains(path, "/parts/") {
			cleanName = fmt.Sprintf("part/%s", cleanName)
		}

		fmt.Println("Template Name:", cleanName)

		templatesInfo = append(templatesInfo, template_utils.TemplateInfo{
			Name: cleanName,
			Path: fileInfo.Path,
		})
	}

	tmpl := template_utils.Load(templatesInfo, nil)

	r := gin.Default()
	r.SetHTMLTemplate(tmpl)
	r.Static("/assets", "./assets")

	apiRouter := router.New(r.Group("/api/v1"))
	websocketRouter := router.New(r.Group("/ws"))
	webRouter := router.New(r.Group("/"))

	websocketRouter.Use(websocketR.ConnectMiddleware)
	websocketRouter.AddRoute("GET", "/message", websocketR.MessageHandler)
	websocketRouter.AddRoute("GET", "/notification", websocketR.NotificationHandler)

	apiRouter.AddRoute("GET", "/", apiR.IndexHandler)

	webRouter.AddRoute("GET", "/", webR.IndexHandler)

	websocketRouter.Register()
	apiRouter.Register()
	webRouter.Register()

	r.Run(":3000")
}
