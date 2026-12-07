package clbv1

import (
	"context"
	"fmt"
	"github.com/stretchr/testify/assert"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	ctrlCfg "k8s.io/cloud-provider-alibaba-cloud/pkg/config"
	"k8s.io/cloud-provider-alibaba-cloud/pkg/controller/helper"
	"k8s.io/cloud-provider-alibaba-cloud/pkg/controller/service/reconcile/annotation"
	"k8s.io/cloud-provider-alibaba-cloud/pkg/model"
	"k8s.io/cloud-provider-alibaba-cloud/pkg/model/tag"
	"k8s.io/cloud-provider-alibaba-cloud/pkg/provider/alibaba/base"
	"k8s.io/cloud-provider-alibaba-cloud/pkg/provider/vmock"
	"k8s.io/cloud-provider-alibaba-cloud/pkg/util"
	"reflect"
	"testing"
	"time"
)

type ipv6MockCloud struct {
	vmock.MockCloud
}

func (m *ipv6MockCloud) DescribeLoadBalancer(ctx context.Context, mdl *model.LoadBalancer) error {
	if err := m.MockCloud.DescribeLoadBalancer(ctx, mdl); err != nil {
		return err
	}
	mdl.LoadBalancerAttribute.AddressIPVersion = model.IPv6
	return nil
}

func TestCreateLB(t *testing.T) {
	vgm, err := getTestVGroupManager()
	if err != nil {
		t.Error(err)
	}
	builder := &ModelBuilder{
		LoadBalancerMgr: NewLoadBalancerManager(getMockCloudProvider()),
		ListenerMgr:     NewListenerManager(getMockCloudProvider()),
		VGroupMgr:       vgm,
	}
	applier := NewModelApplier(NewLoadBalancerManager(getMockCloudProvider()),
		NewListenerManager(getMockCloudProvider()), vgm)

	// create new lb
	svc := getDefaultService()
	svc.Spec.Ports = []v1.ServicePort{
		{
			Name:       "tcp",
			Port:       80,
			TargetPort: intstr.FromInt(80),
			NodePort:   80,
			Protocol:   v1.ProtocolTCP,
		},
		{
			Name:       "udp",
			Port:       53,
			TargetPort: intstr.FromInt(53),
			NodePort:   53,
			Protocol:   v1.ProtocolTCP,
		},
		{
			Name:       "http",
			Port:       8080,
			TargetPort: intstr.FromInt(8080),
			NodePort:   8080,
			Protocol:   v1.ProtocolTCP,
		},
		{
			Name:       "https",
			Port:       443,
			TargetPort: intstr.FromInt(443),
			NodePort:   443,
			Protocol:   v1.ProtocolTCP,
		},
	}
	svc.Annotations[annotation.Annotation(annotation.ProtocolPort)] = "tcp:80,udp:53,http:8080,https:443"

	reqCtx := getReqCtx(svc)
	localModel, err := builder.Instance(LocalModel).Build(reqCtx)
	if err != nil {
		t.Error(err)
	}
	_, err = applier.Apply(reqCtx, localModel)
	if err != nil {
		t.Error(err)
	}
}

