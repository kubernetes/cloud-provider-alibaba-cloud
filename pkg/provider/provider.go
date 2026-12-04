package prvd

import (
	"context"
	"net"
	"time"

	"k8s.io/cloud-provider-alibaba-cloud/pkg/model/tag"

	"k8s.io/cloud-provider-alibaba-cloud/pkg/controller/ingress/reconcile/tracking"

	albmodel "k8s.io/cloud-provider-alibaba-cloud/pkg/model/alb"
	ecsmodel "k8s.io/cloud-provider-alibaba-cloud/pkg/model/ecs"
	nlbmodel "k8s.io/cloud-provider-alibaba-cloud/pkg/model/nlb"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/alb"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/sls"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/vpc"
	v1 "k8s.io/api/core/v1"
	"k8s.io/cloud-provider-alibaba-cloud/pkg/model"
)

type Provider interface {
	IMetaData
	IInstance
	IVPC
	ILoadBalancer
	IPrivateZone
	IALB
	INLB
	ISLS
	ICAS
	IEFLO
}

type RoleAuth struct {
	AccessKeyId     string
	AccessKeySecret string
	Expiration      time.Time
	SecurityToken   string
	LastUpdated     time.Time
	Code            string
}

// IMetaData metadata interface
type IMetaData interface {
	// values from metadata server
	HostName() (string, error)
	ImageID() (string, error)
	InstanceID() (string, error)
	Mac() (string, error)
	NetworkType() (string, error)
	OwnerAccountID() (string, error)
	PrivateIPv4() (string, error)
	Region() (string, error)
	SerialNumber() (string, error)
	SourceAddress() (string, error)
	VpcCIDRBlock() (string, error)
	VpcID() (string, error)
	VswitchCIDRBlock() (string, error)
	Zone() (string, error)
	NTPConfigServers() ([]string, error)
	RoleName() (string, error)
	RamRoleToken(role string) (RoleAuth, error)
	VswitchID() (string, error)
	VswitchIDs() ([]string, error)
	// values from cloud config file
	ClusterID() string
}

// NodeAttribute node attribute from cloud instance
type NodeAttribute struct {
	InstanceID                string
	Addresses                 []v1.NodeAddress
	InstanceType              string
	Zone                      string
	Region                    string
	NodePool                  string
	InstanceChargeType        string
	SpotStrategy              string
	PrimaryNetworkInterfaceID string
	Tags                      map[string]string
}

type EniAttribute struct {
	NetworkInterfaceID string
	Status             string
	PrivateIPAddress   string
	SourceDestCheck    bool
}

type IInstance interface {
	ListInstances(ctx context.Context, ids []string) (map[string]*NodeAttribute, error)
	GetInstancesByIP(ctx context.Context, ips []string) (*NodeAttribute, error)
	// DescribeNetworkInterfaces query one or more elastic network interfaces (ENIs)
	DescribeNetworkInterfaces(vpcId string, ips []string, ipVersionType model.AddressIPVersionType) (map[string]string, error)
	DescribeNetworkInterfacesByIDs(ids []string) ([]*EniAttribute, error)
	ModifyNetworkInterfaceSourceDestCheck(id string, enabled bool) error
	CreateSecurityGroup(ctx context.Context, sg ecsmodel.SecurityGroup, clientToken string) (string, error)
	DescribeSecurityGroups(ctx context.Context, tag []tag.Tag) ([]ecsmodel.SecurityGroup, error)
	DescribeSecurityGroupAttribute(ctx context.Context, sgId string) (ecsmodel.SecurityGroup, error)
	DeleteSecurityGroup(ctx context.Context, sgId string) error
	AuthorizeSecurityGroup(ctx context.Context, sgId string, permissions []ecsmodel.SecurityGroupPermission) error
	RevokeSecurityGroup(ctx context.Context, sgId string, permissions []ecsmodel.SecurityGroupPermission) error
	ModifySecurityGroupAttribute(ctx context.Context, sgId string, sg *ecsmodel.SecurityGroup) error
	ModifySecurityGroupRule(ctx context.Context, sgId string, permission ecsmodel.SecurityGroupPermission) error
}

