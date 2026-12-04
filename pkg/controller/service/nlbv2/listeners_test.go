package nlbv2

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/cloud-provider-alibaba-cloud/pkg/controller/service/reconcile/annotation"
	svcCtx "k8s.io/cloud-provider-alibaba-cloud/pkg/controller/service/reconcile/context"
	nlbmodel "k8s.io/cloud-provider-alibaba-cloud/pkg/model/nlb"
	prvd "k8s.io/cloud-provider-alibaba-cloud/pkg/provider"
	providerdryrun "k8s.io/cloud-provider-alibaba-cloud/pkg/provider/dryrun"
	"k8s.io/cloud-provider-alibaba-cloud/pkg/util"
	"k8s.io/cloud-provider-alibaba-cloud/pkg/util/dryrun"
)

func singlePort(p int32) *nlbmodel.ListenerAttribute {
	return &nlbmodel.ListenerAttribute{
		ListenerPort: p,
	}
}
func rangePort(start, end int32) *nlbmodel.ListenerAttribute {
	return &nlbmodel.ListenerAttribute{
		StartPort: start,
		EndPort:   end,
	}
}

func TestIsListenerPortOverlapped(t *testing.T) {

	cases := []struct {
		a          *nlbmodel.ListenerAttribute
		b          *nlbmodel.ListenerAttribute
		overlapped bool
	}{
		{
			a:          singlePort(80),
			b:          singlePort(443),
			overlapped: false,
		},
		{
			a:          singlePort(80),
			b:          singlePort(80),
			overlapped: true,
		},
		{
			a:          singlePort(80),
			b:          rangePort(1, 100),
			overlapped: true,
		},
		{
			a:          rangePort(1, 100),
			b:          singlePort(80),
			overlapped: true,
		},
		{
			a:          rangePort(1, 100),
			b:          rangePort(101, 200),
			overlapped: false,
		},
		{
			a:          rangePort(101, 200),
			b:          rangePort(1, 100),
			overlapped: false,
		},
		{
			a:          rangePort(1, 101),
			b:          rangePort(101, 200),
			overlapped: true,
		},
		{
			a:          rangePort(101, 200),
			b:          rangePort(1, 101),
			overlapped: true,
		},
		{
			a:          rangePort(1, 102),
			b:          rangePort(50, 80),
			overlapped: true,
		},
		{
			a:          rangePort(50, 80),
			b:          rangePort(1, 102),
			overlapped: true,
		},
	}

	for i, c := range cases {
		t.Run(fmt.Sprintf("case %d", i), func(t *testing.T) {
			assert.Equal(t, c.overlapped, isListenerPortOverlapped(c.a, c.b))
		})
	}
}

