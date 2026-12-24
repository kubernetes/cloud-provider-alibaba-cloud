// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAddressIpVersionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateAddressIpVersionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateAddressIpVersionResponse
	GetStatusCode() *int32
	SetBody(v *UpdateAddressIpVersionResponseBody) *UpdateAddressIpVersionResponse
	GetBody() *UpdateAddressIpVersionResponseBody
}

type UpdateAddressIpVersionResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateAddressIpVersionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateAddressIpVersionResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateAddressIpVersionResponse) GoString() string {
	return s.String()
}

func (s *UpdateAddressIpVersionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateAddressIpVersionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateAddressIpVersionResponse) GetBody() *UpdateAddressIpVersionResponseBody {
	return s.Body
}

func (s *UpdateAddressIpVersionResponse) SetHeaders(v map[string]*string) *UpdateAddressIpVersionResponse {
	s.Headers = v
	return s
}

func (s *UpdateAddressIpVersionResponse) SetStatusCode(v int32) *UpdateAddressIpVersionResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateAddressIpVersionResponse) SetBody(v *UpdateAddressIpVersionResponseBody) *UpdateAddressIpVersionResponse {
	s.Body = v
	return s
}

func (s *UpdateAddressIpVersionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
