// Copyright (c) 2017-2025 Tencent. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package v20230321

import (
    "context"
    "errors"
    "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/profile"
)

const APIVersion = "2023-03-21"

type Client struct {
    common.Client
}

// Deprecated
func NewClientWithSecretId(secretId, secretKey, region string) (client *Client, err error) {
    cpf := profile.NewClientProfile()
    client = &Client{}
    client.Init(region).WithSecretId(secretId, secretKey).WithProfile(cpf)
    return
}

func NewClient(credential common.CredentialIface, region string, clientProfile *profile.ClientProfile) (client *Client, err error) {
    client = &Client{}
    client.Init(region).
        WithCredential(credential).
        WithProfile(clientProfile)
    return
}


func NewCreateWorkspacesRequest() (request *CreateWorkspacesRequest) {
    request = &CreateWorkspacesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("thpc", APIVersion, "CreateWorkspaces")
    
    
    return
}

func NewCreateWorkspacesResponse() (response *CreateWorkspacesResponse) {
    response = &CreateWorkspacesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateWorkspaces
// This API is used to create workspaces.
//
// error code that may be returned:
//  INVALIDPARAMETERVALUE_INVALIDUNDERWRITEPERIOD = "InvalidParameterValue.InvalidUnderwritePeriod"
//  INVALIDPARAMETERVALUE_SPACETYPENOTAVAILABLE = "InvalidParameterValue.SpaceTypeNotAvailable"
func (c *Client) CreateWorkspaces(request *CreateWorkspacesRequest) (response *CreateWorkspacesResponse, err error) {
    return c.CreateWorkspacesWithContext(context.Background(), request)
}

// CreateWorkspaces
// This API is used to create workspaces.
//
// error code that may be returned:
//  INVALIDPARAMETERVALUE_INVALIDUNDERWRITEPERIOD = "InvalidParameterValue.InvalidUnderwritePeriod"
//  INVALIDPARAMETERVALUE_SPACETYPENOTAVAILABLE = "InvalidParameterValue.SpaceTypeNotAvailable"
func (c *Client) CreateWorkspacesWithContext(ctx context.Context, request *CreateWorkspacesRequest) (response *CreateWorkspacesResponse, err error) {
    if request == nil {
        request = NewCreateWorkspacesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "thpc", APIVersion, "CreateWorkspaces")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateWorkspaces require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateWorkspacesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeWorkspacesRequest() (request *DescribeWorkspacesRequest) {
    request = &DescribeWorkspacesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("thpc", APIVersion, "DescribeWorkspaces")
    
    
    return
}

func NewDescribeWorkspacesResponse() (response *DescribeWorkspacesResponse) {
    response = &DescribeWorkspacesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeWorkspaces
// This API is used to query the workspace list.
//
// error code that may be returned:
//  INVALIDPARAMETER_ATMOSTONE = "InvalidParameter.AtMostOne"
//  INVALIDPARAMETER_MALFORMED = "InvalidParameter.Malformed"
//  INVALIDPARAMETERVALUE_INVALIDCVMINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidCvmInstanceIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDSPACEIDMALFORMED = "InvalidParameterValue.InvalidSpaceIdMalformed"
func (c *Client) DescribeWorkspaces(request *DescribeWorkspacesRequest) (response *DescribeWorkspacesResponse, err error) {
    return c.DescribeWorkspacesWithContext(context.Background(), request)
}

// DescribeWorkspaces
// This API is used to query the workspace list.
//
// error code that may be returned:
//  INVALIDPARAMETER_ATMOSTONE = "InvalidParameter.AtMostOne"
//  INVALIDPARAMETER_MALFORMED = "InvalidParameter.Malformed"
//  INVALIDPARAMETERVALUE_INVALIDCVMINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidCvmInstanceIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDSPACEIDMALFORMED = "InvalidParameterValue.InvalidSpaceIdMalformed"
func (c *Client) DescribeWorkspacesWithContext(ctx context.Context, request *DescribeWorkspacesRequest) (response *DescribeWorkspacesResponse, err error) {
    if request == nil {
        request = NewDescribeWorkspacesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "thpc", APIVersion, "DescribeWorkspaces")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeWorkspaces require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeWorkspacesResponse()
    err = c.Send(request, response)
    return
}

func NewInquirePriceModifyWorkspacesChargeTypeRequest() (request *InquirePriceModifyWorkspacesChargeTypeRequest) {
    request = &InquirePriceModifyWorkspacesChargeTypeRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("thpc", APIVersion, "InquirePriceModifyWorkspacesChargeType")
    
    
    return
}

func NewInquirePriceModifyWorkspacesChargeTypeResponse() (response *InquirePriceModifyWorkspacesChargeTypeResponse) {
    response = &InquirePriceModifyWorkspacesChargeTypeResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// InquirePriceModifyWorkspacesChargeType
// This API is used to query the price of converting pay-as-you-go workspaces to monthly subscription. It does not create orders or change resources.
//
// error code that may be returned:
//  INVALIDPARAMETER_ATMOSTONE = "InvalidParameter.AtMostOne"
//  INVALIDPARAMETER_MALFORMED = "InvalidParameter.Malformed"
//  INVALIDPARAMETERVALUE_INVALIDCVMINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidCvmInstanceIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDSPACEIDMALFORMED = "InvalidParameterValue.InvalidSpaceIdMalformed"
func (c *Client) InquirePriceModifyWorkspacesChargeType(request *InquirePriceModifyWorkspacesChargeTypeRequest) (response *InquirePriceModifyWorkspacesChargeTypeResponse, err error) {
    return c.InquirePriceModifyWorkspacesChargeTypeWithContext(context.Background(), request)
}

// InquirePriceModifyWorkspacesChargeType
// This API is used to query the price of converting pay-as-you-go workspaces to monthly subscription. It does not create orders or change resources.
//
// error code that may be returned:
//  INVALIDPARAMETER_ATMOSTONE = "InvalidParameter.AtMostOne"
//  INVALIDPARAMETER_MALFORMED = "InvalidParameter.Malformed"
//  INVALIDPARAMETERVALUE_INVALIDCVMINSTANCEIDMALFORMED = "InvalidParameterValue.InvalidCvmInstanceIdMalformed"
//  INVALIDPARAMETERVALUE_INVALIDSPACEIDMALFORMED = "InvalidParameterValue.InvalidSpaceIdMalformed"
func (c *Client) InquirePriceModifyWorkspacesChargeTypeWithContext(ctx context.Context, request *InquirePriceModifyWorkspacesChargeTypeRequest) (response *InquirePriceModifyWorkspacesChargeTypeResponse, err error) {
    if request == nil {
        request = NewInquirePriceModifyWorkspacesChargeTypeRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "thpc", APIVersion, "InquirePriceModifyWorkspacesChargeType")
    
    if c.GetCredential() == nil {
        return nil, errors.New("InquirePriceModifyWorkspacesChargeType require credential")
    }

    request.SetContext(ctx)
    
    response = NewInquirePriceModifyWorkspacesChargeTypeResponse()
    err = c.Send(request, response)
    return
}

func NewModifyWorkspacesAttributeRequest() (request *ModifyWorkspacesAttributeRequest) {
    request = &ModifyWorkspacesAttributeRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("thpc", APIVersion, "ModifyWorkspacesAttribute")
    
    
    return
}

func NewModifyWorkspacesAttributeResponse() (response *ModifyWorkspacesAttributeResponse) {
    response = &ModifyWorkspacesAttributeResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyWorkspacesAttribute
// This API is used to modify workspace attributes. Currently, only the workspace name can be modified.
//
// error code that may be returned:
//  INVALIDPARAMETER_MALFORMED = "InvalidParameter.Malformed"
func (c *Client) ModifyWorkspacesAttribute(request *ModifyWorkspacesAttributeRequest) (response *ModifyWorkspacesAttributeResponse, err error) {
    return c.ModifyWorkspacesAttributeWithContext(context.Background(), request)
}

// ModifyWorkspacesAttribute
// This API is used to modify workspace attributes. Currently, only the workspace name can be modified.
//
// error code that may be returned:
//  INVALIDPARAMETER_MALFORMED = "InvalidParameter.Malformed"
func (c *Client) ModifyWorkspacesAttributeWithContext(ctx context.Context, request *ModifyWorkspacesAttributeRequest) (response *ModifyWorkspacesAttributeResponse, err error) {
    if request == nil {
        request = NewModifyWorkspacesAttributeRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "thpc", APIVersion, "ModifyWorkspacesAttribute")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyWorkspacesAttribute require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyWorkspacesAttributeResponse()
    err = c.Send(request, response)
    return
}

func NewModifyWorkspacesChargeTypeRequest() (request *ModifyWorkspacesChargeTypeRequest) {
    request = &ModifyWorkspacesChargeTypeRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("thpc", APIVersion, "ModifyWorkspacesChargeType")
    
    
    return
}

func NewModifyWorkspacesChargeTypeResponse() (response *ModifyWorkspacesChargeTypeResponse) {
    response = &ModifyWorkspacesChargeTypeResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyWorkspacesChargeType
// This API is used to submit an order for converting a pay-as-you-go workspace to monthly subscription. Only workspaces in the ONLINE state with the POSTPAID_BY_HOUR billing mode are supported.
//
// error code that may be returned:
//  INVALIDPARAMETER_MALFORMED = "InvalidParameter.Malformed"
func (c *Client) ModifyWorkspacesChargeType(request *ModifyWorkspacesChargeTypeRequest) (response *ModifyWorkspacesChargeTypeResponse, err error) {
    return c.ModifyWorkspacesChargeTypeWithContext(context.Background(), request)
}

// ModifyWorkspacesChargeType
// This API is used to submit an order for converting a pay-as-you-go workspace to monthly subscription. Only workspaces in the ONLINE state with the POSTPAID_BY_HOUR billing mode are supported.
//
// error code that may be returned:
//  INVALIDPARAMETER_MALFORMED = "InvalidParameter.Malformed"
func (c *Client) ModifyWorkspacesChargeTypeWithContext(ctx context.Context, request *ModifyWorkspacesChargeTypeRequest) (response *ModifyWorkspacesChargeTypeResponse, err error) {
    if request == nil {
        request = NewModifyWorkspacesChargeTypeRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "thpc", APIVersion, "ModifyWorkspacesChargeType")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyWorkspacesChargeType require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyWorkspacesChargeTypeResponse()
    err = c.Send(request, response)
    return
}

func NewModifyWorkspacesRenewFlagRequest() (request *ModifyWorkspacesRenewFlagRequest) {
    request = &ModifyWorkspacesRenewFlagRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("thpc", APIVersion, "ModifyWorkspacesRenewFlag")
    
    
    return
}

func NewModifyWorkspacesRenewFlagResponse() (response *ModifyWorkspacesRenewFlagResponse) {
    response = &ModifyWorkspacesRenewFlagResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyWorkspacesRenewFlag
// This API is used to modify the attributes of a workspace. Currently, only the name of a workspace can be modified.
//
// error code that may be returned:
//  INVALIDPARAMETER_MALFORMED = "InvalidParameter.Malformed"
//  INVALIDPARAMETERVALUE_INVALIDSPACEIDMALFORMED = "InvalidParameterValue.InvalidSpaceIdMalformed"
//  INVALIDPARAMETERVALUE_SPACEIDNOTFOUND = "InvalidParameterValue.SpaceIdNotFound"
//  INVALIDPARAMETERVALUE_VALUEDUPLICATED = "InvalidParameterValue.ValueDuplicated"
//  UNSUPPORTEDOPERATION_SPACECHARGETYPE = "UnsupportedOperation.SpaceChargeType"
//  UNSUPPORTEDOPERATION_WORKSPACESTATEARREARS = "UnsupportedOperation.WorkspaceStateArrears"
func (c *Client) ModifyWorkspacesRenewFlag(request *ModifyWorkspacesRenewFlagRequest) (response *ModifyWorkspacesRenewFlagResponse, err error) {
    return c.ModifyWorkspacesRenewFlagWithContext(context.Background(), request)
}

// ModifyWorkspacesRenewFlag
// This API is used to modify the attributes of a workspace. Currently, only the name of a workspace can be modified.
//
// error code that may be returned:
//  INVALIDPARAMETER_MALFORMED = "InvalidParameter.Malformed"
//  INVALIDPARAMETERVALUE_INVALIDSPACEIDMALFORMED = "InvalidParameterValue.InvalidSpaceIdMalformed"
//  INVALIDPARAMETERVALUE_SPACEIDNOTFOUND = "InvalidParameterValue.SpaceIdNotFound"
//  INVALIDPARAMETERVALUE_VALUEDUPLICATED = "InvalidParameterValue.ValueDuplicated"
//  UNSUPPORTEDOPERATION_SPACECHARGETYPE = "UnsupportedOperation.SpaceChargeType"
//  UNSUPPORTEDOPERATION_WORKSPACESTATEARREARS = "UnsupportedOperation.WorkspaceStateArrears"
func (c *Client) ModifyWorkspacesRenewFlagWithContext(ctx context.Context, request *ModifyWorkspacesRenewFlagRequest) (response *ModifyWorkspacesRenewFlagResponse, err error) {
    if request == nil {
        request = NewModifyWorkspacesRenewFlagRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "thpc", APIVersion, "ModifyWorkspacesRenewFlag")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyWorkspacesRenewFlag require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyWorkspacesRenewFlagResponse()
    err = c.Send(request, response)
    return
}

func NewTerminateWorkspacesRequest() (request *TerminateWorkspacesRequest) {
    request = &TerminateWorkspacesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("thpc", APIVersion, "TerminateWorkspaces")
    
    
    return
}

func NewTerminateWorkspacesResponse() (response *TerminateWorkspacesResponse) {
    response = &TerminateWorkspacesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// TerminateWorkspaces
// This API is used to actively return workspaces.
//
// error code that may be returned:
//  UNSUPPORTEDOPERATION_INTERNATIONALPREPAIDWORKSPACENOTRETURNABLE = "UnsupportedOperation.InternationalPrepaidWorkspaceNotReturnable"
func (c *Client) TerminateWorkspaces(request *TerminateWorkspacesRequest) (response *TerminateWorkspacesResponse, err error) {
    return c.TerminateWorkspacesWithContext(context.Background(), request)
}

// TerminateWorkspaces
// This API is used to actively return workspaces.
//
// error code that may be returned:
//  UNSUPPORTEDOPERATION_INTERNATIONALPREPAIDWORKSPACENOTRETURNABLE = "UnsupportedOperation.InternationalPrepaidWorkspaceNotReturnable"
func (c *Client) TerminateWorkspacesWithContext(ctx context.Context, request *TerminateWorkspacesRequest) (response *TerminateWorkspacesResponse, err error) {
    if request == nil {
        request = NewTerminateWorkspacesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "thpc", APIVersion, "TerminateWorkspaces")
    
    if c.GetCredential() == nil {
        return nil, errors.New("TerminateWorkspaces require credential")
    }

    request.SetContext(ctx)
    
    response = NewTerminateWorkspacesResponse()
    err = c.Send(request, response)
    return
}