type RouteUpdateStatus struct {
	Route         *model.Route
	Failed        bool
	FailedCode    string
	FailedMessage string
}

type IVPC interface {
	CreateRoute(ctx context.Context, table string, provideID string, destinationCIDR string) (*model.Route, error)
	CreateRoutes(ctx context.Context, table string, routes []*model.Route) ([]string, []RouteUpdateStatus, error)
	DeleteRoute(ctx context.Context, table, provideID, destinationCIDR string) error
	DeleteRoutes(ctx context.Context, table string, routes []*model.Route) ([]RouteUpdateStatus, error)
	ListRoute(ctx context.Context, table string) ([]*model.Route, error)
	FindRoute(ctx context.Context, table, pvid, cidr string) (*model.Route, error)
	ListRouteTables(ctx context.Context, vpcID string) ([]string, error)
	DescribeEipAddresses(ctx context.Context, instanceType string, instanceId string) ([]string, error)
	DescribeVSwitches(ctx context.Context, vpcID string) ([]vpc.VSwitch, error)
	DescribeVswitchByID(ctx context.Context, vswId string) (vpc.VSwitch, error)
	DescribeVpcCIDRBlock(ctx context.Context, vpcId string, ipVersion model.AddressIPVersionType) ([]*net.IPNet, error)
}

type ILoadBalancer interface {
	// LoadBalancer
	FindLoadBalancer(ctx context.Context, mdl *model.LoadBalancer) error
	CreateLoadBalancer(ctx context.Context, mdl *model.LoadBalancer, clientToken string) error
	DescribeLoadBalancer(ctx context.Context, mdl *model.LoadBalancer) error
	DeleteLoadBalancer(ctx context.Context, mdl *model.LoadBalancer) error
	ModifyLoadBalancerInstanceSpec(ctx context.Context, lbId string, spec string) error
	ModifyLoadBalancerInstanceChargeType(ctx context.Context, lbId string, instanceChargeType string, spec string) error
	SetLoadBalancerDeleteProtection(ctx context.Context, lbId string, flag string) error
	SetLoadBalancerName(ctx context.Context, lbId string, name string) error
	ModifyLoadBalancerInternetSpec(ctx context.Context, lbId string, chargeType string, bandwidth int) error
	SetLoadBalancerModificationProtection(ctx context.Context, lbId string, flag string) error

	// Listener
	DescribeLoadBalancerListeners(ctx context.Context, lbId string) ([]model.ListenerAttribute, error)
	StartLoadBalancerListener(ctx context.Context, lbId string, port int, proto string) error
	StopLoadBalancerListener(ctx context.Context, lbId string, port int, proto string) error
	DeleteLoadBalancerListener(ctx context.Context, lbId string, port int, proto string) error
	CreateLoadBalancerTCPListener(ctx context.Context, lbId string, listener model.ListenerAttribute) error
	SetLoadBalancerTCPListenerAttribute(ctx context.Context, lbId string, listener model.ListenerAttribute) error
	CreateLoadBalancerUDPListener(ctx context.Context, lbId string, listener model.ListenerAttribute) error
	SetLoadBalancerUDPListenerAttribute(ctx context.Context, lbId string, listener model.ListenerAttribute) error
	CreateLoadBalancerHTTPListener(ctx context.Context, lbId string, listener model.ListenerAttribute) error
	SetLoadBalancerHTTPListenerAttribute(ctx context.Context, lbId string, listener model.ListenerAttribute) error
	CreateLoadBalancerHTTPSListener(ctx context.Context, lbId string, listener model.ListenerAttribute) error
	SetLoadBalancerHTTPSListenerAttribute(ctx context.Context, lbId string, listener model.ListenerAttribute) error

	// VServerGroup
	DescribeVServerGroups(ctx context.Context, lbId string) ([]model.VServerGroup, error)
	CreateVServerGroup(ctx context.Context, vg *model.VServerGroup, lbId string) error
	DescribeVServerGroupAttribute(ctx context.Context, vGroupId string) (model.VServerGroup, error)
	DeleteVServerGroup(ctx context.Context, vGroupId string) error
	AddVServerGroupBackendServers(ctx context.Context, vGroupId string, backends string) error
	RemoveVServerGroupBackendServers(ctx context.Context, vGroupId string, backends string) error
	SetVServerGroupAttribute(ctx context.Context, vGroupId string, backends string) error
	ModifyVServerGroupBackendServers(ctx context.Context, vGroupId string, old string, new string) error

	// Tag
	TagCLBResource(ctx context.Context, resourceId string, tags []tag.Tag) error
	UntagResources(ctx context.Context, lbId string, tagKey *[]string) error
	ListCLBTagResources(ctx context.Context, lbId string) ([]tag.Tag, error)

	// Cert
	DescribeServerCertificateById(ctx context.Context, serverCertificateId string) (*model.CertAttribute, error)

	// Domain Extension
	DescribeDomainExtensions(ctx context.Context, lbId string, port int) ([]model.DomainExtension, error)
	CreateDomainExtension(ctx context.Context, lbId string, port int, domain string, certId string) error
	DeleteDomainExtension(ctx context.Context, id string) error
	SetDomainExtensionAttribute(ctx context.Context, id string, certId string) error
}