func TestServerGroup(t *testing.T) {
	tests := []struct {
		name        string
		annotation  string
		port        v1.ServicePort
		expected    string
		expectError bool
	}{
		{
			name:       "single server group match",
			annotation: "sg-123:443",
			port: v1.ServicePort{
				Port: 443,
			},
			expected:    "sg-123",
			expectError: false,
		},
		{
			name:       "multiple server groups match first",
			annotation: "sg-123:443,sg-456:80",
			port: v1.ServicePort{
				Port: 443,
			},
			expected:    "sg-123",
			expectError: false,
		},
		{
			name:       "multiple server groups match second",
			annotation: "sg-123:443,sg-456:80",
			port: v1.ServicePort{
				Port: 80,
			},
			expected:    "sg-456",
			expectError: false,
		},
		{
			name:       "no match returns empty",
			annotation: "sg-123:443,sg-456:80",
			port: v1.ServicePort{
				Port: 8080,
			},
			expected:    "",
			expectError: false,
		},
		{
			name:       "empty annotation returns error",
			annotation: "",
			port: v1.ServicePort{
				Port: 443,
			},
			expected:    "",
			expectError: true,
		},
		{
			name:       "invalid format missing colon",
			annotation: "sg-123",
			port: v1.ServicePort{
				Port: 443,
			},
			expected:    "",
			expectError: true,
		},
		{
			name:       "empty server group id returns empty",
			annotation: ":443",
			port: v1.ServicePort{
				Port: 443,
			},
			expected:    "",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := serverGroup(tt.annotation, tt.port)
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestListenerAdditionalCertificateHelpers(t *testing.T) {
	recon, err := getReconcileNLB()
	assert.NoError(t, err)
	mgr := NewListenerManager(recon.cloud)

	svc := &v1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "listener-cert-svc",
			Namespace: v1.NamespaceDefault,
		},
		Spec: v1.ServiceSpec{
			Type: v1.ServiceTypeLoadBalancer,
			Ports: []v1.ServicePort{
				{
					Name:       "tcp",
					Port:       443,
					TargetPort: intstr.FromInt(443),
					Protocol:   v1.ProtocolTCP,
				},
			},
		},
	}
	reqCtx := &svcCtx.RequestContext{
		Ctx:     context.TODO(),
		Service: svc,
		Anno:    annotation.NewAnnotationRequest(svc),
		Log:     util.NLBLog.WithValues("service", util.Key(svc)),
	}

	err = mgr.SetListenerAdditionalCertificates(reqCtx, []*nlbmodel.ListenerAttribute{
		{
			ListenerProtocol: nlbmodel.TCP,
			ListenerId:       "lis-tcp",
		},
		{
			ListenerProtocol: nlbmodel.TCPSSL,
			ListenerId:       "lis-tcpssl",
		},
	})
	assert.NoError(t, err)

	assert.NoError(t, mgr.BatchAssociateAdditionalCertificates(context.TODO(), "lis-tcpssl", []string{"c-1"}))
	assert.NoError(t, mgr.BatchDisassociateAdditionalCertificates(context.TODO(), "lis-tcpssl", []string{"c-1"}))
	assert.True(t, needUpdateAfterListenerCreated(&nlbmodel.ListenerAttribute{
		AdditionalCertificateIds: []string{"c-1"},
	}))
	assert.False(t, needUpdateAfterListenerCreated(&nlbmodel.ListenerAttribute{}))
}

func TestCreateAndUpdateListener(t *testing.T) {
	recon, err := getReconcileNLB()
	assert.NoError(t, err)
	mgr := NewListenerManager(recon.cloud)

	svc := &v1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "create-update-listener",
			Namespace: v1.NamespaceDefault,
		},
	}
	reqCtx := &svcCtx.RequestContext{
		Ctx:     context.TODO(),
		Service: svc,
		Anno:    annotation.NewAnnotationRequest(svc),
		Log:     util.NLBLog.WithValues("service", util.Key(svc)),
	}

	t.Run("listener id empty returns error", func(t *testing.T) {
		err := mgr.CreateAndUpdateListener(reqCtx, "nlb-id", &nlbmodel.ListenerAttribute{
			ListenerId: "",
		})
		assert.Error(t, err)
	})

	t.Run("listener id with additional certs", func(t *testing.T) {
		err := mgr.CreateAndUpdateListener(reqCtx, "nlb-id", &nlbmodel.ListenerAttribute{
			ListenerId:               "lis-id",
			AdditionalCertificateIds: []string{"cert-a", "cert-b"},
		})
		assert.NoError(t, err)
	})
}

type certificateCall struct {
	operation  string
	listenerId string
	certIds    []string
}

type recordingCertificateProvider struct {
	prvd.Provider
	calls             []certificateCall
	failAssociateCall int
	associateErr      error
	disassociateErr   error
}

func (p *recordingCertificateProvider) AssociateAdditionalCertificatesWithNLBListener(_ context.Context, listenerId string, certIds []string) error {
	p.calls = append(p.calls, certificateCall{"associate", listenerId, append([]string(nil), certIds...)})
	if len(p.calls) == p.failAssociateCall {
		return p.associateErr
	}
	return nil
}

func (p *recordingCertificateProvider) DisassociateAdditionalCertificatesWithNLBListener(_ context.Context, listenerId string, certIds []string) error {
	p.calls = append(p.calls, certificateCall{"disassociate", listenerId, append([]string(nil), certIds...)})
	return p.disassociateErr
}

