package clbv1

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/cloud-provider-alibaba-cloud/pkg/controller/service/reconcile/annotation"
	svcCtx "k8s.io/cloud-provider-alibaba-cloud/pkg/controller/service/reconcile/context"
	"k8s.io/cloud-provider-alibaba-cloud/pkg/model"
	prvd "k8s.io/cloud-provider-alibaba-cloud/pkg/provider"
	providerdryrun "k8s.io/cloud-provider-alibaba-cloud/pkg/provider/dryrun"
	"k8s.io/cloud-provider-alibaba-cloud/pkg/util/dryrun"
	"k8s.io/klog/v2/klogr"
)

type domainExtensionCall struct {
	operation      string
	loadBalancerID string
	port           int
	id             string
	domain         string
	certID         string
}

type domainExtensionTestCloud struct {
	prvd.Provider
	calls     []domainExtensionCall
	updateErr error
	addErr    error
	deleteErr error
}

func (p *domainExtensionTestCloud) SetDomainExtensionAttribute(_ context.Context, id, certID string) error {
	p.calls = append(p.calls, domainExtensionCall{operation: "update", id: id, certID: certID})
	return p.updateErr
}

func (p *domainExtensionTestCloud) CreateDomainExtension(_ context.Context, lbID string, port int, domain, certID string) error {
	p.calls = append(p.calls, domainExtensionCall{operation: "add", loadBalancerID: lbID, port: port, domain: domain, certID: certID})
	return p.addErr
}

func (p *domainExtensionTestCloud) DeleteDomainExtension(_ context.Context, id string) error {
	p.calls = append(p.calls, domainExtensionCall{operation: "delete", id: id})
	return p.deleteErr
}

func TestHTTPSDomainExtensionUpdate(t *testing.T) {
	old := model.DomainExtension{DomainExtensionId: "de-current", Domain: "example.com", ServerCertificateId: "cert-old"}
	desired := model.DomainExtension{Domain: "example.com", ServerCertificateId: "cert-new"}
	added := model.DomainExtension{Domain: "new.example.com", ServerCertificateId: "cert-added"}
	removed := model.DomainExtension{DomainExtensionId: "de-removed", Domain: "old.example.com", ServerCertificateId: "cert-removed"}
	updateCall := domainExtensionCall{operation: "update", id: "de-current", certID: "cert-new"}
	addCall := domainExtensionCall{operation: "add", loadBalancerID: "lb-test", port: 443, domain: "new.example.com", certID: "cert-added"}
	deleteCall := domainExtensionCall{operation: "delete", id: "de-removed"}
	apiErr := errors.New("certificate API failed")

	tests := []struct {
		name      string
		local     []model.DomainExtension
		remote    []model.DomainExtension
		updateErr error
		addErr    error
		deleteErr error
		wantCalls []domainExtensionCall
		wantErr   string
	}{
		{
			name:  "same domain uses remote binding and desired certificate",
			local: []model.DomainExtension{desired}, remote: []model.DomainExtension{old},
			wantCalls: []domainExtensionCall{updateCall},
		},
		{
			name:   "unchanged certificate makes no cloud calls",
			local:  []model.DomainExtension{{Domain: old.Domain, ServerCertificateId: old.ServerCertificateId}},
			remote: []model.DomainExtension{old},
		},
		{
			name: "only add", local: []model.DomainExtension{added},
			wantCalls: []domainExtensionCall{addCall},
		},
		{
			name: "only delete", remote: []model.DomainExtension{removed},
			wantCalls: []domainExtensionCall{deleteCall},
		},
		{
			name:  "update and add before delete",
			local: []model.DomainExtension{desired, added}, remote: []model.DomainExtension{old, removed},
			wantCalls: []domainExtensionCall{updateCall, addCall, deleteCall},
		},
		{
			name:  "update failure preserves old bindings",
			local: []model.DomainExtension{desired}, remote: []model.DomainExtension{old, removed},
			updateErr: apiErr, wantErr: apiErr.Error(),
			wantCalls: []domainExtensionCall{updateCall},
		},
		{
			name:  "add failure preserves old bindings",
			local: []model.DomainExtension{added}, remote: []model.DomainExtension{removed},
			addErr: apiErr, wantErr: apiErr.Error(),
			wantCalls: []domainExtensionCall{addCall},
		},
		{
			name:  "missing update binding ID fails before mutations",
			local: []model.DomainExtension{desired, added},
			remote: []model.DomainExtension{
				{Domain: old.Domain, ServerCertificateId: old.ServerCertificateId}, removed,
			},
			wantErr: "missing DomainExtensionId",
		},
		{
			name:    "missing delete binding ID fails before mutations",
			local:   []model.DomainExtension{added},
			remote:  []model.DomainExtension{{Domain: removed.Domain, ServerCertificateId: removed.ServerCertificateId}},
			wantErr: "missing DomainExtensionId",
		},
		{
			name: "delete failure is returned", remote: []model.DomainExtension{removed},
			deleteErr: apiErr, wantErr: apiErr.Error(),
			wantCalls: []domainExtensionCall{deleteCall},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cloud := &domainExtensionTestCloud{
				Provider:  getMockCloudProvider(),
				updateErr: tt.updateErr, addErr: tt.addErr, deleteErr: tt.deleteErr,
			}
			svc := &v1.Service{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{
				annotation.Annotation(annotation.DomainExtensions): "",
			}}}
			reqCtx := &svcCtx.RequestContext{
				Ctx: context.Background(), Service: svc,
				Anno: annotation.NewAnnotationRequest(svc), Log: klogr.New(),
			}
			listener := &https{mgr: NewListenerManager(cloud)}
			err := listener.Update(reqCtx, UpdateAction{
				lbId: "lb-test",
				local: model.ListenerAttribute{
					ListenerPort: 443, Protocol: model.HTTPS, Status: model.Running,
					DomainExtensions: tt.local,
				},
				remote: model.ListenerAttribute{
					ListenerPort: 443, Protocol: model.HTTPS, Status: model.Running,
					DomainExtensions: tt.remote,
				},
			})
			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.wantCalls, cloud.calls)
		})
	}
}