type IPrivateZone interface {
	ListPVTZ(ctx context.Context) ([]*model.PvtzEndpoint, error)
	SearchPVTZ(ctx context.Context, ep *model.PvtzEndpoint, exact bool) ([]*model.PvtzEndpoint, error)
	UpdatePVTZ(ctx context.Context, ep *model.PvtzEndpoint) error
	DeletePVTZ(ctx context.Context, ep *model.PvtzEndpoint) error
}

type ISLS interface {
	AnalyzeProductLog(request *sls.AnalyzeProductLogRequest) (response *sls.AnalyzeProductLogResponse, err error)
}

type ICAS interface {
	DescribeSSLCertificatePublicKeyDetail(ctx context.Context, certId string) (*model.CertificateInfo, error)
	DescribeSSLCertificateList(ctx context.Context) ([]model.CertificateInfo, error)
}

type IALB interface {
	DescribeALBZones(request *alb.DescribeZonesRequest) (response *alb.DescribeZonesResponse, err error)
	TagALBResources(request *alb.TagResourcesRequest) (response *alb.TagResourcesResponse, err error)
	// ApplicationLoadBalancer
	CreateALB(ctx context.Context, resLB *albmodel.AlbLoadBalancer, trackingProvider tracking.TrackingProvider) (albmodel.LoadBalancerStatus, error)
	ReuseALB(ctx context.Context, resLB *albmodel.AlbLoadBalancer, lbID string, trackingProvider tracking.TrackingProvider) (albmodel.LoadBalancerStatus, error)
	UpdateALB(ctx context.Context, resLB *albmodel.AlbLoadBalancer, sdkLB alb.LoadBalancer) (albmodel.LoadBalancerStatus, error)
	DeleteALB(ctx context.Context, lbID string) error
	// ALB Listener
	CreateALBListener(ctx context.Context, resLS *albmodel.Listener) (albmodel.ListenerStatus, error)
	UpdateALBListener(ctx context.Context, resLS *albmodel.Listener, sdkLB *alb.Listener) (albmodel.ListenerStatus, error)
	DeleteALBListener(ctx context.Context, lsID string) error
	ListALBListeners(ctx context.Context, lbID string) ([]alb.Listener, error)

	// ALB Listener Rule
	CreateALBListenerRule(ctx context.Context, resLR *albmodel.ListenerRule) (albmodel.ListenerRuleStatus, error)
	CreateALBListenerRules(ctx context.Context, resLR []*albmodel.ListenerRule) (map[int]albmodel.ListenerRuleStatus, error)
	UpdateALBListenerRule(ctx context.Context, resLR *albmodel.ListenerRule, sdkLR *alb.Rule) (albmodel.ListenerRuleStatus, error)
	UpdateALBListenerRules(ctx context.Context, matches []albmodel.ResAndSDKListenerRulePair) error
	DeleteALBListenerRule(ctx context.Context, sdkLRId string) error
	DeleteALBListenerRules(ctx context.Context, sdkLRIds []string) error
	ListALBListenerRules(ctx context.Context, lsID string) ([]alb.Rule, error)

	// ALB Server
	RegisterALBServers(ctx context.Context, serverGroupID string, resServers []albmodel.BackendItem) error
	DeregisterALBServers(ctx context.Context, serverGroupID string, sdkServers []alb.BackendServer) error
	ReplaceALBServers(ctx context.Context, serverGroupID string, resServers []albmodel.BackendItem, sdkServers []alb.BackendServer) error
	ListALBServers(ctx context.Context, serverGroupID string) ([]alb.BackendServer, error)

	// ALB ServerGroup
	CreateALBServerGroup(ctx context.Context, resSGP *albmodel.ServerGroup, trackingProvider tracking.TrackingProvider) (albmodel.ServerGroupStatus, error)
	UpdateALBServerGroup(ctx context.Context, resSGP *albmodel.ServerGroup, sdkSGP albmodel.ServerGroupWithTags) (albmodel.ServerGroupStatus, error)
	DeleteALBServerGroup(ctx context.Context, serverGroupID string) error

	// ALB Tags
	ListALBServerGroupsWithTags(ctx context.Context, tagFilters map[string]string) ([]albmodel.ServerGroupWithTags, error)
	ListALBsWithTags(ctx context.Context, tagFilters map[string]string) ([]albmodel.AlbLoadBalancerWithTags, error)
}