func TestUpdateListenerAdditionalCertificates(t *testing.T) {
	newCerts := make([]string, 2*listenerMaxAssociateCertificateCount+1)
	for i := range newCerts {
		newCerts[i] = fmt.Sprintf("cert-new-%d", i)
	}
	batchCalls := []certificateCall{
		{"associate", "lis-remote", newCerts[:listenerMaxAssociateCertificateCount]},
		{"associate", "lis-remote", newCerts[listenerMaxAssociateCertificateCount : 2*listenerMaxAssociateCertificateCount]},
		{"associate", "lis-remote", newCerts[2*listenerMaxAssociateCertificateCount:]},
	}
	associateErr := fmt.Errorf("association API failed")
	disassociateErr := fmt.Errorf("disassociation API failed")
	tests := []struct {
		name              string
		local             []string
		remote            []string
		failAssociateCall int
		disassociateErr   error
		wantCalls         []certificateCall
		wantErr           string
	}{
		{
			name:              "association failure preserves every existing certificate",
			local:             []string{"cert-new", "cert-shared"},
			remote:            []string{"cert-old-1", "cert-shared", "cert-old-2"},
			failAssociateCall: 1,
			wantCalls:         []certificateCall{{"associate", "lis-remote", []string{"cert-new"}}},
			wantErr:           "error associate additional certs: association API failed",
		},
		{
			name:   "successful replacement adds before deleting and retains shared certificate",
			local:  []string{"cert-new", "cert-shared"},
			remote: []string{"cert-old-1", "cert-shared", "cert-old-2"},
			wantCalls: []certificateCall{
				{"associate", "lis-remote", []string{"cert-new"}},
				{"disassociate", "lis-remote", []string{"cert-old-1", "cert-old-2"}},
			},
		},
		{
			name:      "all addition batches succeed before removal",
			local:     newCerts,
			remote:    []string{"cert-old-1", "cert-old-2"},
			wantCalls: append(append([]certificateCall(nil), batchCalls...), certificateCall{"disassociate", "lis-remote", []string{"cert-old-1", "cert-old-2"}}),
		},
		{
			name:      "only add",
			local:     []string{"cert-new", "cert-shared"},
			remote:    []string{"cert-shared"},
			wantCalls: []certificateCall{{"associate", "lis-remote", []string{"cert-new"}}},
		},
		{
			name:      "only delete",
			local:     []string{"cert-shared"},
			remote:    []string{"cert-old", "cert-shared"},
			wantCalls: []certificateCall{{"disassociate", "lis-remote", []string{"cert-old"}}},
		},
		{
			name:   "no change regardless of order",
			local:  []string{"cert-1", "cert-2"},
			remote: []string{"cert-2", "cert-1"},
		},
		{
			name: "no certificates",
		},
		{
			name:            "removal failure is returned after successful association",
			local:           []string{"cert-new"},
			remote:          []string{"cert-old"},
			disassociateErr: disassociateErr,
			wantCalls: []certificateCall{
				{"associate", "lis-remote", []string{"cert-new"}},
				{"disassociate", "lis-remote", []string{"cert-old"}},
			},
			wantErr: "error disassociate additional certs: disassociation API failed",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cloud := &recordingCertificateProvider{
				failAssociateCall: tt.failAssociateCall,
				associateErr:      associateErr,
				disassociateErr:   tt.disassociateErr,
			}
			mgr := NewListenerManager(cloud)
			local := &nlbmodel.ListenerAttribute{
				ListenerId:               "lis-local",
				AdditionalCertificateIds: tt.local,
			}
			remote := &nlbmodel.ListenerAttribute{
				ListenerId:               "lis-remote",
				AdditionalCertificateIds: tt.remote,
			}

			err := mgr.updateListenerAdditionalCertificates(context.Background(), local, remote)

			if tt.wantErr != "" {
				assert.EqualError(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.wantCalls, cloud.calls)
		})
	}

	for failedBatch := 1; failedBatch <= len(batchCalls); failedBatch++ {
		t.Run(fmt.Sprintf("partial association failure in batch %d preserves every existing certificate", failedBatch), func(t *testing.T) {
			cloud := &recordingCertificateProvider{
				failAssociateCall: failedBatch,
				associateErr:      associateErr,
			}
			mgr := NewListenerManager(cloud)
			local := &nlbmodel.ListenerAttribute{
				ListenerId:               "lis-local",
				AdditionalCertificateIds: newCerts,
			}
			remote := &nlbmodel.ListenerAttribute{
				ListenerId:               "lis-remote",
				AdditionalCertificateIds: []string{"cert-old-1", "cert-old-2"},
			}

			err := mgr.updateListenerAdditionalCertificates(context.Background(), local, remote)

			assert.EqualError(t, err, "error associate additional certs: association API failed")
			// Batch processes all additions even on error, but no removal is safe.
			assert.Equal(t, batchCalls, cloud.calls)
		})
	}
}

