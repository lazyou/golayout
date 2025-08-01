package v1

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"golayout/internal/container"
	"io"
	"math/rand"
	"net/http"
	"time"
)

type DemoController struct {
	di *container.Container
}

func NewDemoController(c *container.Container) *DemoController {
	return &DemoController{
		c,
	}
}

func (r *DemoController) Report(c *gin.Context) {
	// time.Sleep(time.Second * 3)

	r.di.Logger.Sugar().Infof(
		"DemoController Report: method=%s, url=%s, %s",
		c.Request.Method,
		c.Request.RequestURI,
		time.Now().Format("2006-01-02 15:04:05"),
	)

	all, _ := io.ReadAll(c.Request.Body)
	if len(string(all)) > 0 {
		bodyMap := map[string]interface{}{}
		err := json.Unmarshal(all, &bodyMap)
		if err != nil {
			r.di.Logger.Sugar().Info("DemoController body=%v", string(all))
			r.di.Logger.Sugar().Errorf("DemoController err=%v", err)
			r.di.Response.FailOther(c, err)
			return
		} else {
			r.di.Logger.Sugar().Info("DemoController bodyMap=%v", bodyMap)
		}
	}

	// 模拟阻塞
	rand.NewSource(time.Now().UnixNano())
	t := rand.Intn(200)
	time.Sleep(time.Duration(t) * time.Millisecond)

	resp := map[string]interface{}{
		"code":    0,
		"status":  200,
		"message": "done",
	}

	c.JSON(http.StatusOK, resp)
}