func TestHTTPSDomainExtensionUpdateDryRun(t *testing.T) {
	dryrun.Message.Lock.Lock()
	previous, existed := dryrun.Message.Data[dryrun.SLB]
	delete(dryrun.Message.Data, dryrun.SLB)
	dryrun.Message.Lock.Unlock()
	t.Cleanup(func() {
		dryrun.Message.Lock.Lock()
		defer dryrun.Message.Lock.Unlock()
		if existed {
			dryrun.Message.Data[dryrun.SLB] = previous
		} else {
			delete(dryrun.Message.Data, dryrun.SLB)
		}
	})

	svc := &v1.Service{ObjectMeta: metav1.ObjectMeta{
		Namespace: "test", Name: "clb-dryrun-certificates",
		Annotations: map[string]string{annotation.Annotation(annotation.DomainExtensions): ""},
	}}
	ctx := context.WithValue(context.Background(), dryrun.ContextService, svc)
	reqCtx := &svcCtx.RequestContext{
		Ctx: ctx, Service: svc, Anno: annotation.NewAnnotationRequest(svc), Log: klogr.New(),
	}
	cloud := &providerdryrun.DryRunCloud{DryRunSLB: providerdryrun.NewDryRunSLB(nil, nil)}
	listener := &https{mgr: NewListenerManager(cloud)}
	err := listener.Update(reqCtx, UpdateAction{
		lbId: "lb-test",
		local: model.ListenerAttribute{
			ListenerPort: 443, Protocol: model.HTTPS, Status: model.Running,
			DomainExtensions: []model.DomainExtension{
				{Domain: "update.example.com", ServerCertificateId: "cert-new"},
				{Domain: "new.example.com", ServerCertificateId: "cert-added"},
			},
		},
		remote: model.ListenerAttribute{
			ListenerPort: 443, Protocol: model.HTTPS, Status: model.Running,
			DomainExtensions: []model.DomainExtension{
				{DomainExtensionId: "de-update", Domain: "update.example.com", ServerCertificateId: "cert-old"},
				{DomainExtensionId: "de-delete", Domain: "old.example.com", ServerCertificateId: "cert-removed"},
			},
		},
	})

	assert.ErrorContains(t, err, providerdryrun.MTypeSetDomainExtensionAttribute)
	assert.ErrorContains(t, err, providerdryrun.MTypeCreateDomainExtension)
	assert.ErrorContains(t, err, providerdryrun.MTypeDeleteDomainExtension)
	dryrun.Message.Lock.RLock()
	var codes []string
	for _, item := range dryrun.Message.Data[dryrun.SLB].ItemResults {
		codes = append(codes, item.MessageCode)
	}
	dryrun.Message.Lock.RUnlock()
	assert.Subset(t, codes, []string{
		providerdryrun.CodeSetDomainExtensionAttribute,
		providerdryrun.CodeCreateDomainExtension,
		providerdryrun.CodeDeleteDomainExtension,
	})
}