func TestUpdateListenerAdditionalCertificatesDryRun(t *testing.T) {
	manyCerts := make([]string, 2*listenerMaxAssociateCertificateCount+1)
	for i := range manyCerts {
		manyCerts[i] = fmt.Sprintf("cert-new-%d", i)
	}
	tests := []struct {
		name  string
		certs []string
	}{
		{name: "single batch", certs: []string{"cert-new"}},
		{name: "multiple batches", certs: manyCerts},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dryrun.Message.Lock.Lock()
			previous, existed := dryrun.Message.Data[dryrun.NLB]
			delete(dryrun.Message.Data, dryrun.NLB)
			dryrun.Message.Lock.Unlock()
			t.Cleanup(func() {
				dryrun.Message.Lock.Lock()
				defer dryrun.Message.Lock.Unlock()
				if existed {
					dryrun.Message.Data[dryrun.NLB] = previous
				} else {
					delete(dryrun.Message.Data, dryrun.NLB)
				}
			})

			svc := &v1.Service{ObjectMeta: metav1.ObjectMeta{
				Namespace: "test", Name: "nlb-dryrun-certificates",
			}}
			ctx := context.WithValue(context.Background(), dryrun.ContextService, svc)
			cloud := &providerdryrun.DryRunCloud{DryRunNLB: providerdryrun.NewDryRunNLB(nil, nil)}
			mgr := NewListenerManager(cloud)
			local := &nlbmodel.ListenerAttribute{AdditionalCertificateIds: tt.certs}
			remote := &nlbmodel.ListenerAttribute{ListenerId: "lis-remote", AdditionalCertificateIds: []string{"cert-old"}}

			err := mgr.updateListenerAdditionalCertificates(ctx, local, remote)

			assert.ErrorContains(t, err, providerdryrun.MTypeAssociateAdditionalCertificatesWithListener)
			assert.ErrorContains(t, err, providerdryrun.MTypeDisassociateAdditionalCertificatesWithListener)
			dryrun.Message.Lock.RLock()
			var codes []string
			for _, item := range dryrun.Message.Data[dryrun.NLB].ItemResults {
				codes = append(codes, item.MessageCode)
			}
			dryrun.Message.Lock.RUnlock()
			assert.Subset(t, codes, []string{
				providerdryrun.CodeAssociateAdditionalCertificatesWithListener,
				providerdryrun.CodeDisassociateAdditionalCertificatesWithListener,
			})
		})
	}
}

func TestPortRange(t *testing.T) {
	tests := []struct {
		name          string
		annotation    string
		port          v1.ServicePort
		expectedStart int32
		expectedEnd   int32
		expectError   bool
	}{
		{
			name:       "valid port range match",
			annotation: "1000-2000:443",
			port: v1.ServicePort{
				Port: 443,
			},
			expectedStart: 1000,
			expectedEnd:   2000,
			expectError:   false,
		},
		{
			name:       "multiple port ranges match first",
			annotation: "1000-2000:443,3000-4000:80",
			port: v1.ServicePort{
				Port: 443,
			},
			expectedStart: 1000,
			expectedEnd:   2000,
			expectError:   false,
		},
		{
			name:       "multiple port ranges match second",
			annotation: "1000-2000:443,3000-4000:80",
			port: v1.ServicePort{
				Port: 80,
			},
			expectedStart: 3000,
			expectedEnd:   4000,
			expectError:   false,
		},
		{
			name:       "no match returns zero",
			annotation: "1000-2000:443,3000-4000:80",
			port: v1.ServicePort{
				Port: 8080,
			},
			expectedStart: 0,
			expectedEnd:   0,
			expectError:   false,
		},
		{
			name:       "invalid format missing colon",
			annotation: "1000-2000",
			port: v1.ServicePort{
				Port: 443,
			},
			expectedStart: 0,
			expectedEnd:   0,
			expectError:   true,
		},
		{
			name:       "invalid format missing dash",
			annotation: "1000:443",
			port: v1.ServicePort{
				Port: 443,
			},
			expectedStart: 0,
			expectedEnd:   0,
			expectError:   true,
		},
		{
			name:       "invalid format start port not number",
			annotation: "abc-2000:443",
			port: v1.ServicePort{
				Port: 443,
			},
			expectedStart: 0,
			expectedEnd:   0,
			expectError:   true,
		},
		{
			name:       "invalid format end port not number",
			annotation: "1000-xyz:443",
			port: v1.ServicePort{
				Port: 443,
			},
			expectedStart: 0,
			expectedEnd:   0,
			expectError:   true,
		},
		{
			name:       "invalid format start port >= end port",
			annotation: "2000-1000:443",
			port: v1.ServicePort{
				Port: 443,
			},
			expectedStart: 0,
			expectedEnd:   0,
			expectError:   true,
		},
		{
			name:       "invalid format start port < 1",
			annotation: "0-2000:443",
			port: v1.ServicePort{
				Port: 443,
			},
			expectedStart: 0,
			expectedEnd:   0,
			expectError:   true,
		},
		{
			name:       "invalid format end port > 65535",
			annotation: "1000-65536:443",
			port: v1.ServicePort{
				Port: 443,
			},
			expectedStart: 0,
			expectedEnd:   0,
			expectError:   true,
		},
		{
			name:       "valid boundary values",
			annotation: "1-65535:443",
			port: v1.ServicePort{
				Port: 443,
			},
			expectedStart: 1,
			expectedEnd:   65535,
			expectError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end, err := portRange(tt.annotation, tt.port)
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedStart, start)
				assert.Equal(t, tt.expectedEnd, end)
			}
		})
	}
}
