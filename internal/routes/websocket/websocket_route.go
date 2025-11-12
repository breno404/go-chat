package websocket

import (
	"fmt"
	wsmanager "gochat/internal/lib/websocket"
	notification_routine "gochat/internal/routines/notification"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type ClientMessage struct {
	Sender  *websocket.Conn
	Payload []byte
	Type    int
}

var (
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}
)

func ConnectMiddleware(c *gin.Context) {

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		fmt.Println("Error while upgrading connection:", err)
		return
	}

	defer conn.Close()

	connID := conn.RemoteAddr().String()
	wsmanager.Manager.Add(connID, conn)
	fmt.Println(connID)

	defer wsmanager.Manager.Remove(connID)

	c.Set("ws", conn)

	c.Next()

}

func MessageHandler(c *gin.Context) {
	ws, ok := c.Get("ws")

	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "WebSocket connection not found"})
		return
	}

	conn, ok := ws.(*websocket.Conn)

	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid WebSocket connection"})
		return
	}

	for {
		messageType, msg, err := conn.ReadMessage()
		if err != nil {
			fmt.Println("Error while reading message:", err)
			conn.Close()
			break
		}

		// 	fmt.Printf("Received message: %s\n", msg)

		// 	err = conn.WriteMessage(messageType, []byte(msg))

		// 	if err != nil {
		// 		fmt.Println("Error while writing message:", err)
		// 		break
		// 	}
		// }

		connections := wsmanager.Manager.GetAll()

		for userID, conn2 := range connections {
			println("ID recebedor: ", userID)
			println("ID enviador: ", conn2.RemoteAddr().String())
			if userID == conn.RemoteAddr().String() {
				continue
			}

			if err := conn2.WriteMessage(messageType, msg); err != nil {
				fmt.Printf("Error sending message to %s: %v\n", userID, err)
				conn2.Close() // Close the connection if there's an error
			}
		}
	}
}

func NotificationHandler(c *gin.Context) {
	ws, ok := c.Get("ws")

	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "WebSocket connection not found"})
		return
	}

	conn, ok := ws.(*websocket.Conn)

	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid WebSocket connection"})
		return
	}

	notificationChannel := make(chan notification_routine.NotificationChannel)
	go notification_routine.GetNotification(notificationChannel)

	for channel := range notificationChannel {

		notification := channel.Notification

		err := conn.WriteJSON(notification)
		if err != nil {
			close(notificationChannel)

			fmt.Println("Error while writing notification:", err)
			break
		}
	}

}
