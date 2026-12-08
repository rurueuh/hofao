package app

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/hashicorp/go-hclog"
	"github.com/rurueuh/hofaoAPI/internal/middleware"
	"github.com/rurueuh/hofaoAPI/internal/plugin"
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

func setupE2ERouter() (*gin.Engine, *plugin.Service, error) {
	root, err := getProjectRoot()
	if err != nil {
		return nil, nil, err
	}
	err = os.Chdir(root)
	if err != nil {
		return nil, nil, err
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()

	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}

	db.AutoMigrate(&plugin.PluginMetadata{})

	logger := hclog.NewNullLogger()
	pluginRepo := plugin.NewRepository(db, logger)
	pluginService := plugin.NewService(pluginRepo, logger)

	router.Use(middleware.Dispatcher(pluginService))

	// Load the plugin for the test
	err = pluginService.LoadPlugin("ping", nil)
	if err != nil {
		return nil, nil, err
	}

	return router, pluginService, nil
}

func TestE2E_PluginDispatch(t *testing.T) {
	router, service, err := setupE2ERouter()
	assert.NoError(t, err)

	defer func() {
		err := service.UnloadPlugin("ping")
		assert.NoError(t, err)
	}()

	req, _ := http.NewRequest(http.MethodGet, "/plugins/ping", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"message":"pong"}`, w.Body.String())
}