type INLB interface {
	//Tag
	TagNLBResource(ctx context.Context, resourceId string, resourceType nlbmodel.TagResourceType, tags []tag.Tag) error
	UntagNLBResources(ctx context.Context, resourceId string, resourceType nlbmodel.TagResourceType, tagKey []*string) error
	ListNLBTagResources(ctx context.Context, lbId string) ([]tag.Tag, error)
	// NetworkLoadBalancer
	FindNLB(ctx context.Context, mdl *nlbmodel.NetworkLoadBalancer) error
	DescribeNLB(ctx context.Context, mdl *nlbmodel.NetworkLoadBalancer) error
	CreateNLB(ctx context.Context, mdl *nlbmodel.NetworkLoadBalancer, clientToken string) error
	DeleteNLB(ctx context.Context, mdl *nlbmodel.NetworkLoadBalancer) error
	UpdateNLB(ctx context.Context, mdl *nlbmodel.NetworkLoadBalancer) error
	UpdateNLBAddressType(ctx context.Context, mdl *nlbmodel.NetworkLoadBalancer) error
	UpdateNLBZones(ctx context.Context, mdl *nlbmodel.NetworkLoadBalancer) error
	NLBJoinSecurityGroup(ctx context.Context, lbId string, sgIds []string) error
	NLBLeaveSecurityGroup(ctx context.Context, lbId string, sgIds []string) error
	UpdateLoadBalancerProtection(ctx context.Context, lbId string, delCfg *nlbmodel.DeletionProtectionConfig, modCfg *nlbmodel.ModificationProtectionConfig) error
	AttachCommonBandwidthPackageToLoadBalancer(ctx context.Context, lbId string, bandwidthPackageId string) error
	DetachCommonBandwidthPackageFromLoadBalancer(ctx context.Context, lbId string, bandwidthPackageId string) error
	UpdateNLBIPv6AddressType(ctx context.Context, mdl *nlbmodel.NetworkLoadBalancer) error

	// ServerGroup
	ListNLBServerGroups(ctx context.Context, tags []tag.Tag) ([]*nlbmodel.ServerGroup, error)
	GetNLBServerGroup(ctx context.Context, sgId string) (*nlbmodel.ServerGroup, error)
	CreateNLBServerGroup(ctx context.Context, sg *nlbmodel.ServerGroup) error
	DeleteNLBServerGroup(ctx context.Context, sgId string) error
	UpdateNLBServerGroup(ctx context.Context, sg *nlbmodel.ServerGroup) error
	CreateNLBServerGroupAsync(ctx context.Context, sg *nlbmodel.ServerGroup) (string, error)
	DeleteNLBServerGroupAsync(ctx context.Context, sgId string) (string, error)
	UpdateNLBServerGroupAsync(ctx context.Context, sg *nlbmodel.ServerGroup) (string, error)
	AddNLBServers(ctx context.Context, sgId string, backends []nlbmodel.ServerGroupServer) error
	RemoveNLBServers(ctx context.Context, sgId string, backends []nlbmodel.ServerGroupServer) error
	UpdateNLBServers(ctx context.Context, sgId string, backends []nlbmodel.ServerGroupServer) error
	AddNLBServersAsync(ctx context.Context, sgId string, backends []nlbmodel.ServerGroupServer) (string, error)
	RemoveNLBServersAsync(ctx context.Context, sgId string, backends []nlbmodel.ServerGroupServer) (string, error)
	UpdateNLBServersAsync(ctx context.Context, sgId string, backends []nlbmodel.ServerGroupServer) (string, error)

	// Listener
	ListNLBListeners(ctx context.Context, lbId string) ([]*nlbmodel.ListenerAttribute, error)
	CreateNLBListener(ctx context.Context, lbId string, lis *nlbmodel.ListenerAttribute) error
	UpdateNLBListener(ctx context.Context, lis *nlbmodel.ListenerAttribute) error
	DeleteNLBListener(ctx context.Context, listenerId string) error
	StartNLBListener(ctx context.Context, listenerId string) error
	CreateNLBListenerAsync(ctx context.Context, lbId string, lis *nlbmodel.ListenerAttribute) (string, error)
	UpdateNLBListenerAsync(ctx context.Context, lis *nlbmodel.ListenerAttribute) (string, error)
	DeleteNLBListenerAsync(ctx context.Context, listenerId string) (string, error)

	// Certificates
	ListNLBListenerCertificates(ctx context.Context, listenerId string) ([]nlbmodel.ListenerCertificate, error)
	AssociateAdditionalCertificatesWithNLBListener(ctx context.Context, listenerId string, certIds []string) error
	DisassociateAdditionalCertificatesWithNLBListener(ctx context.Context, listenerId string, certIds []string) error

	// Jobs
	BatchWaitJobsFinish(ctx context.Context, api string, jobIds []string, args ...time.Duration) error
	WaitJobFinish(ctx context.Context, api, jobId string, args ...time.Duration) error
}

// EFLONodeAttribute EFLO node attribute from cloud LingJun instance
type EFLONodeAttribute struct {
	NodeID          string
	NodeGroupName   string
	ClusterID       string
	ClusterName     string
	ZoneID          string
	CreateTime      string
	NodeGroupID     string
	Hostname        string
	ImageID         string
	MachineType     string
	SN              string
	OperatingState  string
	ExpiredTime     string
	ImageName       string
	ResourceGroupID string
	NodeType        string
	HyperNodeID     string
}

type IEFLO interface {
	// DescribeLingJunNode will query LingJun node info from API. If node not exist, return nil.
	DescribeLingJunNode(ctx context.Context, id string) (*EFLONodeAttribute, error)
}
