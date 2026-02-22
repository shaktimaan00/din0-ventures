package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"

	"github.com/dinoventures/wallet-service/internal/config"
	"github.com/dinoventures/wallet-service/internal/database"
	"github.com/dinoventures/wallet-service/internal/handler"
	"github.com/dinoventures/wallet-service/internal/testutil"
)

var (
	testDB     *testutil.TestDatabase
	testServer *handler.Server
	testRouter *gin.Engine
	fixtures   *testutil.TestFixtures
)

func TestMain(m *testing.M) {
	ctx := context.Background()

	var err error
	testDB, err = testutil.NewTestDatabase(ctx)
	if err != nil {
		panic("failed to create test database: " + err.Error())
	}

	code := m.Run()

	testDB.Close(ctx)
	if code != 0 {
		panic("tests failed")
	}
}

func setupTestServer(t *testing.T) {
	t.Helper()
	ctx := context.Background()

	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures = testutil.SetupFixtures(t, testDB.DB)

	// Create config
	cfg := &config.Config{
		Server: config.ServerConfig{
			Port: "8080",
		},
		Log: config.LogConfig{
			Level: "debug",
		},
	}

	// Create database wrapper
	dbWrapper := database.NewFromDB(testDB.DB)

	// Create server
	gin.SetMode(gin.TestMode)
	testServer = handler.NewServer(cfg, dbWrapper)
	testRouter = testServer.Router()
}

// Helper functions for making requests
func doRequest(method, path string, body interface{}, headers map[string]string) *httptest.ResponseRecorder {
	var reqBody *bytes.Buffer
	if body != nil {
		jsonBody, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(jsonBody)
	} else {
		reqBody = bytes.NewBuffer(nil)
	}

	req := httptest.NewRequest(method, path, reqBody)
	req.Header.Set("Content-Type", "application/json")

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)
	return w
}

func getDB() *sqlx.DB {
	return testDB.DB
}

func getFixtures() *testutil.TestFixtures {
	return fixtures
}