func TestSyncLB(t *testing.T) {
	vgm, err := getTestVGroupManager()
	if err != nil {
		t.Error(err)
	}
	builder := &ModelBuilder{
		LoadBalancerMgr: NewLoadBalancerManager(getMockCloudProvider()),
		ListenerMgr:     NewListenerManager(getMockCloudProvider()),
		VGroupMgr:       vgm,
	}

	applier := NewModelApplier(NewLoadBalancerManager(getMockCloudProvider()),
		NewListenerManager(getMockCloudProvider()), vgm)

	svc := getDefaultService()
	svc.Spec.Ports = []v1.ServicePort{
		{
			Name:       "tcp",
			Port:       80,
			TargetPort: intstr.FromInt(80),
			NodePort:   80,
			Protocol:   v1.ProtocolTCP,
		},
		{
			Name:       "udp",
			Port:       53,
			TargetPort: intstr.FromInt(53),
			NodePort:   53,
			Protocol:   v1.ProtocolTCP,
		},
		{
			Name:       "http",
			Port:       8080,
			TargetPort: intstr.FromInt(8080),
			NodePort:   8080,
			Protocol:   v1.ProtocolTCP,
		},
		{
			Name:       "https",
			Port:       443,
			TargetPort: intstr.FromInt(443),
			NodePort:   443,
			Protocol:   v1.ProtocolTCP,
		},
	}
	svc.Annotations[annotation.Annotation(annotation.LoadBalancerId)] = vmock.ExistLBID
	svc.Annotations[annotation.Annotation(annotation.OverrideListener)] = "true"
	svc.Annotations[annotation.Annotation(annotation.Spec)] = "slb.s2.small"
	svc.Annotations[annotation.Annotation(annotation.ChargeType)] = "paybybandwidth"
	svc.Annotations[annotation.Annotation(annotation.Bandwidth)] = "5"
	svc.Annotations[annotation.Annotation(annotation.DeleteProtection)] = "off"
	svc.Annotations[annotation.Annotation(annotation.LoadBalancerName)] = "new-lb-name"
	svc.Annotations[annotation.Annotation(annotation.ModificationProtection)] = "NonProtection"

	svc.Annotations[annotation.Annotation(annotation.AclID)] = "acl-id"
	svc.Annotations[annotation.Annotation(annotation.AclStatus)] = string(model.OnFlag)
	svc.Annotations[annotation.Annotation(annotation.AclType)] = "white"
	svc.Annotations[annotation.Annotation(annotation.Scheduler)] = "wrr"
	svc.Annotations[annotation.Annotation(annotation.PersistenceTimeout)] = "10"
	svc.Annotations[annotation.Annotation(annotation.EstablishedTimeout)] = "12"
	svc.Annotations[annotation.Annotation(annotation.EnableHttp2)] = "false"
	svc.Annotations[annotation.Annotation(annotation.IdleTimeout)] = "60"
	svc.Annotations[annotation.Annotation(annotation.RequestTimeout)] = "30"
	svc.Annotations[annotation.Annotation(annotation.ConnectionDrain)] = "on"
	svc.Annotations[annotation.Annotation(annotation.ConnectionDrainTimeout)] = "30"
	svc.Annotations[annotation.Annotation(annotation.Cookie)] = "test-cookie"
	svc.Annotations[annotation.Annotation(annotation.CookieTimeout)] = "60"
	svc.Annotations[annotation.Annotation(annotation.SessionStick)] = "on"
	svc.Annotations[annotation.Annotation(annotation.SessionStickType)] = "insert"
	svc.Annotations[annotation.Annotation(annotation.XForwardedForProto)] = "on"

	svc.Annotations[annotation.Annotation(annotation.ProtocolPort)] = "tcp:80,udp:53,http:8080,https:443"
	svc.Annotations[annotation.Annotation(annotation.CertID)] = "cert-id"
	svc.Annotations[annotation.Annotation(annotation.ForwardPort)] = "8080:443"

	svc.Annotations[annotation.Annotation(annotation.HealthyThreshold)] = "6"
	svc.Annotations[annotation.Annotation(annotation.UnhealthyThreshold)] = "5"
	svc.Annotations[annotation.Annotation(annotation.HealthCheckConnectTimeout)] = "3"
	svc.Annotations[annotation.Annotation(annotation.HealthCheckConnectPort)] = "80"
	svc.Annotations[annotation.Annotation(annotation.HealthCheckInterval)] = "5"
	svc.Annotations[annotation.Annotation(annotation.HealthCheckDomain)] = "foo2.bar.com"
	svc.Annotations[annotation.Annotation(annotation.HealthCheckURI)] = "/test2/index.html"
	svc.Annotations[annotation.Annotation(annotation.HealthCheckHTTPCode)] = "http_2xx,http_3xx"
	svc.Annotations[annotation.Annotation(annotation.HealthCheckType)] = "tcp"
	svc.Annotations[annotation.Annotation(annotation.HealthCheckFlag)] = "on"
	svc.Annotations[annotation.Annotation(annotation.HealthCheckTimeout)] = "3"
	svc.Annotations[annotation.Annotation(annotation.HealthCheckMethod)] = "get"

	reqCtx := getReqCtx(svc)
	localModel, err := builder.Instance(LocalModel).Build(reqCtx)
	if err != nil {
		t.Error(err)
	}
	_, err = applier.Apply(reqCtx, localModel)
	if err != nil {
		t.Error(err)
	}
}

func TestDeleteLB(t *testing.T) {
	vgm, err := getTestVGroupManager()
	if err != nil {
		t.Error(err)
	}
	builder := &ModelBuilder{
		LoadBalancerMgr: NewLoadBalancerManager(getMockCloudProvider()),
		ListenerMgr:     NewListenerManager(getMockCloudProvider()),
		VGroupMgr:       vgm,
	}

	applier := NewModelApplier(NewLoadBalancerManager(getMockCloudProvider()),
		NewListenerManager(getMockCloudProvider()), vgm)

	// delete auto-created lb
	svc := getDefaultService()
	svc.UID = types.UID(SvcUID)
	svc.ObjectMeta.Finalizers = []string{helper.ServiceFinalizer}
	svc.ObjectMeta.DeletionTimestamp = &metav1.Time{Time: time.Now()}
	svc.Labels = map[string]string{helper.LabelServiceHash: helper.GetServiceHash(svc)}
	reqCtx := getReqCtx(svc)
	localModel, err := builder.Instance(LocalModel).Build(reqCtx)
	if err != nil {
		t.Error(err)
	}
	_, err = applier.Apply(reqCtx, localModel)
	if err != nil {
		t.Error(err)
	}

	// reuse slb
	reqCtx = getReqCtx(getDefaultService())
	reqCtx.Service.Annotations[annotation.Annotation(annotation.LoadBalancerId)] = "exist-lb"
	reqCtx.Service.Annotations[annotation.Annotation(annotation.OverrideListener)] = "true"
	reqCtx.Service.ObjectMeta.Finalizers = []string{"service.k8s.alibaba/resources"}
	reqCtx.Service.ObjectMeta.DeletionTimestamp = &metav1.Time{Time: time.Now()}

	localModel, err = builder.Instance(LocalModel).Build(reqCtx)
	if err != nil {
		t.Error(err)
	}
	_, err = applier.Apply(reqCtx, localModel)
	if err != nil {
		t.Error(err)
	}
}

