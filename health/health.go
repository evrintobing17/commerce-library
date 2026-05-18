package health

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
)

type Status string

const (
	StatusUp   Status = "UP"
	StatusDown Status = "DOWN"
)

type Check struct {
	Name    string
	Status  Status
	Message string `json:",omitempty"`
}

type Response struct {
	Status Status  `json:"status"`
	Check  []Check `json:"check"`
}

type Server struct {
	checks []func(ctx context.Context) Check
}

func New() *Server {
	return &Server{}
}

func (s *Server) WithDB(db *sql.DB) *Server {
	s.checks = append(s.checks, func(ctx context.Context) Check {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			return Check{
				Name:    "db",
				Status:  StatusDown,
				Message: err.Error(),
			}
		}
		return Check{
			Name:   "db",
			Status: StatusUp,
		}
	})
	return s
}

func (s *Server) WithKafka(brokers []string) *Server {
	s.checks = append(s.checks, func(ctx context.Context) Check {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		conn, err := kafka.DialContext(ctx, "tcp", brokers[0])
		if err != nil {
			return Check{Name: "kafka", Status: StatusDown, Message: err.Error()}
		}
		conn.Close()
		return Check{Name: "kafka", Status: StatusUp}
	})
	return s
}

// WithGRPC checks if a gRPC target is reachable
func (s *Server) WithGRPC(name, address string) *Server {
	s.checks = append(s.checks, func(ctx context.Context) Check {
		conn, err := grpc.NewClient(address,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)
		if err != nil {
			return Check{Name: name, Status: StatusDown, Message: err.Error()}
		}
		defer conn.Close()

		// must ping to verify
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		conn.Connect()

		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return Check{
					Name:    name,
					Status:  StatusDown,
					Message: "connection timeout",
				}
			case <-ticker.C:
				state := conn.GetState()
				if state == connectivity.Ready {
					return Check{Name: name, Status: StatusUp}
				}
				if state == connectivity.TransientFailure {
					return Check{
						Name:    name,
						Status:  StatusDown,
						Message: "transient failure",
					}
				}
			}
		}
	})
	return s
}

func (s *Server) Register(r *gin.Engine) {
	r.GET("/Health", s.healthHandler)
	r.GET("/ready", s.readyHandler)

}

func (s *Server) Router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	s.Register(r)
	return r
}

func (s *Server) healthHandler(c *gin.Context) {
	resp := Response{Status: StatusUp}

	for _, check := range s.checks {
		result := check(c.Request.Context())
		resp.Check = append(resp.Check, result)
		if result.Status == StatusDown {
			resp.Status = StatusDown
		}
	}

	httpStatus := http.StatusOK
	if resp.Status == StatusDown {
		httpStatus = http.StatusServiceUnavailable
	}
	c.JSON(httpStatus, resp)
}

func (s *Server) readyHandler(c *gin.Context) {
	c.String(http.StatusOK, "ok")
}
