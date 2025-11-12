package routes

import "github.com/gin-gonic/gin"

type Router struct {
	*gin.RouterGroup
	routes []Route
}

type Route struct {
	Name        string
	Method      string
	Pattern     string
	HandlerFunc gin.HandlerFunc
}

type IRouter interface {
	AddRoute(method, pattern string, handlerFunc gin.HandlerFunc)
	Regiter()
}

func (r *Router) Register() {

	for _, route := range r.routes {
		r.Handle(route.Method, route.Pattern, route.HandlerFunc)
	}
}

// Add a new route to the routes
func (r *Router) AddRoute(method, pattern string, handlerFunc gin.HandlerFunc) {
	route := Route{
		Name:        pattern,
		Method:      method,
		Pattern:     pattern,
		HandlerFunc: handlerFunc,
	}

	r.routes = append(r.routes, route)
}

func New(r *gin.RouterGroup) *Router {
	if r == nil {
		return new(Router)
	}

	return &Router{RouterGroup: r}
}
