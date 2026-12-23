package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samirkhairati/backtesting/core/api/router"
	"github.com/samirkhairati/backtesting/core/api/utils"
	"github.com/samirkhairati/backtesting/core/logger"
	"github.com/samirkhairati/backtesting/core/models"
	pb "github.com/samirkhairati/backtesting/core/proto/coordinator"
	"github.com/samirkhairati/backtesting/core/universe"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

type capturingCoordinator struct {
	pb.CoordinatorServiceClient
	configJSON string
}

func (c *capturingCoordinator) CreateExperiment(_ context.Context, in *pb.CreateExperimentRequest, _ ...grpc.CallOption) (*pb.CreateExperimentResponse, error) {
	c.configJSON = in.ConfigJson
	return &pb.CreateExperimentResponse{ExperimentId: mockExpID, Status: "PENDING"}, nil
}

func TestCreateExperimentSymbolSelection(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-test-secret-test-secret")
	logger.Init()
	token, err := utils.GenerateToken("user-1")
	require.NoError(t, err)

	sp500, _ := universe.Symbols("sp500")
	nasdaq100, _ := universe.Symbols("nasdaq100")
	require.Greater(t, len(sp500), 490)
	require.Greater(t, len(nasdaq100), 90)

	cases := []struct {
		name      string
		selection string
		status    int
		symbols   []string
	}{
		{"explicit symbols", `"symbols":["AAPL"]`, http.StatusCreated, []string{"AAPL"}},
		{"sp500", `"universe":"sp500"`, http.StatusCreated, sp500},
		{"nasdaq100", `"universe":"nasdaq100"`, http.StatusCreated, nasdaq100},
		{"universe wins over symbols", `"universe":"nasdaq100","symbols":["ZZZ"]`, http.StatusCreated, nasdaq100},
		{"unknown universe", `"universe":"ftse"`, http.StatusBadRequest, nil},
		{"neither", `"description":""`, http.StatusBadRequest, nil},
		{"empty symbols", `"symbols":[]`, http.StatusBadRequest, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			coordinator := &capturingCoordinator{}
			r := router.SetupRouter(nil, coordinator, nil)
			body := `{"name":"x",` + tc.selection + `,"strategies":[{"name":"MACD"}],` +
				`"timeframes":[{"start":"2020-01-01T00:00:00Z","end":"2020-12-31T00:00:00Z"}]}`
			req := httptest.NewRequest(http.MethodPost, "/api/v1/experiments", strings.NewReader(body))
			req.Header.Set("Authorization", "Bearer "+token)

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			require.Equal(t, tc.status, w.Code, w.Body.String())
			if tc.symbols == nil {
				assert.Empty(t, coordinator.configJSON)
				return
			}

			var stored models.CreateExperimentRequest
			require.NoError(t, json.Unmarshal([]byte(coordinator.configJSON), &stored))
			assert.Equal(t, tc.symbols, stored.Symbols)
			assert.NotContains(t, coordinator.configJSON, `"universe"`)
		})
	}
}
