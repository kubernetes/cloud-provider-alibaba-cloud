package nlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	nlbsdk "github.com/alibabacloud-go/nlb-20220430/v4/client"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/stretchr/testify/assert"
	"k8s.io/cloud-provider-alibaba-cloud/pkg/provider/alibaba/base"
)

func newJobTestProvider(t *testing.T, handler http.HandlerFunc) *NLBProvider {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := nlbsdk.NewClient(&openapi.Config{
		AccessKeyId: tea.String("test-ak"), AccessKeySecret: tea.String("test-sk"),
		RegionId: tea.String("cn-test"), Protocol: tea.String("http"),
		Endpoint: tea.String(strings.TrimPrefix(server.URL, "http://")),
	})
	if err != nil {
		t.Fatalf("create local NLB client: %v", err)
	}
	return NewNLBProvider(&base.ClientMgr{NLB: client})
}

func TestWaitJobFinish(t *testing.T) {
	const api = "AssociateAdditionalCertificatesWithListener"
	const jobID = "job-test"
	tests := []struct {
		name          string
		statuses      []string
		response      string
		httpStatus    int
		cancelBefore  bool
		cancelOnPoll  bool
		timeout       time.Duration
		wantErr       string
		wantCause     error
		wantJSONError bool
		wantCalls     int64
	}{
		{name: "success", statuses: []string{"Succeeded"}, wantCalls: 1},
		{name: "processing then success", statuses: []string{"processing", "Succeeded"}, wantCalls: 2},
		{name: "failed job", statuses: []string{"Failed"}, wantErr: "job failed", wantCalls: 1},
		{
			name: "processing times out", statuses: []string{"processing"}, timeout: 30 * time.Millisecond,
			wantErr: "processing", wantCause: context.DeadlineExceeded, wantCalls: -1,
		},
		{
			name: "missing status times out", response: `{}`, timeout: 30 * time.Millisecond,
			wantErr: "last status", wantCause: context.DeadlineExceeded, wantCalls: -1,
		},
		{
			name: "query error", httpStatus: http.StatusBadRequest,
			response: `{"Code":"InvalidJobId.NotFound","Message":"job does not exist","RequestId":"request-test"}`,
			wantErr:  "InvalidJobId.NotFound", wantCalls: 1,
		},
		{
			name: "invalid response", response: `invalid-json`,
			wantJSONError: true, wantCalls: 1,
		},
		{
			name: "already canceled", cancelBefore: true,
			wantErr: "context canceled", wantCause: context.Canceled,
		},
		{
			name: "canceled while processing", statuses: []string{"processing"}, cancelOnPoll: true,
			wantErr: "processing", wantCause: context.Canceled, wantCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var calls atomic.Int64
			provider := newJobTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
				call := calls.Add(1)
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse job request: %v", err)
				}
				assert.Equal(t, jobID, r.Form.Get("JobId"))
				w.Header().Set("Content-Type", "application/json")
				if tt.httpStatus != 0 {
					w.WriteHeader(tt.httpStatus)
				}
				if tt.cancelOnPoll {
					cancel()
				}
				if tt.response != "" {
					fmt.Fprint(w, tt.response)
					return
				}
				index := min(int(call)-1, len(tt.statuses)-1)
				if index < 0 {
					t.Error("unexpected job query after cancellation")
					http.Error(w, "unexpected query", http.StatusBadRequest)
					return
				}
				fmt.Fprintf(w, `{"Status":%q,"RequestId":"request-test"}`, tt.statuses[index])
			})
			if tt.cancelBefore {
				cancel()
			}
			timeout := tt.timeout
			if timeout == 0 {
				timeout = 5 * time.Second
			}
			err := provider.WaitJobFinish(ctx, api, jobID, time.Millisecond, timeout)
			if tt.wantErr != "" || tt.wantJSONError {
				assert.Error(t, err)
				if tt.wantErr != "" {
					assert.ErrorContains(t, err, tt.wantErr)
				}
				assert.ErrorContains(t, err, api)
				assert.ErrorContains(t, err, jobID)
				if tt.wantCause != nil {
					assert.ErrorIs(t, err, tt.wantCause)
				}
				if tt.wantJSONError {
					var syntaxErr *json.SyntaxError
					assert.ErrorAs(t, err, &syntaxErr)
				}
			} else {
				assert.NoError(t, err)
			}
			if tt.wantCalls >= 0 {
				assert.Equal(t, tt.wantCalls, calls.Load())
			} else {
				assert.Positive(t, calls.Load())
			}
		})
	}
}

func TestAdditionalCertificateJobResult(t *testing.T) {
	operations := []struct {
		name string
		api  string
		call func(*NLBProvider, context.Context) error
	}{
		{
			name: "associate", api: "AssociateAdditionalCertificatesWithListener",
			call: func(p *NLBProvider, ctx context.Context) error {
				return p.AssociateAdditionalCertificatesWithNLBListener(ctx, "listener-test", []string{"cert-new"})
			},
		},
		{
			name: "disassociate", api: "DisassociateAdditionalCertificatesWithListener",
			call: func(p *NLBProvider, ctx context.Context) error {
				return p.DisassociateAdditionalCertificatesWithNLBListener(ctx, "listener-test", []string{"cert-old"})
			},
		},
	}
	for _, operation := range operations {
		for _, outcome := range []string{"Succeeded", "Failed", "canceled", "timeout"} {
			t.Run(operation.name+"/"+outcome, func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				var calls atomic.Int64
				provider := newJobTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
					call := calls.Add(1)
					w.Header().Set("Content-Type", "application/json")
					if call == 1 {
						if outcome == "canceled" {
							cancel()
						}
						fmt.Fprint(w, `{"JobId":"job-cert","RequestId":"request-cert"}`)
						return
					}
					if err := r.ParseForm(); err != nil {
						t.Errorf("parse job request: %v", err)
					}
					assert.Equal(t, "job-cert", r.Form.Get("JobId"))
					status := outcome
					if outcome == "timeout" {
						status = "processing"
					}
					fmt.Fprintf(w, `{"Status":%q,"RequestId":"request-job"}`, status)
				})
				if outcome == "timeout" {
					var deadlineCancel context.CancelFunc
					ctx, deadlineCancel = context.WithTimeout(ctx, 100*time.Millisecond)
					defer deadlineCancel()
				}
				err := operation.call(provider, ctx)
				switch outcome {
				case "Succeeded":
					assert.NoError(t, err)
					assert.Equal(t, int64(2), calls.Load())
				case "Failed":
					assert.Error(t, err)
					assert.ErrorContains(t, err, "job failed")
					assert.ErrorContains(t, err, "request-job")
					assert.Equal(t, int64(2), calls.Load())
				case "canceled":
					assert.ErrorIs(t, err, context.Canceled)
					assert.Equal(t, int64(1), calls.Load())
				case "timeout":
					assert.ErrorIs(t, err, context.DeadlineExceeded)
				}
				if outcome != "Succeeded" {
					assert.ErrorContains(t, err, operation.api)
					assert.ErrorContains(t, err, "job-cert")
				}
			})
		}
	}
}
