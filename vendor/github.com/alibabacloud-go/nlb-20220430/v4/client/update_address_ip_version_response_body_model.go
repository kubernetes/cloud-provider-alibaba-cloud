// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAddressIpVersionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *UpdateAddressIpVersionResponseBody
	GetJobId() *string
	SetRequestId(v string) *UpdateAddressIpVersionResponseBody
	GetRequestId() *string
}

type UpdateAddressIpVersionResponseBody struct {
	// example:
	//
	// 72dcd26b-f12d-4c27-b3af-18f6aed5****
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// example:
	//
	// 54B48E3D-DF70-471B-AA93-08E683A1B45
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateAddressIpVersionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateAddressIpVersionResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateAddressIpVersionResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *UpdateAddressIpVersionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateAddressIpVersionResponseBody) SetJobId(v string) *UpdateAddressIpVersionResponseBody {
	s.JobId = &v
	return s
}

func (s *UpdateAddressIpVersionResponseBody) SetRequestId(v string) *UpdateAddressIpVersionResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateAddressIpVersionResponseBody) Validate() error {
	return dara.Validate(s)
}
