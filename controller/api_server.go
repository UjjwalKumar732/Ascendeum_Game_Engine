package controller

import (
	"ascendeum_api_server/models"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/labstack/echo/v4"
)

var (
	firstTrueUser models.User
	once          sync.Once
)

// HandleUser processes incoming user requests
func HandleUser(c echo.Context) error {
	var user models.User

	// Bind JSON request to struct
	if err := c.Bind(&user); err != nil {
		log.Printf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	// Simulate random delay
	time.Sleep(time.Duration(user.RandomDelay) * time.Millisecond)

	// Only store the first user with Answer == true
	if user.Answer {
		once.Do(func() {
			firstTrueUser = user
			log.Printf("First user with Answer=true: %+v", firstTrueUser)
		})
	}

	// Respond with received user info
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "User received",
		"user":    user,
	})
}

var firstTrueChan chan models.User = make(chan models.User, 1)

func HandleUserChannel(c echo.Context) error {
	var user models.User
	if err := c.Bind(&user); err != nil {
		log.Printf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	// Simulate random delay
	time.Sleep(time.Duration(user.RandomDelay) * time.Millisecond)

	// Try to send to the channel if Answer == true
	if user.Answer {
		select {
		case firstTrueChan <- user: // This will succeed only for the first true user
		default: // Channel already has a value, do nothing
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "User received",
		"user":    user,
	})
}

var (
	correctAnswers   uint64
	incorrectAnswers uint64
)

// HandleUser processes incoming user requests
func HandleUserWithMetrics(c echo.Context) error {
	var user models.User

	// Bind JSON request to struct
	if err := c.Bind(&user); err != nil {
		log.Printf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	// Simulate random delay
	time.Sleep(time.Duration(user.RandomDelay) * time.Millisecond)

	// Update metrics
	if user.Answer {
		atomic.AddUint64(&correctAnswers, 1)

		// Only store the first user with Answer == true
		once.Do(func() {
			firstTrueUser = user
			log.Printf("First user with Answer=true: %+v", firstTrueUser)
		})
	} else {
		atomic.AddUint64(&incorrectAnswers, 1)
	}

	// Respond with received user info and metrics
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":          "User received",
		"user":             user,
		"correctAnswers":   atomic.LoadUint64(&correctAnswers),
		"incorrectAnswers": atomic.LoadUint64(&incorrectAnswers),
	})
}
