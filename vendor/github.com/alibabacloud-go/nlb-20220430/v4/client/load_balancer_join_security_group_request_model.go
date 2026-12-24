// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLoadBalancerJoinSecurityGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *LoadBalancerJoinSecurityGroupRequest
	GetClientToken() *string
	SetDryRun(v bool) *LoadBalancerJoinSecurityGroupRequest
	GetDryRun() *bool
	SetLoadBalancerId(v string) *LoadBalancerJoinSecurityGroupRequest
	GetLoadBalancerId() *string
	SetRegionId(v string) *LoadBalancerJoinSecurityGroupRequest
	GetRegionId() *string
	SetSecurityGroupIds(v []*string) *LoadBalancerJoinSecurityGroupRequest
	GetSecurityGroupIds() []*string
}

type LoadBalancerJoinSecurityGroupRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can generate a parameter value from your client to ensure that the value is unique among different requests. The ClientToken parameter supports only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request is different.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426655440000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to only precheck the request. Valid values:
	//
	// - **true**: The system checks the request but does not associate the security group with the instance. The system checks items such as whether required parameters are specified, the request format, and service limits. If the request fails the check, the system returns an error. If the request passes the check, the system returns the error code DryRunOperation.
	//
	// - **false*	- (default): The system sends a normal request. If the request passes the check, the system returns an HTTP 2xx status code and performs the operation.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the Network Load Balancing (NLB) instance to which you want to attach the security group.
	//
	// This parameter is required.
	//
	// example:
	//
	// nlb-83ckzc8d4xlp8o****
	LoadBalancerId *string `json:"LoadBalancerId,omitempty" xml:"LoadBalancerId,omitempty"`
	// The region ID of the Network Load Balancing (NLB) instance.
	//
	// You can call the [DescribeRegions](https://help.aliyun.com/document_detail/443657.html) operation to query region IDs.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The IDs of the security groups.
	//
	// This parameter is required.
	SecurityGroupIds []*string `json:"SecurityGroupIds,omitempty" xml:"SecurityGroupIds,omitempty" type:"Repeated"`
}

func (s LoadBalancerJoinSecurityGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s LoadBalancerJoinSecurityGroupRequest) GoString() string {
	return s.String()
}

func (s *LoadBalancerJoinSecurityGroupRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *LoadBalancerJoinSecurityGroupRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *LoadBalancerJoinSecurityGroupRequest) GetLoadBalancerId() *string {
	return s.LoadBalancerId
}

func (s *LoadBalancerJoinSecurityGroupRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *LoadBalancerJoinSecurityGroupRequest) GetSecurityGroupIds() []*string {
	return s.SecurityGroupIds
}

func (s *LoadBalancerJoinSecurityGroupRequest) SetClientToken(v string) *LoadBalancerJoinSecurityGroupRequest {
	s.ClientToken = &v
	return s
}

func (s *LoadBalancerJoinSecurityGroupRequest) SetDryRun(v bool) *LoadBalancerJoinSecurityGroupRequest {
	s.DryRun = &v
	return s
}

func (s *LoadBalancerJoinSecurityGroupRequest) SetLoadBalancerId(v string) *LoadBalancerJoinSecurityGroupRequest {
	s.LoadBalancerId = &v
	return s
}

func (s *LoadBalancerJoinSecurityGroupRequest) SetRegionId(v string) *LoadBalancerJoinSecurityGroupRequest {
	s.RegionId = &v
	return s
}

func (s *LoadBalancerJoinSecurityGroupRequest) SetSecurityGroupIds(v []*string) *LoadBalancerJoinSecurityGroupRequest {
	s.SecurityGroupIds = v
	return s
}

func (s *LoadBalancerJoinSecurityGroupRequest) Validate() error {
	return dara.Validate(s)
}
