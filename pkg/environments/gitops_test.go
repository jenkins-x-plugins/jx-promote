package environments_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jenkins-x-plugins/jx-promote/pkg/environments"
	"github.com/jenkins-x/go-scm/scm/driver/github"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFindExistingPullRequest(t *testing.T) {
	const repoFullName = "myorg/myrepo"
	const label = "env/staging"

	testCases := []struct {
		name           string
		status         int
		body           string
		expectedNumber int
		expectedErr    string
	}{
		{
			name:        "unauthorized",
			status:      http.StatusUnauthorized,
			body:        `{"message":"Bad credentials"}`,
			expectedErr: "error listing PRs: Unauthorized",
		},
		{
			name:        "forbidden",
			status:      http.StatusForbidden,
			body:        `{"message":"Resource not accessible by integration"}`,
			expectedErr: "error listing PRs: Forbidden",
		},
		{
			name:        "server error",
			status:      http.StatusInternalServerError,
			body:        `{"message":"Internal Server Error"}`,
			expectedErr: "error listing PRs: Internal Server Error",
		},
		{
			name:   "not found",
			status: http.StatusNotFound,
			body:   `{"message":"Not Found"}`,
		},
		{
			name:   "no pull requests",
			status: http.StatusOK,
			body:   `[]`,
		},
		{
			name:   "matching pull request",
			status: http.StatusOK,
			body: `[
				{"number": 3, "state": "open", "labels": [{"name": "other"}], "base": {"repo": {"full_name": "myorg/myrepo"}}},
				{"number": 7, "state": "open", "labels": [{"name": "env/staging"}], "base": {"repo": {"full_name": "myorg/myrepo"}}},
				{"number": 5, "state": "open", "labels": [{"name": "env/staging"}], "base": {"repo": {"full_name": "myorg/myrepo"}}},
				{"number": 9, "state": "closed", "labels": [{"name": "env/staging"}], "base": {"repo": {"full_name": "myorg/myrepo"}}}
			]`,
			expectedNumber: 7,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()

			scmClient, err := github.New(server.URL)
			require.NoError(t, err, "failed to create github scm client")

			o := &environments.EnvironmentPullRequestOptions{
				PullRequestFilter: &environments.PullRequestFilter{Labels: []string{label}},
			}

			pr, err := o.FindExistingPullRequest(scmClient, repoFullName)

			if tc.expectedErr != "" {
				require.EqualError(t, err, tc.expectedErr)
				assert.Nil(t, pr)
				return
			}
			require.NoError(t, err)
			if tc.expectedNumber == 0 {
				assert.Nil(t, pr)
				return
			}
			require.NotNil(t, pr)
			assert.Equal(t, tc.expectedNumber, pr.Number)
		})
	}
}
