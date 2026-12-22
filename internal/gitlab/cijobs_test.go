package gitlab

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gitlab "gitlab.com/gitlab-org/api/client-go"
)

// TestCIJobsSkipsBridgeWithoutDownstreamPipeline guards against the panic
// reported in #854: `lab ci view --follow` dereferenced
// bridge.DownstreamPipeline while a bridge job had not created its
// downstream pipeline yet, so the field was nil.
func TestCIJobsSkipsBridgeWithoutDownstreamPipeline(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v4/projects/1/pipelines/1/jobs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"id": 1, "name": "build", "status": "success"},
		})
	})
	mux.HandleFunc("/api/v4/projects/1/pipelines/1/bridges", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// No downstream_pipeline: the bridge has not created one yet.
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"id": 2, "name": "downstream-bridge", "status": "running"},
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	original := lab
	defer func() { lab = original }()
	client, err := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL+"/api/v4"))
	require.NoError(t, err)
	lab = client

	jobs, err := CIJobs(1, 1, true, "")
	require.NoError(t, err)
	require.Len(t, jobs, 1)
	assert.Equal(t, "build", jobs[0].Job.Name)
}