func TestModelApplier_Apply_PreserveIPv6LoadBalancerOnDelete(t *testing.T) {
	cloud := &ipv6MockCloud{MockCloud: getMockCloudProvider().(vmock.MockCloud)}
	vgm, err := NewVGroupManager(getFakeKubeClient(), cloud)
	assert.NoError(t, err)

	builder := NewModelBuilder(
		NewLoadBalancerManager(cloud),
		NewListenerManager(cloud),
		vgm,
	)
	applier := NewModelApplier(
		NewLoadBalancerManager(cloud),
		NewListenerManager(cloud),
		vgm,
	)

	svc := getDefaultService()
	svc.UID = types.UID(SvcUID)
	svc.DeletionTimestamp = &metav1.Time{Time: time.Now()}
	svc.Annotations[annotation.Annotation(annotation.PreserveLBOnDelete)] = "true"

	reqCtx := getReqCtx(svc)
	localModel, err := builder.Instance(LocalModel).Build(reqCtx)
	assert.NoError(t, err)
	assert.True(t, localModel.LoadBalancerAttribute.PreserveOnDelete)

	_, err = applier.Apply(reqCtx, localModel)
	assert.NoError(t, err)
}

type preserveVGroupCloud struct {
	vmock.MockCloud
}

func (c *preserveVGroupCloud) DeleteVServerGroup(ctx context.Context, id string) error {
	return fmt.Errorf("delete vserver group %s", id)
}

func (c *preserveVGroupCloud) RemoveVServerGroupBackendServers(ctx context.Context, id, backends string) error {
	return fmt.Errorf("remove backends from %s", id)
}

func TestPreserveOnDeleteResources(t *testing.T) {
	deleted := metav1.Now()
	tests := []struct {
		name          string
		deleting      bool
		serviceType   v1.ServiceType
		preserve      bool
		wantPreserved bool
	}{
		{name: "preserve deleted service", deleting: true, serviceType: v1.ServiceTypeLoadBalancer, preserve: true, wantPreserved: true},
		{name: "preserve after type change", serviceType: v1.ServiceTypeClusterIP, preserve: true, wantPreserved: true},
		{name: "delete without preserve", deleting: true, serviceType: v1.ServiceTypeLoadBalancer},
		{name: "normal reconcile with preserve", serviceType: v1.ServiceTypeLoadBalancer, preserve: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := getDefaultService()
			svc.Spec.Type = tt.serviceType
			if tt.deleting {
				svc.DeletionTimestamp = &deleted
			}
			reqCtx := getReqCtx(svc)
			local := &model.LoadBalancer{
				NamespacedName: util.NamespacedName(svc),
				LoadBalancerAttribute: model.LoadBalancerAttribute{
					PreserveOnDelete: tt.preserve,
				},
			}
			remote := &model.LoadBalancer{
				LoadBalancerAttribute: model.LoadBalancerAttribute{LoadBalancerId: "lb-1"},
				Listeners: []model.ListenerAttribute{{
					ListenerPort: 80,
					NamedKey: &model.ListenerNamedKey{
						CID: base.CLUSTER_ID, Namespace: svc.Namespace, ServiceName: svc.Name,
					},
				}},
			}
			_, _, deletions, err := buildActionsForListeners(reqCtx, local, remote)
			assert.NoError(t, err)
			if tt.wantPreserved {
				assert.Empty(t, deletions)
			} else {
				assert.Len(t, deletions, 1)
			}

			cloud := &preserveVGroupCloud{MockCloud: getMockCloudProvider().(vmock.MockCloud)}
			applier := &ModelApplier{vGroupMgr: &VGroupManager{cloud: cloud}}
			for _, vg := range []model.VServerGroup{
				{VGroupId: "managed", NamedKey: &model.VGroupNamedKey{
					CID: base.CLUSTER_ID, Namespace: svc.Namespace, ServiceName: svc.Name,
				}},
				{VGroupId: "user", IsUserManaged: true, Backends: []model.BackendAttribute{{ServerId: "ecs-1"}}},
			} {
				remote.VServerGroups = []model.VServerGroup{vg}
				err := applier.cleanup(reqCtx, local, remote)
				if tt.wantPreserved {
					assert.NoError(t, err)
				} else {
					assert.Error(t, err)
				}
			}
		})
	}
}

func TestBuildRemoteModel(t *testing.T) {
	vgm, err := getTestVGroupManager()
	if err != nil {
		t.Error(err)
	}
	builder := &ModelBuilder{
		LoadBalancerMgr: NewLoadBalancerManager(getMockCloudProvider()),
		ListenerMgr:     NewListenerManager(getMockCloudProvider()),
		VGroupMgr:       vgm,
	}
	svc := getDefaultService()
	svc.UID = types.UID(SvcUID)
	_, err = builder.Instance(RemoteModel).Build(getReqCtx(svc))
	if err != nil {
		t.Error(err)
	}
}

