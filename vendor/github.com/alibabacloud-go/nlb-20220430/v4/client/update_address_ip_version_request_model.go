// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAddressIpVersionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddressIpVersion(v string) *UpdateAddressIpVersionRequest
	GetAddressIpVersion() *string
	SetClientToken(v string) *UpdateAddressIpVersionRequest
	GetClientToken() *string
	SetDryRun(v bool) *UpdateAddressIpVersionRequest
	GetDryRun() *bool
	SetLoadBalancerId(v string) *UpdateAddressIpVersionRequest
	GetLoadBalancerId() *string
	SetRegionId(v string) *UpdateAddressIpVersionRequest
	GetRegionId() *string
}

type UpdateAddressIpVersionRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// DualStack
	AddressIpVersion *string `json:"AddressIpVersion,omitempty" xml:"AddressIpVersion,omitempty"`
	// example:
	//
	// 0b6cb4e8-4bc2-4a68-9a12-567eda92cc6b
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// nlb-83ckzc8d4xlp8o****
	LoadBalancerId *string `json:"LoadBalancerId,omitempty" xml:"LoadBalancerId,omitempty"`
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s UpdateAddressIpVersionRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAddressIpVersionRequest) GoString() string {
	return s.String()
}

func (s *UpdateAddressIpVersionRequest) GetAddressIpVersion() *string {
	return s.AddressIpVersion
}

func (s *UpdateAddressIpVersionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateAddressIpVersionRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpdateAddressIpVersionRequest) GetLoadBalancerId() *string {
	return s.LoadBalancerId
}

func (s *UpdateAddressIpVersionRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *UpdateAddressIpVersionRequest) SetAddressIpVersion(v string) *UpdateAddressIpVersionRequest {
	s.AddressIpVersion = &v
	return s
}

func (s *UpdateAddressIpVersionRequest) SetClientToken(v string) *UpdateAddressIpVersionRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateAddressIpVersionRequest) SetDryRun(v bool) *UpdateAddressIpVersionRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateAddressIpVersionRequest) SetLoadBalancerId(v string) *UpdateAddressIpVersionRequest {
	s.LoadBalancerId = &v
	return s
}

func (s *UpdateAddressIpVersionRequest) SetRegionId(v string) *UpdateAddressIpVersionRequest {
	s.RegionId = &v
	return s
}

func (s *UpdateAddressIpVersionRequest) Validate() error {
	return dara.Validate(s)
}
