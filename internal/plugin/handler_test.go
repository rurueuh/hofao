package plugin

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/hashicorp/go-hclog"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func getProjectRoot() (string, error) {
	_, b, _, _ := runtime.Caller(0)
	basepath := filepath.Dir(b)
	for {
		if _, err := os.Stat(filepath.Join(basepath, "go.mod")); err == nil {
			return basepath, nil
		}
		newBasepath := filepath.Dir(basepath)
		if newBasepath == basepath {
			return "", errors.New("go.mod not found")
		}
		basepath = newBasepath
	}
}

func setupTestRouter() (*gin.Engine, *Service) {
	root, err := getProjectRoot()
	if err != nil {
		panic(err)
	}
	err = os.Chdir(root)
	if err != nil {
		panic(err)
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()

	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	db.AutoMigrate(&PluginMetadata{})

	logger := hclog.NewNullLogger()
	repo := NewRepository(db, logger)
	service := NewService(repo, logger)
	handler := NewHandler(service)

	router.GET("/plugin", handler.GetPlugin)
	router.POST("/plugin", handler.LoadPlugin)
	router.DELETE("/plugin", handler.UnloadPlugin)

	return router, service
}

func TestHandler_GetPlugin_NoPlugins(t *testing.T) {
	router, _ := setupTestRouter()

	req, _ := http.NewRequest(http.MethodGet, "/plugin", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"plugin":{}}`, w.Body.String())
}

func TestHandler_GetPlugin_OnePlugin(t *testing.T) {
	router, service := setupTestRouter()

	err := service.LoadPlugin("ping", nil)
	assert.NoError(t, err)

	defer func() {
		err := service.UnloadPlugin("ping")
		assert.NoError(t, err)
	}()

	req, _ := http.NewRequest(http.MethodGet, "/plugin", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"name":"ping"`)
}

func TestHandler_LoadAndUnloadPlugin(t *testing.T) {
	router, service := setupTestRouter()

	loadBody := "module=ping"
	loadReq, _ := http.NewRequest(http.MethodPost, "/plugin", strings.NewReader(loadBody))
	loadReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	loadW := httptest.NewRecorder()
	router.ServeHTTP(loadW, loadReq)
	assert.Equal(t, http.StatusOK, loadW.Code)

	plugins := service.GetPlugins()
	_, exists := plugins["ping"]
	assert.True(t, exists)

	unloadReq, _ := http.NewRequest(http.MethodDelete, "/plugin?module=ping", nil)
	unloadW := httptest.NewRecorder()
	router.ServeHTTP(unloadW, unloadReq)
	assert.Equal(t, http.StatusNoContent, unloadW.Code)

	plugins = service.GetPlugins()
	_, exists = plugins["ping"]
	assert.False(t, exists)
}