func TestSyncVGroups(t *testing.T) {
	vgm, err := getTestVGroupManager()
	if err != nil {
		t.Error(err)
	}
	builder := &ModelBuilder{
		LoadBalancerMgr: NewLoadBalancerManager(getMockCloudProvider()),
		ListenerMgr:     NewListenerManager(getMockCloudProvider()),
		VGroupMgr:       vgm,
	}

	applier := NewModelApplier(NewLoadBalancerManager(getMockCloudProvider()),
		NewListenerManager(getMockCloudProvider()), vgm)

	svc := getDefaultService()
	svc.Spec.Ports = []v1.ServicePort{
		{
			Name:       "tcp",
			Port:       80,
			TargetPort: intstr.FromInt(80),
			NodePort:   80,
			Protocol:   v1.ProtocolTCP,
		},
		{
			Name:       "udp",
			Port:       53,
			TargetPort: intstr.FromInt(53),
			NodePort:   53,
			Protocol:   v1.ProtocolTCP,
		},
		{
			Name:       "http",
			Port:       8080,
			TargetPort: intstr.FromInt(8080),
			NodePort:   8080,
			Protocol:   v1.ProtocolTCP,
		},
		{
			Name:       "https",
			Port:       443,
			TargetPort: intstr.FromInt(443),
			NodePort:   443,
			Protocol:   v1.ProtocolTCP,
		},
	}

	// cluster mode
	reqCtx := getReqCtx(svc.DeepCopy())
	reqCtx.Service.Spec.ExternalTrafficPolicy = v1.ServiceExternalTrafficPolicyType(v1.ServiceInternalTrafficPolicyCluster)
	reqCtx.Service.UID = types.UID(SvcUID)
	reqCtx.Service.Annotations = nil
	localModel, err := builder.Instance(LocalModel).Build(reqCtx)
	if err != nil {
		t.Error(err)
	}
	_, err = applier.Apply(reqCtx, localModel)
	if err != nil {
		t.Error(err)
	}

	//local mode
	reqCtx = getReqCtx(svc.DeepCopy())
	reqCtx.Service.Spec.ExternalTrafficPolicy = v1.ServiceExternalTrafficPolicyType(v1.ServiceInternalTrafficPolicyLocal)
	reqCtx.Service.UID = types.UID(SvcUID)
	localModel, err = builder.Instance(LocalModel).Build(reqCtx)
	if err != nil {
		t.Error(err)
	}
	_, err = applier.Apply(reqCtx, localModel)
	if err != nil {
		t.Error(err)
	}

	// eni mode
	reqCtx = getReqCtx(svc.DeepCopy())
	reqCtx.Service.Annotations = map[string]string{annotation.BackendType: model.ENIBackendType}
	reqCtx.Service.UID = types.UID(SvcUID)
	localModel, err = builder.Instance(LocalModel).Build(reqCtx)
	if err != nil {
		t.Error(err)
	}
	_, err = applier.Apply(reqCtx, localModel)
	if err != nil {
		t.Error(err)
	}

	// reuse vServerGroup: cluster traffic policy
	reqCtx = getReqCtx(getDefaultService())
	reqCtx.Service.Annotations[annotation.Annotation(annotation.LoadBalancerId)] = vmock.ExistLBID
	reqCtx.Service.Annotations[annotation.Annotation(annotation.VGroupPort)] = fmt.Sprintf("%s:%d", vmock.ExistVGroupID, 80)
	reqCtx.Service.Annotations[annotation.Annotation(annotation.VGroupWeight)] = "80"
	localModel, err = builder.Instance(LocalModel).Build(reqCtx)
	if err != nil {
		t.Error(err)
	}
	_, err = applier.Apply(reqCtx, localModel)
	if err != nil {
		t.Error(err)
	}

	// reuse vServerGroup: local traffic policy
	reqCtx = getReqCtx(getDefaultService())
	reqCtx.Service.Annotations[annotation.Annotation(annotation.LoadBalancerId)] = vmock.ExistLBID
	reqCtx.Service.Annotations[annotation.Annotation(annotation.VGroupPort)] = fmt.Sprintf("%s:%d", vmock.ExistVGroupID, 80)
	reqCtx.Service.Annotations[annotation.Annotation(annotation.VGroupWeight)] = "0"
	reqCtx.Service.Spec.ExternalTrafficPolicy = v1.ServiceExternalTrafficPolicyTypeLocal
	localModel, err = builder.Instance(LocalModel).Build(reqCtx)
	if err != nil {
		t.Error(err)
	}
	_, err = applier.Apply(reqCtx, localModel)
	if err != nil {
		t.Error(err)
	}

	// EndpointSlice
	_ = utilfeature.DefaultMutableFeatureGate.SetFromMap(map[string]bool{string(ctrlCfg.EndpointSlice): true})
	reqCtx = getReqCtx(getDefaultService())
	localModel, err = builder.Instance(LocalModel).Build(reqCtx)
	if err != nil {
		t.Error(err)
	}
	_, err = applier.Apply(reqCtx, localModel)
	if err != nil {
		t.Error(err)
	}
	_ = utilfeature.DefaultMutableFeatureGate.SetFromMap(map[string]bool{string(ctrlCfg.EndpointSlice): false})

	// filter out by label
	reqCtx = getReqCtx(getDefaultService())
	reqCtx.Service.Annotations[annotation.Annotation(annotation.BackendLabel)] = "app=nginx"
	localModel, err = builder.Instance(LocalModel).Build(reqCtx)
	if err != nil {
		t.Error(err)
	}
	_, err = applier.Apply(reqCtx, localModel)
	if err != nil {
		t.Error(err)
	}

	// string targetPort
	reqCtx = getReqCtx(getDefaultService())
	reqCtx.Service.Spec.Ports = []v1.ServicePort{
		{
			Name:       "tcp",
			Port:       80,
			TargetPort: intstr.FromString("tcp"),
			NodePort:   80,
			Protocol:   v1.ProtocolTCP,
		},
	}
	reqCtx.Service.Annotations[annotation.BackendType] = model.ENIBackendType
	localModel, err = builder.Instance(LocalModel).Build(reqCtx)
	if err != nil {
		t.Error(err)
	}
	assert.Equal(t, localModel.VServerGroups[0].VGroupName, "k8s/tcp/test/default/clusterid")
	_, err = applier.Apply(reqCtx, localModel)
	if err != nil {
		t.Error(err)
	}
}

func TestBuildActionsToUpdate(t *testing.T) {
	svc := getDefaultService()
	reqCtx := getReqCtx(svc)
	listener := func(port int, protocol string) model.ListenerAttribute {
		return model.ListenerAttribute{
			Description: fmt.Sprintf("%d-%s", port, protocol),
			NamedKey: &model.ListenerNamedKey{
				Prefix:      model.DEFAULT_PREFIX,
				CID:         base.CLUSTER_ID,
				Namespace:   "ut-test",
				ServiceName: "test-name",
				Port:        int32(port),
			},
			Protocol:     protocol,
			ListenerPort: port,
		}
	}

	listenerWithVGroupId := func(port int, protocol string, vGroupId string) model.ListenerAttribute {
		l := listener(port, protocol)
		l.VGroupId = vGroupId
		return l
	}

	listenerForwardedTo := func(port, forward int, protocol string) model.ListenerAttribute {
		l := listener(port, protocol)
		l.ListenerForward = model.OnFlag
		l.ForwardPort = forward
		return l
	}

	createAction := func(listener model.ListenerAttribute) CreateAction {
		return CreateAction{
			listener: listener,
		}
	}

	updateAction := func(local, remote model.ListenerAttribute) UpdateAction {
		return UpdateAction{
			local:  local,
			remote: remote,
		}
	}

	deleteAction := func(listener model.ListenerAttribute) DeleteAction {
		return DeleteAction{
			listener: listener,
		}
	}

	compareListenerAction := func(a, b listenerAction) bool {
		if a.ActionType != b.ActionType {
			return false
		}
		switch a.ActionType {
		case listenerActionTypeCreate:
			return reflect.DeepEqual(a.Create, b.Create)
		case listenerActionTypeUpdate:
			return reflect.DeepEqual(a.Update.local, b.Update.local) && reflect.DeepEqual(a.Update.remote, b.Update.remote)
		case listenerActionTypeDelete:
			return reflect.DeepEqual(a.Delete.listener, b.Delete.listener)
		}
		return false
	}

	compareListenerActions := func(a, b []listenerAction) bool {
		if len(a) != len(b) {
			return false
		}
		for _, a := range a {
			found := false
			for _, b := range b {
				if compareListenerAction(a, b) {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		}
		return true
	}

	cases := []struct {
		name   string
		create []CreateAction
		update []UpdateAction
		delete []DeleteAction
		// expect
		before []listenerAction
		wait   []listenerAction
		after  []listenerAction
	}{
		{
			name: "create-update-delete",
			create: []CreateAction{
				createAction(listener(80, model.TCP)),
				createAction(listenerWithVGroupId(443, model.TCP, "vsg-1")),
			},
			update: []UpdateAction{
				updateAction(listener(444, model.TCP), listener(444, model.TCP)),
			},
			delete: []DeleteAction{
				deleteAction(listener(445, model.TCP)),
			},
			before: []listenerAction{
				{ActionType: listenerActionTypeCreate, Create: createAction(listenerWithVGroupId(443, model.TCP, "vsg-1"))},
				{ActionType: listenerActionTypeDelete, Delete: deleteAction(listener(445, model.TCP))},
			},
			wait: []listenerAction{
				{ActionType: listenerActionTypeCreate, Create: createAction(listener(80, model.TCP))},
				{ActionType: listenerActionTypeUpdate, Update: updateAction(listener(444, model.TCP), listener(444, model.TCP))},
			},
		},
		{
			name: "forward port",
			create: []CreateAction{
				createAction(listener(443, model.HTTPS)),
				createAction(listenerForwardedTo(80, 443, model.HTTP)),
			},
			wait: []listenerAction{
				{ActionType: listenerActionTypeCreate, Create: createAction(listener(443, model.HTTPS))},
			},
			after: []listenerAction{
				{ActionType: listenerActionTypeCreate, Create: createAction(listenerForwardedTo(80, 443, model.HTTP))},
			},
		},
		{
			name: "forward port delete",
			delete: []DeleteAction{
				deleteAction(listenerForwardedTo(80, 443, model.HTTP)),
				deleteAction(listener(443, model.HTTPS)),
			},
			before: []listenerAction{
				{ActionType: listenerActionTypeDelete, Delete: deleteAction(listenerForwardedTo(80, 443, model.HTTP))},
			},
			after: []listenerAction{
				{ActionType: listenerActionTypeDelete, Delete: deleteAction(listener(443, model.HTTPS))},
			},
		},
		{
			name: "port recreate",
			create: []CreateAction{
				createAction(listener(80, model.UDP)),
			},
			delete: []DeleteAction{
				deleteAction(listener(80, model.TCP)),
			},
			before: []listenerAction{
				{ActionType: listenerActionTypeDelete, Delete: deleteAction(listener(80, model.TCP))},
			},
			wait: []listenerAction{
				{ActionType: listenerActionTypeCreate, Create: createAction(listener(80, model.UDP))},
			},
		},
		{
			name: "port recreate with existing vgroup id",
			create: []CreateAction{
				createAction(listenerWithVGroupId(80, model.UDP, "vsg-1")),
			},
			delete: []DeleteAction{
				deleteAction(listener(80, model.TCP)),
			},
			before: []listenerAction{
				{ActionType: listenerActionTypeDelete, Delete: deleteAction(listener(80, model.TCP))},
			},
			after: []listenerAction{
				{ActionType: listenerActionTypeCreate, Create: createAction(listenerWithVGroupId(80, model.UDP, "vsg-1"))},
			},
		},
		{
			name: "port recreate with forwarded port before",
			create: []CreateAction{
				createAction(listener(80, model.UDP)),
			},
			delete: []DeleteAction{
				deleteAction(listenerForwardedTo(80, 443, model.HTTP)),
				deleteAction(listener(443, model.HTTPS)),
			},
			before: []listenerAction{
				{ActionType: listenerActionTypeDelete, Delete: deleteAction(listenerForwardedTo(80, 443, model.HTTP))},
			},
			wait: []listenerAction{
				{ActionType: listenerActionTypeCreate, Create: createAction(listener(80, model.UDP))},
			},
			after: []listenerAction{
				{ActionType: listenerActionTypeDelete, Delete: deleteAction(listener(443, model.HTTPS))},
			},
		},
		{
			name: "port recreate with forwarded port before 2",
			create: []CreateAction{
				createAction(listener(443, model.UDP)),
			},
			delete: []DeleteAction{
				deleteAction(listenerForwardedTo(80, 443, model.HTTP)),
				deleteAction(listener(443, model.HTTPS)),
			},
			before: []listenerAction{
				{ActionType: listenerActionTypeDelete, Delete: deleteAction(listenerForwardedTo(80, 443, model.HTTP))},
			},
			wait: []listenerAction{
				{ActionType: listenerActionTypeCreate, Create: createAction(listener(443, model.UDP))},
			},
			after: []listenerAction{
				{ActionType: listenerActionTypeDelete, Delete: deleteAction(listener(443, model.HTTPS))},
			},
		},
		{
			name: "port recreate to forwarded port",
			create: []CreateAction{
				createAction(listenerForwardedTo(80, 443, model.HTTP)),
			},
			delete: []DeleteAction{
				deleteAction(listener(80, model.HTTP)),
			},
			before: []listenerAction{
				{ActionType: listenerActionTypeDelete, Delete: deleteAction(listener(80, model.HTTP))},
			},
			after: []listenerAction{
				{ActionType: listenerActionTypeCreate, Create: createAction(listenerForwardedTo(80, 443, model.HTTP))},
			},
		},
		{
			name: "update to another vgroup",
			update: []UpdateAction{
				updateAction(listener(80, model.TCP), listenerWithVGroupId(80, model.TCP, "vsg-1")),
			},
			wait: []listenerAction{
				{ActionType: listenerActionTypeUpdate, Update: updateAction(listener(80, model.TCP), listenerWithVGroupId(80, model.TCP, "vsg-1"))},
			},
		},
		{
			name: "update to another existing vgroup",
			update: []UpdateAction{
				updateAction(listenerWithVGroupId(80, model.TCP, "vsg-2"), listenerWithVGroupId(80, model.TCP, "vsg-1")),
			},
			before: []listenerAction{
				{ActionType: listenerActionTypeUpdate, Update: updateAction(listenerWithVGroupId(80, model.TCP, "vsg-2"), listenerWithVGroupId(80, model.TCP, "vsg-1"))},
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			before, wait, after := buildActionsToUpdate(reqCtx, c.create, c.update, c.delete)
			assert.Equal(t, true, compareListenerActions(before, c.before))
			assert.Equal(t, true, compareListenerActions(wait, c.wait))
			assert.Equal(t, true, compareListenerActions(after, c.after))
		})
	}
}

func TestIsLoadBalancerReusable(t *testing.T) {
	svc := getDefaultService()
	reqCtx := getReqCtx(svc)

	t.Run("reusable - no special tags", func(t *testing.T) {
		tags := []tag.Tag{
			{Key: "env", Value: "test"},
		}
		ok, reason := isLoadBalancerReusable(reqCtx, tags, "192.168.0.1")
		assert.True(t, ok)
		assert.Empty(t, reason)
	})

	t.Run("not reusable - has kubernetes tag", func(t *testing.T) {
		tags := []tag.Tag{
			{Key: helper.TAGKEY, Value: "test"},
		}
		ok, reason := isLoadBalancerReusable(reqCtx, tags, "192.168.0.1")
		assert.False(t, ok)
		assert.Contains(t, reason, "can not reuse loadbalancer created by kubernetes")
	})

	t.Run("not reusable - has ack.aliyun.com tag", func(t *testing.T) {
		tags := []tag.Tag{
			{Key: util.ClusterTagKey, Value: "test"},
		}
		ok, reason := isLoadBalancerReusable(reqCtx, tags, "192.168.0.1")
		assert.False(t, ok)
		assert.Contains(t, reason, "can not reuse loadbalancer created by kubernetes")
	})

	t.Run("reusable - with eip", func(t *testing.T) {
		svc := getDefaultService()
		svc.Annotations[annotation.Annotation(annotation.ExternalIPType)] = "eip"
		reqCtx := getReqCtx(svc)
		tags := []tag.Tag{}
		ok, reason := isLoadBalancerReusable(reqCtx, tags, "192.168.0.1")
		assert.True(t, ok)
		assert.Empty(t, reason)
	})

	t.Run("not reusable - ip mismatch", func(t *testing.T) {
		svc := getDefaultService()
		svc.Status.LoadBalancer.Ingress = []v1.LoadBalancerIngress{
			{IP: "10.0.0.1"},
		}
		reqCtx := getReqCtx(svc)
		tags := []tag.Tag{}
		ok, reason := isLoadBalancerReusable(reqCtx, tags, "192.168.0.1")
		assert.False(t, ok)
		assert.Contains(t, reason, "cannot be bound to ip")
	})

	t.Run("reusable - ip match", func(t *testing.T) {
		svc := getDefaultService()
		svc.Status.LoadBalancer.Ingress = []v1.LoadBalancerIngress{
			{IP: "192.168.0.1"},
		}
		reqCtx := getReqCtx(svc)
		tags := []tag.Tag{}
		ok, reason := isLoadBalancerReusable(reqCtx, tags, "192.168.0.1")
		assert.True(t, ok)
		assert.Empty(t, reason)
	})

	t.Run("reusable - hostname", func(t *testing.T) {
		svc := getDefaultService()
		svc.Status.LoadBalancer.Ingress = []v1.LoadBalancerIngress{
			{Hostname: "test.example.com"},
		}
		reqCtx := getReqCtx(svc)
		tags := []tag.Tag{}
		ok, reason := isLoadBalancerReusable(reqCtx, tags, "192.168.0.1")
		assert.True(t, ok)
		assert.Empty(t, reason)
	})
}

func TestHasDeleteActionToPort(t *testing.T) {
	t.Run("has delete action", func(t *testing.T) {
		actions := []DeleteAction{
			{listener: model.ListenerAttribute{ListenerPort: 80}},
			{listener: model.ListenerAttribute{ListenerPort: 443}},
		}
		result := hasDeleteActionToPort(80, actions)
		assert.True(t, result)
	})

	t.Run("no delete action", func(t *testing.T) {
		actions := []DeleteAction{
			{listener: model.ListenerAttribute{ListenerPort: 443}},
		}
		result := hasDeleteActionToPort(80, actions)
		assert.False(t, result)
	})

	t.Run("empty actions", func(t *testing.T) {
		actions := []DeleteAction{}
		result := hasDeleteActionToPort(80, actions)
		assert.False(t, result)
	})
}

func TestHasDeleteActionForwardedTo(t *testing.T) {
	t.Run("has forward delete action", func(t *testing.T) {
		action := DeleteAction{
			listener: model.ListenerAttribute{ListenerPort: 80},
		}
		actions := []DeleteAction{
			{
				listener: model.ListenerAttribute{
					ListenerPort:    8080,
					ListenerForward: model.OnFlag,
					ForwardPort:     80,
				},
			},
		}
		result := hasDeleteActionForwardedTo(action, actions)
		assert.True(t, result)
	})

	t.Run("no forward delete action", func(t *testing.T) {
		action := DeleteAction{
			listener: model.ListenerAttribute{ListenerPort: 80},
		}
		actions := []DeleteAction{
			{
				listener: model.ListenerAttribute{
					ListenerPort:    8080,
					ListenerForward: model.OnFlag,
					ForwardPort:     443,
				},
			},
		}
		result := hasDeleteActionForwardedTo(action, actions)
		assert.False(t, result)
	})

	t.Run("forward flag off", func(t *testing.T) {
		action := DeleteAction{
			listener: model.ListenerAttribute{ListenerPort: 80},
		}
		actions := []DeleteAction{
			{
				listener: model.ListenerAttribute{
					ListenerPort:    8080,
					ListenerForward: model.OffFlag,
					ForwardPort:     80,
				},
			},
		}
		result := hasDeleteActionForwardedTo(action, actions)
		assert.False(t, result)
	})
}

func TestBuildVGroupCreateAndUpdateActions(t *testing.T) {
	reqCtx := getReqCtx(getDefaultService())

	t.Run("create new vgroup", func(t *testing.T) {
		local := &model.LoadBalancer{
			VServerGroups: []model.VServerGroup{
				{VGroupName: "vgroup-1"},
			},
		}
		remote := &model.LoadBalancer{
			LoadBalancerAttribute: model.LoadBalancerAttribute{LoadBalancerId: "lb-1"},
			VServerGroups:         []model.VServerGroup{},
		}
		actions, err := buildVGroupCreateAndUpdateActions(reqCtx, local, remote)
		assert.NoError(t, err)
		assert.Equal(t, 1, len(actions))
		assert.Equal(t, vGroupActionCreateAndAddBackendServers, actions[0].Action)
	})

	t.Run("update existing vgroup", func(t *testing.T) {
		local := &model.LoadBalancer{
			VServerGroups: []model.VServerGroup{
				{
					VGroupId:   "vsg-1",
					VGroupName: "vgroup-1",
					Backends:   []model.BackendAttribute{{ServerId: "ecs-1", Port: 80}},
				},
			},
		}
		remote := &model.LoadBalancer{
			LoadBalancerAttribute: model.LoadBalancerAttribute{LoadBalancerId: "lb-1"},
			VServerGroups: []model.VServerGroup{
				{
					VGroupId:   "vsg-1",
					VGroupName: "vgroup-1",
					Backends:   []model.BackendAttribute{{ServerId: "ecs-2", Port: 80}},
				},
			},
		}
		actions, err := buildVGroupCreateAndUpdateActions(reqCtx, local, remote)
		assert.NoError(t, err)
		assert.Equal(t, 1, len(actions))
		assert.Equal(t, vGroupActionUpdate, actions[0].Action)
	})

	t.Run("no change", func(t *testing.T) {
		local := &model.LoadBalancer{
			VServerGroups: []model.VServerGroup{
				{
					VGroupId:   "vsg-1",
					VGroupName: "vgroup-1",
					Backends:   []model.BackendAttribute{{ServerId: "ecs-1", Port: 80}},
				},
			},
		}
		remote := &model.LoadBalancer{
			LoadBalancerAttribute: model.LoadBalancerAttribute{LoadBalancerId: "lb-1"},
			VServerGroups: []model.VServerGroup{
				{
					VGroupId:   "vsg-1",
					VGroupName: "vgroup-1",
					Backends:   []model.BackendAttribute{{ServerId: "ecs-1", Port: 80}},
				},
			},
		}
		actions, err := buildVGroupCreateAndUpdateActions(reqCtx, local, remote)
		assert.NoError(t, err)
		assert.Equal(t, 0, len(actions))
	})

	t.Run("reuse vgroup by id", func(t *testing.T) {
		local := &model.LoadBalancer{
			VServerGroups: []model.VServerGroup{
				{
					VGroupId:   "vsg-1",
					VGroupName: "vgroup-new",
					Backends:   []model.BackendAttribute{{ServerId: "ecs-1", Port: 80}},
				},
			},
		}
		remote := &model.LoadBalancer{
			LoadBalancerAttribute: model.LoadBalancerAttribute{LoadBalancerId: "lb-1"},
			VServerGroups: []model.VServerGroup{
				{
					VGroupId:   "vsg-1",
					VGroupName: "vgroup-old",
					Backends:   []model.BackendAttribute{{ServerId: "ecs-2", Port: 80}},
				},
			},
		}
		actions, err := buildVGroupCreateAndUpdateActions(reqCtx, local, remote)
		assert.NoError(t, err)
		assert.Equal(t, 1, len(actions))
		assert.Equal(t, vGroupActionUpdate, actions[0].Action)
	})
}

// TestModelApplier_Apply_ErrorCases tests error cases for Apply function
func TestModelApplier_Apply_ErrorCases(t *testing.T) {
	vgm, err := getTestVGroupManager()
	if err != nil {
		t.Error(err)
	}
	applier := NewModelApplier(NewLoadBalancerManager(getMockCloudProvider()),
		NewListenerManager(getMockCloudProvider()), vgm)

	svc := getDefaultService()
	reqCtx := getReqCtx(svc)

	t.Run("nil local model", func(t *testing.T) {
		_, err := applier.Apply(reqCtx, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "local model is nil")
	})

	t.Run("namespaced name mismatch", func(t *testing.T) {
		localModel := &model.LoadBalancer{
			NamespacedName: types.NamespacedName{
				Name:      "other-service",
				Namespace: "default",
			},
		}
		_, err := applier.Apply(reqCtx, localModel)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not match")
	})

	t.Run("preserve on delete", func(t *testing.T) {
		localModel := &model.LoadBalancer{
			NamespacedName: types.NamespacedName{
				Name:      SvcName,
				Namespace: NS,
			},
			LoadBalancerAttribute: model.LoadBalancerAttribute{
				PreserveOnDelete: true,
			},
		}
		svc.Annotations[annotation.LoadBalancerId] = vmock.ExistLBID
		reqCtx := getReqCtx(svc)
		remote, err := applier.Apply(reqCtx, localModel)
		// Should not error, but should record an event
		assert.NoError(t, err)
		assert.NotNil(t, remote)
	})
}
