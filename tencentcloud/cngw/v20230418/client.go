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

package v20230418

import (
    "context"
    "errors"
    "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/profile"
)

const APIVersion = "2023-04-18"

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


func NewAddCloudNativeAPIGatewayConsumerGroupAuthRequest() (request *AddCloudNativeAPIGatewayConsumerGroupAuthRequest) {
    request = &AddCloudNativeAPIGatewayConsumerGroupAuthRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "AddCloudNativeAPIGatewayConsumerGroupAuth")
    
    
    return
}

func NewAddCloudNativeAPIGatewayConsumerGroupAuthResponse() (response *AddCloudNativeAPIGatewayConsumerGroupAuthResponse) {
    response = &AddCloudNativeAPIGatewayConsumerGroupAuthResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// AddCloudNativeAPIGatewayConsumerGroupAuth
// This API is used to add a consumer group authorization to a resource (model API / MCP Server).
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) AddCloudNativeAPIGatewayConsumerGroupAuth(request *AddCloudNativeAPIGatewayConsumerGroupAuthRequest) (response *AddCloudNativeAPIGatewayConsumerGroupAuthResponse, err error) {
    return c.AddCloudNativeAPIGatewayConsumerGroupAuthWithContext(context.Background(), request)
}

// AddCloudNativeAPIGatewayConsumerGroupAuth
// This API is used to add a consumer group authorization to a resource (model API / MCP Server).
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) AddCloudNativeAPIGatewayConsumerGroupAuthWithContext(ctx context.Context, request *AddCloudNativeAPIGatewayConsumerGroupAuthRequest) (response *AddCloudNativeAPIGatewayConsumerGroupAuthResponse, err error) {
    if request == nil {
        request = NewAddCloudNativeAPIGatewayConsumerGroupAuthRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "AddCloudNativeAPIGatewayConsumerGroupAuth")
    
    if c.GetCredential() == nil {
        return nil, errors.New("AddCloudNativeAPIGatewayConsumerGroupAuth require credential")
    }

    request.SetContext(ctx)
    
    response = NewAddCloudNativeAPIGatewayConsumerGroupAuthResponse()
    err = c.Send(request, response)
    return
}

func NewAddCloudNativeAPIGatewayConsumerInGroupRequest() (request *AddCloudNativeAPIGatewayConsumerInGroupRequest) {
    request = &AddCloudNativeAPIGatewayConsumerInGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "AddCloudNativeAPIGatewayConsumerInGroup")
    
    
    return
}

func NewAddCloudNativeAPIGatewayConsumerInGroupResponse() (response *AddCloudNativeAPIGatewayConsumerInGroupResponse) {
    response = &AddCloudNativeAPIGatewayConsumerInGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// AddCloudNativeAPIGatewayConsumerInGroup
// This API is used to add a consumer to a consumer group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) AddCloudNativeAPIGatewayConsumerInGroup(request *AddCloudNativeAPIGatewayConsumerInGroupRequest) (response *AddCloudNativeAPIGatewayConsumerInGroupResponse, err error) {
    return c.AddCloudNativeAPIGatewayConsumerInGroupWithContext(context.Background(), request)
}

// AddCloudNativeAPIGatewayConsumerInGroup
// This API is used to add a consumer to a consumer group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) AddCloudNativeAPIGatewayConsumerInGroupWithContext(ctx context.Context, request *AddCloudNativeAPIGatewayConsumerInGroupRequest) (response *AddCloudNativeAPIGatewayConsumerInGroupResponse, err error) {
    if request == nil {
        request = NewAddCloudNativeAPIGatewayConsumerInGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "AddCloudNativeAPIGatewayConsumerInGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("AddCloudNativeAPIGatewayConsumerInGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewAddCloudNativeAPIGatewayConsumerInGroupResponse()
    err = c.Send(request, response)
    return
}

func NewApplyCloudNativeAPIGatewayLLMCacheRequest() (request *ApplyCloudNativeAPIGatewayLLMCacheRequest) {
    request = &ApplyCloudNativeAPIGatewayLLMCacheRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ApplyCloudNativeAPIGatewayLLMCache")
    
    
    return
}

func NewApplyCloudNativeAPIGatewayLLMCacheResponse() (response *ApplyCloudNativeAPIGatewayLLMCacheResponse) {
    response = &ApplyCloudNativeAPIGatewayLLMCacheResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ApplyCloudNativeAPIGatewayLLMCache
// This API is used to create a cache policy for a model API.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ApplyCloudNativeAPIGatewayLLMCache(request *ApplyCloudNativeAPIGatewayLLMCacheRequest) (response *ApplyCloudNativeAPIGatewayLLMCacheResponse, err error) {
    return c.ApplyCloudNativeAPIGatewayLLMCacheWithContext(context.Background(), request)
}

// ApplyCloudNativeAPIGatewayLLMCache
// This API is used to create a cache policy for a model API.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ApplyCloudNativeAPIGatewayLLMCacheWithContext(ctx context.Context, request *ApplyCloudNativeAPIGatewayLLMCacheRequest) (response *ApplyCloudNativeAPIGatewayLLMCacheResponse, err error) {
    if request == nil {
        request = NewApplyCloudNativeAPIGatewayLLMCacheRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ApplyCloudNativeAPIGatewayLLMCache")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ApplyCloudNativeAPIGatewayLLMCache require credential")
    }

    request.SetContext(ctx)
    
    response = NewApplyCloudNativeAPIGatewayLLMCacheResponse()
    err = c.Send(request, response)
    return
}

func NewBindCloudNativeAPIGatewaySecretKeyRequest() (request *BindCloudNativeAPIGatewaySecretKeyRequest) {
    request = &BindCloudNativeAPIGatewaySecretKeyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "BindCloudNativeAPIGatewaySecretKey")
    
    
    return
}

func NewBindCloudNativeAPIGatewaySecretKeyResponse() (response *BindCloudNativeAPIGatewaySecretKeyResponse) {
    response = &BindCloudNativeAPIGatewaySecretKeyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// BindCloudNativeAPIGatewaySecretKey
// This API is used to add reference relationships between keys and resources.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) BindCloudNativeAPIGatewaySecretKey(request *BindCloudNativeAPIGatewaySecretKeyRequest) (response *BindCloudNativeAPIGatewaySecretKeyResponse, err error) {
    return c.BindCloudNativeAPIGatewaySecretKeyWithContext(context.Background(), request)
}

// BindCloudNativeAPIGatewaySecretKey
// This API is used to add reference relationships between keys and resources.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) BindCloudNativeAPIGatewaySecretKeyWithContext(ctx context.Context, request *BindCloudNativeAPIGatewaySecretKeyRequest) (response *BindCloudNativeAPIGatewaySecretKeyResponse, err error) {
    if request == nil {
        request = NewBindCloudNativeAPIGatewaySecretKeyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "BindCloudNativeAPIGatewaySecretKey")
    
    if c.GetCredential() == nil {
        return nil, errors.New("BindCloudNativeAPIGatewaySecretKey require credential")
    }

    request.SetContext(ctx)
    
    response = NewBindCloudNativeAPIGatewaySecretKeyResponse()
    err = c.Send(request, response)
    return
}

func NewCheckCloudNativeAPIGatewayAIQuotaConflictRequest() (request *CheckCloudNativeAPIGatewayAIQuotaConflictRequest) {
    request = &CheckCloudNativeAPIGatewayAIQuotaConflictRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CheckCloudNativeAPIGatewayAIQuotaConflict")
    
    
    return
}

func NewCheckCloudNativeAPIGatewayAIQuotaConflictResponse() (response *CheckCloudNativeAPIGatewayAIQuotaConflictResponse) {
    response = &CheckCloudNativeAPIGatewayAIQuotaConflictResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CheckCloudNativeAPIGatewayAIQuotaConflict
// This API is used to check whether AI gateway quotas conflict.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CheckCloudNativeAPIGatewayAIQuotaConflict(request *CheckCloudNativeAPIGatewayAIQuotaConflictRequest) (response *CheckCloudNativeAPIGatewayAIQuotaConflictResponse, err error) {
    return c.CheckCloudNativeAPIGatewayAIQuotaConflictWithContext(context.Background(), request)
}

// CheckCloudNativeAPIGatewayAIQuotaConflict
// This API is used to check whether AI gateway quotas conflict.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CheckCloudNativeAPIGatewayAIQuotaConflictWithContext(ctx context.Context, request *CheckCloudNativeAPIGatewayAIQuotaConflictRequest) (response *CheckCloudNativeAPIGatewayAIQuotaConflictResponse, err error) {
    if request == nil {
        request = NewCheckCloudNativeAPIGatewayAIQuotaConflictRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CheckCloudNativeAPIGatewayAIQuotaConflict")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CheckCloudNativeAPIGatewayAIQuotaConflict require credential")
    }

    request.SetContext(ctx)
    
    response = NewCheckCloudNativeAPIGatewayAIQuotaConflictResponse()
    err = c.Send(request, response)
    return
}

func NewCheckCloudNativeAPIGatewayMCPRouteMatchRequest() (request *CheckCloudNativeAPIGatewayMCPRouteMatchRequest) {
    request = &CheckCloudNativeAPIGatewayMCPRouteMatchRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CheckCloudNativeAPIGatewayMCPRouteMatch")
    
    
    return
}

func NewCheckCloudNativeAPIGatewayMCPRouteMatchResponse() (response *CheckCloudNativeAPIGatewayMCPRouteMatchResponse) {
    response = &CheckCloudNativeAPIGatewayMCPRouteMatchResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CheckCloudNativeAPIGatewayMCPRouteMatch
// This API is used to obtain COS-related information before uploading a plugin.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
func (c *Client) CheckCloudNativeAPIGatewayMCPRouteMatch(request *CheckCloudNativeAPIGatewayMCPRouteMatchRequest) (response *CheckCloudNativeAPIGatewayMCPRouteMatchResponse, err error) {
    return c.CheckCloudNativeAPIGatewayMCPRouteMatchWithContext(context.Background(), request)
}

// CheckCloudNativeAPIGatewayMCPRouteMatch
// This API is used to obtain COS-related information before uploading a plugin.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
func (c *Client) CheckCloudNativeAPIGatewayMCPRouteMatchWithContext(ctx context.Context, request *CheckCloudNativeAPIGatewayMCPRouteMatchRequest) (response *CheckCloudNativeAPIGatewayMCPRouteMatchResponse, err error) {
    if request == nil {
        request = NewCheckCloudNativeAPIGatewayMCPRouteMatchRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CheckCloudNativeAPIGatewayMCPRouteMatch")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CheckCloudNativeAPIGatewayMCPRouteMatch require credential")
    }

    request.SetContext(ctx)
    
    response = NewCheckCloudNativeAPIGatewayMCPRouteMatchResponse()
    err = c.Send(request, response)
    return
}

func NewCheckCloudNativeAPIGatewayMCPToolVersionExistRequest() (request *CheckCloudNativeAPIGatewayMCPToolVersionExistRequest) {
    request = &CheckCloudNativeAPIGatewayMCPToolVersionExistRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CheckCloudNativeAPIGatewayMCPToolVersionExist")
    
    
    return
}

func NewCheckCloudNativeAPIGatewayMCPToolVersionExistResponse() (response *CheckCloudNativeAPIGatewayMCPToolVersionExistResponse) {
    response = &CheckCloudNativeAPIGatewayMCPToolVersionExistResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CheckCloudNativeAPIGatewayMCPToolVersionExist
// This API is used to modify a cloud-native intelligent gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CheckCloudNativeAPIGatewayMCPToolVersionExist(request *CheckCloudNativeAPIGatewayMCPToolVersionExistRequest) (response *CheckCloudNativeAPIGatewayMCPToolVersionExistResponse, err error) {
    return c.CheckCloudNativeAPIGatewayMCPToolVersionExistWithContext(context.Background(), request)
}

// CheckCloudNativeAPIGatewayMCPToolVersionExist
// This API is used to modify a cloud-native intelligent gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CheckCloudNativeAPIGatewayMCPToolVersionExistWithContext(ctx context.Context, request *CheckCloudNativeAPIGatewayMCPToolVersionExistRequest) (response *CheckCloudNativeAPIGatewayMCPToolVersionExistResponse, err error) {
    if request == nil {
        request = NewCheckCloudNativeAPIGatewayMCPToolVersionExistRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CheckCloudNativeAPIGatewayMCPToolVersionExist")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CheckCloudNativeAPIGatewayMCPToolVersionExist require credential")
    }

    request.SetContext(ctx)
    
    response = NewCheckCloudNativeAPIGatewayMCPToolVersionExistResponse()
    err = c.Send(request, response)
    return
}

func NewCompareCloudNativeAPIGatewayMCPToolVersionRequest() (request *CompareCloudNativeAPIGatewayMCPToolVersionRequest) {
    request = &CompareCloudNativeAPIGatewayMCPToolVersionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CompareCloudNativeAPIGatewayMCPToolVersion")
    
    
    return
}

func NewCompareCloudNativeAPIGatewayMCPToolVersionResponse() (response *CompareCloudNativeAPIGatewayMCPToolVersionResponse) {
    response = &CompareCloudNativeAPIGatewayMCPToolVersionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CompareCloudNativeAPIGatewayMCPToolVersion
// This API is used to modify a cloud-native intelligent gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CompareCloudNativeAPIGatewayMCPToolVersion(request *CompareCloudNativeAPIGatewayMCPToolVersionRequest) (response *CompareCloudNativeAPIGatewayMCPToolVersionResponse, err error) {
    return c.CompareCloudNativeAPIGatewayMCPToolVersionWithContext(context.Background(), request)
}

// CompareCloudNativeAPIGatewayMCPToolVersion
// This API is used to modify a cloud-native intelligent gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CompareCloudNativeAPIGatewayMCPToolVersionWithContext(ctx context.Context, request *CompareCloudNativeAPIGatewayMCPToolVersionRequest) (response *CompareCloudNativeAPIGatewayMCPToolVersionResponse, err error) {
    if request == nil {
        request = NewCompareCloudNativeAPIGatewayMCPToolVersionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CompareCloudNativeAPIGatewayMCPToolVersion")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CompareCloudNativeAPIGatewayMCPToolVersion require credential")
    }

    request.SetContext(ctx)
    
    response = NewCompareCloudNativeAPIGatewayMCPToolVersionResponse()
    err = c.Send(request, response)
    return
}

func NewCreateAIGWCustomGuardrailPolicyRequest() (request *CreateAIGWCustomGuardrailPolicyRequest) {
    request = &CreateAIGWCustomGuardrailPolicyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CreateAIGWCustomGuardrailPolicy")
    
    
    return
}

func NewCreateAIGWCustomGuardrailPolicyResponse() (response *CreateAIGWCustomGuardrailPolicyResponse) {
    response = &CreateAIGWCustomGuardrailPolicyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateAIGWCustomGuardrailPolicy
// This API is used to create a custom security service policy. It supports direction-based review, external authentication, review windows, and priorities. Starting from version 3.9.9, a maximum of 50 policies can be bound to each capability of each resource in total. PII is counted separately for logs and forwarding. Repeated binding of the same resource and policy does not occupy additional quota. If the limit is exceeded, LimitExceeded.LimitExceeded is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCEINUSE_CUSTOMGUARDRAILGLOBAL = "ResourceInUse.CustomGuardrailGlobal"
//  RESOURCEINUSE_CUSTOMGUARDRAILROUTE = "ResourceInUse.CustomGuardrailRoute"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateAIGWCustomGuardrailPolicy(request *CreateAIGWCustomGuardrailPolicyRequest) (response *CreateAIGWCustomGuardrailPolicyResponse, err error) {
    return c.CreateAIGWCustomGuardrailPolicyWithContext(context.Background(), request)
}

// CreateAIGWCustomGuardrailPolicy
// This API is used to create a custom security service policy. It supports direction-based review, external authentication, review windows, and priorities. Starting from version 3.9.9, a maximum of 50 policies can be bound to each capability of each resource in total. PII is counted separately for logs and forwarding. Repeated binding of the same resource and policy does not occupy additional quota. If the limit is exceeded, LimitExceeded.LimitExceeded is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCEINUSE_CUSTOMGUARDRAILGLOBAL = "ResourceInUse.CustomGuardrailGlobal"
//  RESOURCEINUSE_CUSTOMGUARDRAILROUTE = "ResourceInUse.CustomGuardrailRoute"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateAIGWCustomGuardrailPolicyWithContext(ctx context.Context, request *CreateAIGWCustomGuardrailPolicyRequest) (response *CreateAIGWCustomGuardrailPolicyResponse, err error) {
    if request == nil {
        request = NewCreateAIGWCustomGuardrailPolicyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CreateAIGWCustomGuardrailPolicy")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateAIGWCustomGuardrailPolicy require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateAIGWCustomGuardrailPolicyResponse()
    err = c.Send(request, response)
    return
}

func NewCreateAIGWLLMAutoRouteRecommendationRequest() (request *CreateAIGWLLMAutoRouteRecommendationRequest) {
    request = &CreateAIGWLLMAutoRouteRecommendationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CreateAIGWLLMAutoRouteRecommendation")
    
    
    return
}

func NewCreateAIGWLLMAutoRouteRecommendationResponse() (response *CreateAIGWLLMAutoRouteRecommendationResponse) {
    response = &CreateAIGWLLMAutoRouteRecommendationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateAIGWLLMAutoRouteRecommendation
// This API is used to create an AUTO route recommendation for a specified gateway instance.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateAIGWLLMAutoRouteRecommendation(request *CreateAIGWLLMAutoRouteRecommendationRequest) (response *CreateAIGWLLMAutoRouteRecommendationResponse, err error) {
    return c.CreateAIGWLLMAutoRouteRecommendationWithContext(context.Background(), request)
}

// CreateAIGWLLMAutoRouteRecommendation
// This API is used to create an AUTO route recommendation for a specified gateway instance.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateAIGWLLMAutoRouteRecommendationWithContext(ctx context.Context, request *CreateAIGWLLMAutoRouteRecommendationRequest) (response *CreateAIGWLLMAutoRouteRecommendationResponse, err error) {
    if request == nil {
        request = NewCreateAIGWLLMAutoRouteRecommendationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CreateAIGWLLMAutoRouteRecommendation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateAIGWLLMAutoRouteRecommendation require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateAIGWLLMAutoRouteRecommendationResponse()
    err = c.Send(request, response)
    return
}

func NewCreateAIGWMAGRequest() (request *CreateAIGWMAGRequest) {
    request = &CreateAIGWMAGRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CreateAIGWMAG")
    
    
    return
}

func NewCreateAIGWMAGResponse() (response *CreateAIGWMAGResponse) {
    response = &CreateAIGWMAGResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateAIGWMAG
// This API is used to create an AI gateway model access group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateAIGWMAG(request *CreateAIGWMAGRequest) (response *CreateAIGWMAGResponse, err error) {
    return c.CreateAIGWMAGWithContext(context.Background(), request)
}

// CreateAIGWMAG
// This API is used to create an AI gateway model access group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateAIGWMAGWithContext(ctx context.Context, request *CreateAIGWMAGRequest) (response *CreateAIGWMAGResponse, err error) {
    if request == nil {
        request = NewCreateAIGWMAGRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CreateAIGWMAG")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateAIGWMAG require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateAIGWMAGResponse()
    err = c.Send(request, response)
    return
}

func NewCreateCloudNativeAPIGatewayAIQuotaRequest() (request *CreateCloudNativeAPIGatewayAIQuotaRequest) {
    request = &CreateCloudNativeAPIGatewayAIQuotaRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CreateCloudNativeAPIGatewayAIQuota")
    
    
    return
}

func NewCreateCloudNativeAPIGatewayAIQuotaResponse() (response *CreateCloudNativeAPIGatewayAIQuotaResponse) {
    response = &CreateCloudNativeAPIGatewayAIQuotaResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateCloudNativeAPIGatewayAIQuota
// This API is used to create AI gateway quotas.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_QUOTAPERIODCONFLICT = "InvalidParameterValue.QuotaPeriodConflict"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayAIQuota(request *CreateCloudNativeAPIGatewayAIQuotaRequest) (response *CreateCloudNativeAPIGatewayAIQuotaResponse, err error) {
    return c.CreateCloudNativeAPIGatewayAIQuotaWithContext(context.Background(), request)
}

// CreateCloudNativeAPIGatewayAIQuota
// This API is used to create AI gateway quotas.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_QUOTAPERIODCONFLICT = "InvalidParameterValue.QuotaPeriodConflict"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayAIQuotaWithContext(ctx context.Context, request *CreateCloudNativeAPIGatewayAIQuotaRequest) (response *CreateCloudNativeAPIGatewayAIQuotaResponse, err error) {
    if request == nil {
        request = NewCreateCloudNativeAPIGatewayAIQuotaRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CreateCloudNativeAPIGatewayAIQuota")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateCloudNativeAPIGatewayAIQuota require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateCloudNativeAPIGatewayAIQuotaResponse()
    err = c.Send(request, response)
    return
}

func NewCreateCloudNativeAPIGatewayAIServiceSourceRequest() (request *CreateCloudNativeAPIGatewayAIServiceSourceRequest) {
    request = &CreateCloudNativeAPIGatewayAIServiceSourceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CreateCloudNativeAPIGatewayAIServiceSource")
    
    
    return
}

func NewCreateCloudNativeAPIGatewayAIServiceSourceResponse() (response *CreateCloudNativeAPIGatewayAIServiceSourceResponse) {
    response = &CreateCloudNativeAPIGatewayAIServiceSourceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateCloudNativeAPIGatewayAIServiceSource
// This API is used to create an AI service source for a cloud-native gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayAIServiceSource(request *CreateCloudNativeAPIGatewayAIServiceSourceRequest) (response *CreateCloudNativeAPIGatewayAIServiceSourceResponse, err error) {
    return c.CreateCloudNativeAPIGatewayAIServiceSourceWithContext(context.Background(), request)
}

// CreateCloudNativeAPIGatewayAIServiceSource
// This API is used to create an AI service source for a cloud-native gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayAIServiceSourceWithContext(ctx context.Context, request *CreateCloudNativeAPIGatewayAIServiceSourceRequest) (response *CreateCloudNativeAPIGatewayAIServiceSourceResponse, err error) {
    if request == nil {
        request = NewCreateCloudNativeAPIGatewayAIServiceSourceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CreateCloudNativeAPIGatewayAIServiceSource")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateCloudNativeAPIGatewayAIServiceSource require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateCloudNativeAPIGatewayAIServiceSourceResponse()
    err = c.Send(request, response)
    return
}

func NewCreateCloudNativeAPIGatewayConsumerRequest() (request *CreateCloudNativeAPIGatewayConsumerRequest) {
    request = &CreateCloudNativeAPIGatewayConsumerRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CreateCloudNativeAPIGatewayConsumer")
    
    
    return
}

func NewCreateCloudNativeAPIGatewayConsumerResponse() (response *CreateCloudNativeAPIGatewayConsumerResponse) {
    response = &CreateCloudNativeAPIGatewayConsumerResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateCloudNativeAPIGatewayConsumer
// This API is used to create an AI gateway consumer.
//
// [Consumer API Key Validity v1.0.7] When SecretBindType=AutoGenerate, AutoSecretKey supports an optional Validity, and the validity rules are the same as those for single creation. For Explicit Existing/None, AutoSecretKey is not allowed. If SecretBindType is omitted, the legacy binding inference is used, and AutoSecretKey is not processed. The returned ID is the consumer ID, not the key ID.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayConsumer(request *CreateCloudNativeAPIGatewayConsumerRequest) (response *CreateCloudNativeAPIGatewayConsumerResponse, err error) {
    return c.CreateCloudNativeAPIGatewayConsumerWithContext(context.Background(), request)
}

// CreateCloudNativeAPIGatewayConsumer
// This API is used to create an AI gateway consumer.
//
// [Consumer API Key Validity v1.0.7] When SecretBindType=AutoGenerate, AutoSecretKey supports an optional Validity, and the validity rules are the same as those for single creation. For Explicit Existing/None, AutoSecretKey is not allowed. If SecretBindType is omitted, the legacy binding inference is used, and AutoSecretKey is not processed. The returned ID is the consumer ID, not the key ID.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayConsumerWithContext(ctx context.Context, request *CreateCloudNativeAPIGatewayConsumerRequest) (response *CreateCloudNativeAPIGatewayConsumerResponse, err error) {
    if request == nil {
        request = NewCreateCloudNativeAPIGatewayConsumerRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CreateCloudNativeAPIGatewayConsumer")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateCloudNativeAPIGatewayConsumer require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateCloudNativeAPIGatewayConsumerResponse()
    err = c.Send(request, response)
    return
}

func NewCreateCloudNativeAPIGatewayConsumerGroupRequest() (request *CreateCloudNativeAPIGatewayConsumerGroupRequest) {
    request = &CreateCloudNativeAPIGatewayConsumerGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CreateCloudNativeAPIGatewayConsumerGroup")
    
    
    return
}

func NewCreateCloudNativeAPIGatewayConsumerGroupResponse() (response *CreateCloudNativeAPIGatewayConsumerGroupResponse) {
    response = &CreateCloudNativeAPIGatewayConsumerGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateCloudNativeAPIGatewayConsumerGroup
// This API is used to create an AI gateway consumer group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayConsumerGroup(request *CreateCloudNativeAPIGatewayConsumerGroupRequest) (response *CreateCloudNativeAPIGatewayConsumerGroupResponse, err error) {
    return c.CreateCloudNativeAPIGatewayConsumerGroupWithContext(context.Background(), request)
}

// CreateCloudNativeAPIGatewayConsumerGroup
// This API is used to create an AI gateway consumer group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayConsumerGroupWithContext(ctx context.Context, request *CreateCloudNativeAPIGatewayConsumerGroupRequest) (response *CreateCloudNativeAPIGatewayConsumerGroupResponse, err error) {
    if request == nil {
        request = NewCreateCloudNativeAPIGatewayConsumerGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CreateCloudNativeAPIGatewayConsumerGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateCloudNativeAPIGatewayConsumerGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateCloudNativeAPIGatewayConsumerGroupResponse()
    err = c.Send(request, response)
    return
}

func NewCreateCloudNativeAPIGatewayLLMModelAPIRequest() (request *CreateCloudNativeAPIGatewayLLMModelAPIRequest) {
    request = &CreateCloudNativeAPIGatewayLLMModelAPIRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CreateCloudNativeAPIGatewayLLMModelAPI")
    
    
    return
}

func NewCreateCloudNativeAPIGatewayLLMModelAPIResponse() (response *CreateCloudNativeAPIGatewayLLMModelAPIResponse) {
    response = &CreateCloudNativeAPIGatewayLLMModelAPIResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateCloudNativeAPIGatewayLLMModelAPI
// This API is used to create an LLM model API. AUTO intelligent routing can enable intelligent compression through ModelServiceRoute.AutoRouteConfig.CompressionEnabled, which requires the Chat scenario, gateway version 3.9.9 or later, and context compression capability. CompressionStatus and CompressionError are read-only query fields and are ignored when submitted. Sensitive information routing can reference enabled content security policies that cover this model API through SensitiveWordRoute.PolicyIds.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayLLMModelAPI(request *CreateCloudNativeAPIGatewayLLMModelAPIRequest) (response *CreateCloudNativeAPIGatewayLLMModelAPIResponse, err error) {
    return c.CreateCloudNativeAPIGatewayLLMModelAPIWithContext(context.Background(), request)
}

// CreateCloudNativeAPIGatewayLLMModelAPI
// This API is used to create an LLM model API. AUTO intelligent routing can enable intelligent compression through ModelServiceRoute.AutoRouteConfig.CompressionEnabled, which requires the Chat scenario, gateway version 3.9.9 or later, and context compression capability. CompressionStatus and CompressionError are read-only query fields and are ignored when submitted. Sensitive information routing can reference enabled content security policies that cover this model API through SensitiveWordRoute.PolicyIds.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayLLMModelAPIWithContext(ctx context.Context, request *CreateCloudNativeAPIGatewayLLMModelAPIRequest) (response *CreateCloudNativeAPIGatewayLLMModelAPIResponse, err error) {
    if request == nil {
        request = NewCreateCloudNativeAPIGatewayLLMModelAPIRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CreateCloudNativeAPIGatewayLLMModelAPI")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateCloudNativeAPIGatewayLLMModelAPI require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateCloudNativeAPIGatewayLLMModelAPIResponse()
    err = c.Send(request, response)
    return
}

func NewCreateCloudNativeAPIGatewayLLMModelPriceRequest() (request *CreateCloudNativeAPIGatewayLLMModelPriceRequest) {
    request = &CreateCloudNativeAPIGatewayLLMModelPriceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CreateCloudNativeAPIGatewayLLMModelPrice")
    
    
    return
}

func NewCreateCloudNativeAPIGatewayLLMModelPriceResponse() (response *CreateCloudNativeAPIGatewayLLMModelPriceResponse) {
    response = &CreateCloudNativeAPIGatewayLLMModelPriceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateCloudNativeAPIGatewayLLMModelPrice
// This API is used to create AI gateway model unit price configurations.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayLLMModelPrice(request *CreateCloudNativeAPIGatewayLLMModelPriceRequest) (response *CreateCloudNativeAPIGatewayLLMModelPriceResponse, err error) {
    return c.CreateCloudNativeAPIGatewayLLMModelPriceWithContext(context.Background(), request)
}

// CreateCloudNativeAPIGatewayLLMModelPrice
// This API is used to create AI gateway model unit price configurations.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayLLMModelPriceWithContext(ctx context.Context, request *CreateCloudNativeAPIGatewayLLMModelPriceRequest) (response *CreateCloudNativeAPIGatewayLLMModelPriceResponse, err error) {
    if request == nil {
        request = NewCreateCloudNativeAPIGatewayLLMModelPriceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CreateCloudNativeAPIGatewayLLMModelPrice")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateCloudNativeAPIGatewayLLMModelPrice require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateCloudNativeAPIGatewayLLMModelPriceResponse()
    err = c.Send(request, response)
    return
}

func NewCreateCloudNativeAPIGatewayLLMModelServiceRequest() (request *CreateCloudNativeAPIGatewayLLMModelServiceRequest) {
    request = &CreateCloudNativeAPIGatewayLLMModelServiceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CreateCloudNativeAPIGatewayLLMModelService")
    
    
    return
}

func NewCreateCloudNativeAPIGatewayLLMModelServiceResponse() (response *CreateCloudNativeAPIGatewayLLMModelServiceResponse) {
    response = &CreateCloudNativeAPIGatewayLLMModelServiceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateCloudNativeAPIGatewayLLMModelService
// This API is used to create an LLM model service in a specified gateway instance. The Name must be unique within the same gateway. You can choose whether to disable upstream compression negotiation for providers that explicitly request gzip.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayLLMModelService(request *CreateCloudNativeAPIGatewayLLMModelServiceRequest) (response *CreateCloudNativeAPIGatewayLLMModelServiceResponse, err error) {
    return c.CreateCloudNativeAPIGatewayLLMModelServiceWithContext(context.Background(), request)
}

// CreateCloudNativeAPIGatewayLLMModelService
// This API is used to create an LLM model service in a specified gateway instance. The Name must be unique within the same gateway. You can choose whether to disable upstream compression negotiation for providers that explicitly request gzip.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayLLMModelServiceWithContext(ctx context.Context, request *CreateCloudNativeAPIGatewayLLMModelServiceRequest) (response *CreateCloudNativeAPIGatewayLLMModelServiceResponse, err error) {
    if request == nil {
        request = NewCreateCloudNativeAPIGatewayLLMModelServiceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CreateCloudNativeAPIGatewayLLMModelService")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateCloudNativeAPIGatewayLLMModelService require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateCloudNativeAPIGatewayLLMModelServiceResponse()
    err = c.Send(request, response)
    return
}

func NewCreateCloudNativeAPIGatewayMCPRouteRequest() (request *CreateCloudNativeAPIGatewayMCPRouteRequest) {
    request = &CreateCloudNativeAPIGatewayMCPRouteRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CreateCloudNativeAPIGatewayMCPRoute")
    
    
    return
}

func NewCreateCloudNativeAPIGatewayMCPRouteResponse() (response *CreateCloudNativeAPIGatewayMCPRouteResponse) {
    response = &CreateCloudNativeAPIGatewayMCPRouteResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateCloudNativeAPIGatewayMCPRoute
// This API is used to obtain COS-related information before uploading a plugin.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
func (c *Client) CreateCloudNativeAPIGatewayMCPRoute(request *CreateCloudNativeAPIGatewayMCPRouteRequest) (response *CreateCloudNativeAPIGatewayMCPRouteResponse, err error) {
    return c.CreateCloudNativeAPIGatewayMCPRouteWithContext(context.Background(), request)
}

// CreateCloudNativeAPIGatewayMCPRoute
// This API is used to obtain COS-related information before uploading a plugin.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
func (c *Client) CreateCloudNativeAPIGatewayMCPRouteWithContext(ctx context.Context, request *CreateCloudNativeAPIGatewayMCPRouteRequest) (response *CreateCloudNativeAPIGatewayMCPRouteResponse, err error) {
    if request == nil {
        request = NewCreateCloudNativeAPIGatewayMCPRouteRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CreateCloudNativeAPIGatewayMCPRoute")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateCloudNativeAPIGatewayMCPRoute require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateCloudNativeAPIGatewayMCPRouteResponse()
    err = c.Send(request, response)
    return
}

func NewCreateCloudNativeAPIGatewayMCPServerRequest() (request *CreateCloudNativeAPIGatewayMCPServerRequest) {
    request = &CreateCloudNativeAPIGatewayMCPServerRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CreateCloudNativeAPIGatewayMCPServer")
    
    
    return
}

func NewCreateCloudNativeAPIGatewayMCPServerResponse() (response *CreateCloudNativeAPIGatewayMCPServerResponse) {
    response = &CreateCloudNativeAPIGatewayMCPServerResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateCloudNativeAPIGatewayMCPServer
// This API is used to create an AI Gateway MCP Server.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayMCPServer(request *CreateCloudNativeAPIGatewayMCPServerRequest) (response *CreateCloudNativeAPIGatewayMCPServerResponse, err error) {
    return c.CreateCloudNativeAPIGatewayMCPServerWithContext(context.Background(), request)
}

// CreateCloudNativeAPIGatewayMCPServer
// This API is used to create an AI Gateway MCP Server.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayMCPServerWithContext(ctx context.Context, request *CreateCloudNativeAPIGatewayMCPServerRequest) (response *CreateCloudNativeAPIGatewayMCPServerResponse, err error) {
    if request == nil {
        request = NewCreateCloudNativeAPIGatewayMCPServerRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CreateCloudNativeAPIGatewayMCPServer")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateCloudNativeAPIGatewayMCPServer require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateCloudNativeAPIGatewayMCPServerResponse()
    err = c.Send(request, response)
    return
}

func NewCreateCloudNativeAPIGatewayMCPToolRequest() (request *CreateCloudNativeAPIGatewayMCPToolRequest) {
    request = &CreateCloudNativeAPIGatewayMCPToolRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CreateCloudNativeAPIGatewayMCPTool")
    
    
    return
}

func NewCreateCloudNativeAPIGatewayMCPToolResponse() (response *CreateCloudNativeAPIGatewayMCPToolResponse) {
    response = &CreateCloudNativeAPIGatewayMCPToolResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateCloudNativeAPIGatewayMCPTool
// This API is used to create an AI Gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayMCPTool(request *CreateCloudNativeAPIGatewayMCPToolRequest) (response *CreateCloudNativeAPIGatewayMCPToolResponse, err error) {
    return c.CreateCloudNativeAPIGatewayMCPToolWithContext(context.Background(), request)
}

// CreateCloudNativeAPIGatewayMCPTool
// This API is used to create an AI Gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewayMCPToolWithContext(ctx context.Context, request *CreateCloudNativeAPIGatewayMCPToolRequest) (response *CreateCloudNativeAPIGatewayMCPToolResponse, err error) {
    if request == nil {
        request = NewCreateCloudNativeAPIGatewayMCPToolRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CreateCloudNativeAPIGatewayMCPTool")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateCloudNativeAPIGatewayMCPTool require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateCloudNativeAPIGatewayMCPToolResponse()
    err = c.Send(request, response)
    return
}

func NewCreateCloudNativeAPIGatewaySecretKeyRequest() (request *CreateCloudNativeAPIGatewaySecretKeyRequest) {
    request = &CreateCloudNativeAPIGatewaySecretKeyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CreateCloudNativeAPIGatewaySecretKey")
    
    
    return
}

func NewCreateCloudNativeAPIGatewaySecretKeyResponse() (response *CreateCloudNativeAPIGatewaySecretKeyResponse) {
    response = &CreateCloudNativeAPIGatewaySecretKeyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateCloudNativeAPIGatewaySecretKey
// This API is used to create a consumer key.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  RESOURCEUNAVAILABLE_NOTPURCHASED = "ResourceUnavailable.NotPurchased"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewaySecretKey(request *CreateCloudNativeAPIGatewaySecretKeyRequest) (response *CreateCloudNativeAPIGatewaySecretKeyResponse, err error) {
    return c.CreateCloudNativeAPIGatewaySecretKeyWithContext(context.Background(), request)
}

// CreateCloudNativeAPIGatewaySecretKey
// This API is used to create a consumer key.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  RESOURCEUNAVAILABLE_NOTPURCHASED = "ResourceUnavailable.NotPurchased"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateCloudNativeAPIGatewaySecretKeyWithContext(ctx context.Context, request *CreateCloudNativeAPIGatewaySecretKeyRequest) (response *CreateCloudNativeAPIGatewaySecretKeyResponse, err error) {
    if request == nil {
        request = NewCreateCloudNativeAPIGatewaySecretKeyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CreateCloudNativeAPIGatewaySecretKey")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateCloudNativeAPIGatewaySecretKey require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateCloudNativeAPIGatewaySecretKeyResponse()
    err = c.Send(request, response)
    return
}

func NewCreateOrModifyCloudNativeAPIGatewayIPRestrictionRequest() (request *CreateOrModifyCloudNativeAPIGatewayIPRestrictionRequest) {
    request = &CreateOrModifyCloudNativeAPIGatewayIPRestrictionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "CreateOrModifyCloudNativeAPIGatewayIPRestriction")
    
    
    return
}

func NewCreateOrModifyCloudNativeAPIGatewayIPRestrictionResponse() (response *CreateOrModifyCloudNativeAPIGatewayIPRestrictionResponse) {
    response = &CreateOrModifyCloudNativeAPIGatewayIPRestrictionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateOrModifyCloudNativeAPIGatewayIPRestriction
// This API is used to create or modify the access control of a cloud-native gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateOrModifyCloudNativeAPIGatewayIPRestriction(request *CreateOrModifyCloudNativeAPIGatewayIPRestrictionRequest) (response *CreateOrModifyCloudNativeAPIGatewayIPRestrictionResponse, err error) {
    return c.CreateOrModifyCloudNativeAPIGatewayIPRestrictionWithContext(context.Background(), request)
}

// CreateOrModifyCloudNativeAPIGatewayIPRestriction
// This API is used to create or modify the access control of a cloud-native gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateOrModifyCloudNativeAPIGatewayIPRestrictionWithContext(ctx context.Context, request *CreateOrModifyCloudNativeAPIGatewayIPRestrictionRequest) (response *CreateOrModifyCloudNativeAPIGatewayIPRestrictionResponse, err error) {
    if request == nil {
        request = NewCreateOrModifyCloudNativeAPIGatewayIPRestrictionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "CreateOrModifyCloudNativeAPIGatewayIPRestriction")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateOrModifyCloudNativeAPIGatewayIPRestriction require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateOrModifyCloudNativeAPIGatewayIPRestrictionResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteAIGWCustomGuardrailPolicyRequest() (request *DeleteAIGWCustomGuardrailPolicyRequest) {
    request = &DeleteAIGWCustomGuardrailPolicyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DeleteAIGWCustomGuardrailPolicy")
    
    
    return
}

func NewDeleteAIGWCustomGuardrailPolicyResponse() (response *DeleteAIGWCustomGuardrailPolicyResponse) {
    response = &DeleteAIGWCustomGuardrailPolicyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteAIGWCustomGuardrailPolicy
// This API is used to first clean up the Route plugin projection of the policy, and then delete the policy and its bindings. If the cleanup fails, Result.Success=false is returned, and the policy is retained for retry after troubleshooting. The bound model, MCP, Agent, or audit engine service is not deleted. The gateway must meet the minimum version 3.9.6, and cngw-ai-custom-guardrail must be installed, enabled, and loaded. Creation, modification, and deletion require the gateway to be in a stable Running state. Policies cannot be modified during upgrade, rollback, or upgrade cancellation.
//
// 
//
// This product is cngw, and its version is 2023-04-18. Configure common parameters and signatures according to TencentCloud API specifications. In API Explorer, select the target environment. The sample request body contains only business parameters, and the Chinese diagnostic sample assumes the common parameter Language=zh-CN. All business fields in the response are located in Response.Result, and Response.RequestId is the TencentCloud API request ID. An HTTP success does not mean Result.Success=true. The sample IDs, domain names, and authentication values are placeholders and must be replaced with actual values.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCEINUSE_CUSTOMGUARDRAILGLOBAL = "ResourceInUse.CustomGuardrailGlobal"
//  RESOURCEINUSE_CUSTOMGUARDRAILROUTE = "ResourceInUse.CustomGuardrailRoute"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteAIGWCustomGuardrailPolicy(request *DeleteAIGWCustomGuardrailPolicyRequest) (response *DeleteAIGWCustomGuardrailPolicyResponse, err error) {
    return c.DeleteAIGWCustomGuardrailPolicyWithContext(context.Background(), request)
}

// DeleteAIGWCustomGuardrailPolicy
// This API is used to first clean up the Route plugin projection of the policy, and then delete the policy and its bindings. If the cleanup fails, Result.Success=false is returned, and the policy is retained for retry after troubleshooting. The bound model, MCP, Agent, or audit engine service is not deleted. The gateway must meet the minimum version 3.9.6, and cngw-ai-custom-guardrail must be installed, enabled, and loaded. Creation, modification, and deletion require the gateway to be in a stable Running state. Policies cannot be modified during upgrade, rollback, or upgrade cancellation.
//
// 
//
// This product is cngw, and its version is 2023-04-18. Configure common parameters and signatures according to TencentCloud API specifications. In API Explorer, select the target environment. The sample request body contains only business parameters, and the Chinese diagnostic sample assumes the common parameter Language=zh-CN. All business fields in the response are located in Response.Result, and Response.RequestId is the TencentCloud API request ID. An HTTP success does not mean Result.Success=true. The sample IDs, domain names, and authentication values are placeholders and must be replaced with actual values.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCEINUSE_CUSTOMGUARDRAILGLOBAL = "ResourceInUse.CustomGuardrailGlobal"
//  RESOURCEINUSE_CUSTOMGUARDRAILROUTE = "ResourceInUse.CustomGuardrailRoute"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteAIGWCustomGuardrailPolicyWithContext(ctx context.Context, request *DeleteAIGWCustomGuardrailPolicyRequest) (response *DeleteAIGWCustomGuardrailPolicyResponse, err error) {
    if request == nil {
        request = NewDeleteAIGWCustomGuardrailPolicyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DeleteAIGWCustomGuardrailPolicy")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteAIGWCustomGuardrailPolicy require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteAIGWCustomGuardrailPolicyResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteAIGWLLMCustomModelRequest() (request *DeleteAIGWLLMCustomModelRequest) {
    request = &DeleteAIGWLLMCustomModelRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DeleteAIGWLLMCustomModel")
    
    
    return
}

func NewDeleteAIGWLLMCustomModelResponse() (response *DeleteAIGWLLMCustomModelResponse) {
    response = &DeleteAIGWLLMCustomModelResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteAIGWLLMCustomModel
// This API is used to delete a custom model under a specified gateway instance.
//
// error code that may be returned:
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteAIGWLLMCustomModel(request *DeleteAIGWLLMCustomModelRequest) (response *DeleteAIGWLLMCustomModelResponse, err error) {
    return c.DeleteAIGWLLMCustomModelWithContext(context.Background(), request)
}

// DeleteAIGWLLMCustomModel
// This API is used to delete a custom model under a specified gateway instance.
//
// error code that may be returned:
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteAIGWLLMCustomModelWithContext(ctx context.Context, request *DeleteAIGWLLMCustomModelRequest) (response *DeleteAIGWLLMCustomModelResponse, err error) {
    if request == nil {
        request = NewDeleteAIGWLLMCustomModelRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DeleteAIGWLLMCustomModel")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteAIGWLLMCustomModel require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteAIGWLLMCustomModelResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteAIGWMAGRequest() (request *DeleteAIGWMAGRequest) {
    request = &DeleteAIGWMAGRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DeleteAIGWMAG")
    
    
    return
}

func NewDeleteAIGWMAGResponse() (response *DeleteAIGWMAGResponse) {
    response = &DeleteAIGWMAGResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteAIGWMAG
// This API is used to delete an AI gateway model access group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteAIGWMAG(request *DeleteAIGWMAGRequest) (response *DeleteAIGWMAGResponse, err error) {
    return c.DeleteAIGWMAGWithContext(context.Background(), request)
}

// DeleteAIGWMAG
// This API is used to delete an AI gateway model access group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteAIGWMAGWithContext(ctx context.Context, request *DeleteAIGWMAGRequest) (response *DeleteAIGWMAGResponse, err error) {
    if request == nil {
        request = NewDeleteAIGWMAGRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DeleteAIGWMAG")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteAIGWMAG require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteAIGWMAGResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCloudNativeAPIGatewayAIQuotaRequest() (request *DeleteCloudNativeAPIGatewayAIQuotaRequest) {
    request = &DeleteCloudNativeAPIGatewayAIQuotaRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DeleteCloudNativeAPIGatewayAIQuota")
    
    
    return
}

func NewDeleteCloudNativeAPIGatewayAIQuotaResponse() (response *DeleteCloudNativeAPIGatewayAIQuotaResponse) {
    response = &DeleteCloudNativeAPIGatewayAIQuotaResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCloudNativeAPIGatewayAIQuota
// This API is used to delete AI gateway quotas.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayAIQuota(request *DeleteCloudNativeAPIGatewayAIQuotaRequest) (response *DeleteCloudNativeAPIGatewayAIQuotaResponse, err error) {
    return c.DeleteCloudNativeAPIGatewayAIQuotaWithContext(context.Background(), request)
}

// DeleteCloudNativeAPIGatewayAIQuota
// This API is used to delete AI gateway quotas.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayAIQuotaWithContext(ctx context.Context, request *DeleteCloudNativeAPIGatewayAIQuotaRequest) (response *DeleteCloudNativeAPIGatewayAIQuotaResponse, err error) {
    if request == nil {
        request = NewDeleteCloudNativeAPIGatewayAIQuotaRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DeleteCloudNativeAPIGatewayAIQuota")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCloudNativeAPIGatewayAIQuota require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCloudNativeAPIGatewayAIQuotaResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCloudNativeAPIGatewayAIServiceSourceRequest() (request *DeleteCloudNativeAPIGatewayAIServiceSourceRequest) {
    request = &DeleteCloudNativeAPIGatewayAIServiceSourceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DeleteCloudNativeAPIGatewayAIServiceSource")
    
    
    return
}

func NewDeleteCloudNativeAPIGatewayAIServiceSourceResponse() (response *DeleteCloudNativeAPIGatewayAIServiceSourceResponse) {
    response = &DeleteCloudNativeAPIGatewayAIServiceSourceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCloudNativeAPIGatewayAIServiceSource
// This API is used to delete the AI service source of a cloud-native gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayAIServiceSource(request *DeleteCloudNativeAPIGatewayAIServiceSourceRequest) (response *DeleteCloudNativeAPIGatewayAIServiceSourceResponse, err error) {
    return c.DeleteCloudNativeAPIGatewayAIServiceSourceWithContext(context.Background(), request)
}

// DeleteCloudNativeAPIGatewayAIServiceSource
// This API is used to delete the AI service source of a cloud-native gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayAIServiceSourceWithContext(ctx context.Context, request *DeleteCloudNativeAPIGatewayAIServiceSourceRequest) (response *DeleteCloudNativeAPIGatewayAIServiceSourceResponse, err error) {
    if request == nil {
        request = NewDeleteCloudNativeAPIGatewayAIServiceSourceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DeleteCloudNativeAPIGatewayAIServiceSource")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCloudNativeAPIGatewayAIServiceSource require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCloudNativeAPIGatewayAIServiceSourceResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCloudNativeAPIGatewayConsumerRequest() (request *DeleteCloudNativeAPIGatewayConsumerRequest) {
    request = &DeleteCloudNativeAPIGatewayConsumerRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DeleteCloudNativeAPIGatewayConsumer")
    
    
    return
}

func NewDeleteCloudNativeAPIGatewayConsumerResponse() (response *DeleteCloudNativeAPIGatewayConsumerResponse) {
    response = &DeleteCloudNativeAPIGatewayConsumerResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCloudNativeAPIGatewayConsumer
// This API is used to delete an AI gateway consumer. If the consumer is bound to a consumer group/key, unbind it first.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayConsumer(request *DeleteCloudNativeAPIGatewayConsumerRequest) (response *DeleteCloudNativeAPIGatewayConsumerResponse, err error) {
    return c.DeleteCloudNativeAPIGatewayConsumerWithContext(context.Background(), request)
}

// DeleteCloudNativeAPIGatewayConsumer
// This API is used to delete an AI gateway consumer. If the consumer is bound to a consumer group/key, unbind it first.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayConsumerWithContext(ctx context.Context, request *DeleteCloudNativeAPIGatewayConsumerRequest) (response *DeleteCloudNativeAPIGatewayConsumerResponse, err error) {
    if request == nil {
        request = NewDeleteCloudNativeAPIGatewayConsumerRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DeleteCloudNativeAPIGatewayConsumer")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCloudNativeAPIGatewayConsumer require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCloudNativeAPIGatewayConsumerResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCloudNativeAPIGatewayConsumerGroupRequest() (request *DeleteCloudNativeAPIGatewayConsumerGroupRequest) {
    request = &DeleteCloudNativeAPIGatewayConsumerGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DeleteCloudNativeAPIGatewayConsumerGroup")
    
    
    return
}

func NewDeleteCloudNativeAPIGatewayConsumerGroupResponse() (response *DeleteCloudNativeAPIGatewayConsumerGroupResponse) {
    response = &DeleteCloudNativeAPIGatewayConsumerGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCloudNativeAPIGatewayConsumerGroup
// This API is used to delete an AI gateway consumer group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayConsumerGroup(request *DeleteCloudNativeAPIGatewayConsumerGroupRequest) (response *DeleteCloudNativeAPIGatewayConsumerGroupResponse, err error) {
    return c.DeleteCloudNativeAPIGatewayConsumerGroupWithContext(context.Background(), request)
}

// DeleteCloudNativeAPIGatewayConsumerGroup
// This API is used to delete an AI gateway consumer group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayConsumerGroupWithContext(ctx context.Context, request *DeleteCloudNativeAPIGatewayConsumerGroupRequest) (response *DeleteCloudNativeAPIGatewayConsumerGroupResponse, err error) {
    if request == nil {
        request = NewDeleteCloudNativeAPIGatewayConsumerGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DeleteCloudNativeAPIGatewayConsumerGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCloudNativeAPIGatewayConsumerGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCloudNativeAPIGatewayConsumerGroupResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCloudNativeAPIGatewayIPRestrictionRequest() (request *DeleteCloudNativeAPIGatewayIPRestrictionRequest) {
    request = &DeleteCloudNativeAPIGatewayIPRestrictionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DeleteCloudNativeAPIGatewayIPRestriction")
    
    
    return
}

func NewDeleteCloudNativeAPIGatewayIPRestrictionResponse() (response *DeleteCloudNativeAPIGatewayIPRestrictionResponse) {
    response = &DeleteCloudNativeAPIGatewayIPRestrictionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCloudNativeAPIGatewayIPRestriction
// This API is used to delete the access control of a cloud-native gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayIPRestriction(request *DeleteCloudNativeAPIGatewayIPRestrictionRequest) (response *DeleteCloudNativeAPIGatewayIPRestrictionResponse, err error) {
    return c.DeleteCloudNativeAPIGatewayIPRestrictionWithContext(context.Background(), request)
}

// DeleteCloudNativeAPIGatewayIPRestriction
// This API is used to delete the access control of a cloud-native gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayIPRestrictionWithContext(ctx context.Context, request *DeleteCloudNativeAPIGatewayIPRestrictionRequest) (response *DeleteCloudNativeAPIGatewayIPRestrictionResponse, err error) {
    if request == nil {
        request = NewDeleteCloudNativeAPIGatewayIPRestrictionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DeleteCloudNativeAPIGatewayIPRestriction")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCloudNativeAPIGatewayIPRestriction require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCloudNativeAPIGatewayIPRestrictionResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCloudNativeAPIGatewayLLMCacheRequest() (request *DeleteCloudNativeAPIGatewayLLMCacheRequest) {
    request = &DeleteCloudNativeAPIGatewayLLMCacheRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DeleteCloudNativeAPIGatewayLLMCache")
    
    
    return
}

func NewDeleteCloudNativeAPIGatewayLLMCacheResponse() (response *DeleteCloudNativeAPIGatewayLLMCacheResponse) {
    response = &DeleteCloudNativeAPIGatewayLLMCacheResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCloudNativeAPIGatewayLLMCache
// This API is used to delete a model API cache policy.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayLLMCache(request *DeleteCloudNativeAPIGatewayLLMCacheRequest) (response *DeleteCloudNativeAPIGatewayLLMCacheResponse, err error) {
    return c.DeleteCloudNativeAPIGatewayLLMCacheWithContext(context.Background(), request)
}

// DeleteCloudNativeAPIGatewayLLMCache
// This API is used to delete a model API cache policy.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayLLMCacheWithContext(ctx context.Context, request *DeleteCloudNativeAPIGatewayLLMCacheRequest) (response *DeleteCloudNativeAPIGatewayLLMCacheResponse, err error) {
    if request == nil {
        request = NewDeleteCloudNativeAPIGatewayLLMCacheRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DeleteCloudNativeAPIGatewayLLMCache")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCloudNativeAPIGatewayLLMCache require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCloudNativeAPIGatewayLLMCacheResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCloudNativeAPIGatewayLLMModelAPIRequest() (request *DeleteCloudNativeAPIGatewayLLMModelAPIRequest) {
    request = &DeleteCloudNativeAPIGatewayLLMModelAPIRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DeleteCloudNativeAPIGatewayLLMModelAPI")
    
    
    return
}

func NewDeleteCloudNativeAPIGatewayLLMModelAPIResponse() (response *DeleteCloudNativeAPIGatewayLLMModelAPIResponse) {
    response = &DeleteCloudNativeAPIGatewayLLMModelAPIResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCloudNativeAPIGatewayLLMModelAPI
// This API is used to delete an LLM model API.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayLLMModelAPI(request *DeleteCloudNativeAPIGatewayLLMModelAPIRequest) (response *DeleteCloudNativeAPIGatewayLLMModelAPIResponse, err error) {
    return c.DeleteCloudNativeAPIGatewayLLMModelAPIWithContext(context.Background(), request)
}

// DeleteCloudNativeAPIGatewayLLMModelAPI
// This API is used to delete an LLM model API.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayLLMModelAPIWithContext(ctx context.Context, request *DeleteCloudNativeAPIGatewayLLMModelAPIRequest) (response *DeleteCloudNativeAPIGatewayLLMModelAPIResponse, err error) {
    if request == nil {
        request = NewDeleteCloudNativeAPIGatewayLLMModelAPIRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DeleteCloudNativeAPIGatewayLLMModelAPI")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCloudNativeAPIGatewayLLMModelAPI require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCloudNativeAPIGatewayLLMModelAPIResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCloudNativeAPIGatewayLLMModelPriceRequest() (request *DeleteCloudNativeAPIGatewayLLMModelPriceRequest) {
    request = &DeleteCloudNativeAPIGatewayLLMModelPriceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DeleteCloudNativeAPIGatewayLLMModelPrice")
    
    
    return
}

func NewDeleteCloudNativeAPIGatewayLLMModelPriceResponse() (response *DeleteCloudNativeAPIGatewayLLMModelPriceResponse) {
    response = &DeleteCloudNativeAPIGatewayLLMModelPriceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCloudNativeAPIGatewayLLMModelPrice
// This API is used to delete the unit price configuration of an AI Gateway LLM model.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayLLMModelPrice(request *DeleteCloudNativeAPIGatewayLLMModelPriceRequest) (response *DeleteCloudNativeAPIGatewayLLMModelPriceResponse, err error) {
    return c.DeleteCloudNativeAPIGatewayLLMModelPriceWithContext(context.Background(), request)
}

// DeleteCloudNativeAPIGatewayLLMModelPrice
// This API is used to delete the unit price configuration of an AI Gateway LLM model.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayLLMModelPriceWithContext(ctx context.Context, request *DeleteCloudNativeAPIGatewayLLMModelPriceRequest) (response *DeleteCloudNativeAPIGatewayLLMModelPriceResponse, err error) {
    if request == nil {
        request = NewDeleteCloudNativeAPIGatewayLLMModelPriceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DeleteCloudNativeAPIGatewayLLMModelPrice")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCloudNativeAPIGatewayLLMModelPrice require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCloudNativeAPIGatewayLLMModelPriceResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCloudNativeAPIGatewayLLMModelServiceRequest() (request *DeleteCloudNativeAPIGatewayLLMModelServiceRequest) {
    request = &DeleteCloudNativeAPIGatewayLLMModelServiceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DeleteCloudNativeAPIGatewayLLMModelService")
    
    
    return
}

func NewDeleteCloudNativeAPIGatewayLLMModelServiceResponse() (response *DeleteCloudNativeAPIGatewayLLMModelServiceResponse) {
    response = &DeleteCloudNativeAPIGatewayLLMModelServiceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCloudNativeAPIGatewayLLMModelService
// This API is used to delete an LLM model service. If the service is bound to a model API, you must unbind it first.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayLLMModelService(request *DeleteCloudNativeAPIGatewayLLMModelServiceRequest) (response *DeleteCloudNativeAPIGatewayLLMModelServiceResponse, err error) {
    return c.DeleteCloudNativeAPIGatewayLLMModelServiceWithContext(context.Background(), request)
}

// DeleteCloudNativeAPIGatewayLLMModelService
// This API is used to delete an LLM model service. If the service is bound to a model API, you must unbind it first.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayLLMModelServiceWithContext(ctx context.Context, request *DeleteCloudNativeAPIGatewayLLMModelServiceRequest) (response *DeleteCloudNativeAPIGatewayLLMModelServiceResponse, err error) {
    if request == nil {
        request = NewDeleteCloudNativeAPIGatewayLLMModelServiceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DeleteCloudNativeAPIGatewayLLMModelService")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCloudNativeAPIGatewayLLMModelService require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCloudNativeAPIGatewayLLMModelServiceResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCloudNativeAPIGatewayMCPRouteRequest() (request *DeleteCloudNativeAPIGatewayMCPRouteRequest) {
    request = &DeleteCloudNativeAPIGatewayMCPRouteRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DeleteCloudNativeAPIGatewayMCPRoute")
    
    
    return
}

func NewDeleteCloudNativeAPIGatewayMCPRouteResponse() (response *DeleteCloudNativeAPIGatewayMCPRouteResponse) {
    response = &DeleteCloudNativeAPIGatewayMCPRouteResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCloudNativeAPIGatewayMCPRoute
// This API is used to obtain COS-related information before uploading a plugin.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
func (c *Client) DeleteCloudNativeAPIGatewayMCPRoute(request *DeleteCloudNativeAPIGatewayMCPRouteRequest) (response *DeleteCloudNativeAPIGatewayMCPRouteResponse, err error) {
    return c.DeleteCloudNativeAPIGatewayMCPRouteWithContext(context.Background(), request)
}

// DeleteCloudNativeAPIGatewayMCPRoute
// This API is used to obtain COS-related information before uploading a plugin.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
func (c *Client) DeleteCloudNativeAPIGatewayMCPRouteWithContext(ctx context.Context, request *DeleteCloudNativeAPIGatewayMCPRouteRequest) (response *DeleteCloudNativeAPIGatewayMCPRouteResponse, err error) {
    if request == nil {
        request = NewDeleteCloudNativeAPIGatewayMCPRouteRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DeleteCloudNativeAPIGatewayMCPRoute")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCloudNativeAPIGatewayMCPRoute require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCloudNativeAPIGatewayMCPRouteResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCloudNativeAPIGatewayMCPServerRequest() (request *DeleteCloudNativeAPIGatewayMCPServerRequest) {
    request = &DeleteCloudNativeAPIGatewayMCPServerRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DeleteCloudNativeAPIGatewayMCPServer")
    
    
    return
}

func NewDeleteCloudNativeAPIGatewayMCPServerResponse() (response *DeleteCloudNativeAPIGatewayMCPServerResponse) {
    response = &DeleteCloudNativeAPIGatewayMCPServerResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCloudNativeAPIGatewayMCPServer
// This API is used to delete an AI Gateway MCP service.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayMCPServer(request *DeleteCloudNativeAPIGatewayMCPServerRequest) (response *DeleteCloudNativeAPIGatewayMCPServerResponse, err error) {
    return c.DeleteCloudNativeAPIGatewayMCPServerWithContext(context.Background(), request)
}

// DeleteCloudNativeAPIGatewayMCPServer
// This API is used to delete an AI Gateway MCP service.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayMCPServerWithContext(ctx context.Context, request *DeleteCloudNativeAPIGatewayMCPServerRequest) (response *DeleteCloudNativeAPIGatewayMCPServerResponse, err error) {
    if request == nil {
        request = NewDeleteCloudNativeAPIGatewayMCPServerRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DeleteCloudNativeAPIGatewayMCPServer")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCloudNativeAPIGatewayMCPServer require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCloudNativeAPIGatewayMCPServerResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCloudNativeAPIGatewayMCPToolRequest() (request *DeleteCloudNativeAPIGatewayMCPToolRequest) {
    request = &DeleteCloudNativeAPIGatewayMCPToolRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DeleteCloudNativeAPIGatewayMCPTool")
    
    
    return
}

func NewDeleteCloudNativeAPIGatewayMCPToolResponse() (response *DeleteCloudNativeAPIGatewayMCPToolResponse) {
    response = &DeleteCloudNativeAPIGatewayMCPToolResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCloudNativeAPIGatewayMCPTool
// This API is used to delete an AI Gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayMCPTool(request *DeleteCloudNativeAPIGatewayMCPToolRequest) (response *DeleteCloudNativeAPIGatewayMCPToolResponse, err error) {
    return c.DeleteCloudNativeAPIGatewayMCPToolWithContext(context.Background(), request)
}

// DeleteCloudNativeAPIGatewayMCPTool
// This API is used to delete an AI Gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayMCPToolWithContext(ctx context.Context, request *DeleteCloudNativeAPIGatewayMCPToolRequest) (response *DeleteCloudNativeAPIGatewayMCPToolResponse, err error) {
    if request == nil {
        request = NewDeleteCloudNativeAPIGatewayMCPToolRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DeleteCloudNativeAPIGatewayMCPTool")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCloudNativeAPIGatewayMCPTool require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCloudNativeAPIGatewayMCPToolResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCloudNativeAPIGatewayMCPToolVersionRequest() (request *DeleteCloudNativeAPIGatewayMCPToolVersionRequest) {
    request = &DeleteCloudNativeAPIGatewayMCPToolVersionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DeleteCloudNativeAPIGatewayMCPToolVersion")
    
    
    return
}

func NewDeleteCloudNativeAPIGatewayMCPToolVersionResponse() (response *DeleteCloudNativeAPIGatewayMCPToolVersionResponse) {
    response = &DeleteCloudNativeAPIGatewayMCPToolVersionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCloudNativeAPIGatewayMCPToolVersion
// This API is used to modify a cloud-native intelligent gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayMCPToolVersion(request *DeleteCloudNativeAPIGatewayMCPToolVersionRequest) (response *DeleteCloudNativeAPIGatewayMCPToolVersionResponse, err error) {
    return c.DeleteCloudNativeAPIGatewayMCPToolVersionWithContext(context.Background(), request)
}

// DeleteCloudNativeAPIGatewayMCPToolVersion
// This API is used to modify a cloud-native intelligent gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewayMCPToolVersionWithContext(ctx context.Context, request *DeleteCloudNativeAPIGatewayMCPToolVersionRequest) (response *DeleteCloudNativeAPIGatewayMCPToolVersionResponse, err error) {
    if request == nil {
        request = NewDeleteCloudNativeAPIGatewayMCPToolVersionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DeleteCloudNativeAPIGatewayMCPToolVersion")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCloudNativeAPIGatewayMCPToolVersion require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCloudNativeAPIGatewayMCPToolVersionResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCloudNativeAPIGatewaySecretKeyRequest() (request *DeleteCloudNativeAPIGatewaySecretKeyRequest) {
    request = &DeleteCloudNativeAPIGatewaySecretKeyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DeleteCloudNativeAPIGatewaySecretKey")
    
    
    return
}

func NewDeleteCloudNativeAPIGatewaySecretKeyResponse() (response *DeleteCloudNativeAPIGatewaySecretKeyResponse) {
    response = &DeleteCloudNativeAPIGatewaySecretKeyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCloudNativeAPIGatewaySecretKey
// This API is used to delete a consumer key. If the key is bound, unbind it first.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_BATCHKEYPENDING = "OperationDenied.BatchKeyPending"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewaySecretKey(request *DeleteCloudNativeAPIGatewaySecretKeyRequest) (response *DeleteCloudNativeAPIGatewaySecretKeyResponse, err error) {
    return c.DeleteCloudNativeAPIGatewaySecretKeyWithContext(context.Background(), request)
}

// DeleteCloudNativeAPIGatewaySecretKey
// This API is used to delete a consumer key. If the key is bound, unbind it first.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_BATCHKEYPENDING = "OperationDenied.BatchKeyPending"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteCloudNativeAPIGatewaySecretKeyWithContext(ctx context.Context, request *DeleteCloudNativeAPIGatewaySecretKeyRequest) (response *DeleteCloudNativeAPIGatewaySecretKeyResponse, err error) {
    if request == nil {
        request = NewDeleteCloudNativeAPIGatewaySecretKeyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DeleteCloudNativeAPIGatewaySecretKey")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCloudNativeAPIGatewaySecretKey require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCloudNativeAPIGatewaySecretKeyResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAIGWConsumerGroupAIQuotaAllocationRequest() (request *DescribeAIGWConsumerGroupAIQuotaAllocationRequest) {
    request = &DescribeAIGWConsumerGroupAIQuotaAllocationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeAIGWConsumerGroupAIQuotaAllocation")
    
    
    return
}

func NewDescribeAIGWConsumerGroupAIQuotaAllocationResponse() (response *DescribeAIGWConsumerGroupAIQuotaAllocationResponse) {
    response = &DescribeAIGWConsumerGroupAIQuotaAllocationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAIGWConsumerGroupAIQuotaAllocation
// This API is used to query the configuration reference when creating or modifying a consumer group quota. It returns AllocatedQuota and optional SuggestedQuotaLimit by the same quota type and period, without reading actual usage, reserving quota, or blocking saving. If there is no valid quota ancestor, SuggestedQuotaLimit is omitted, indicating no upper-level quota constraint. The gateway must be version 3.9.8 or later, and the target group must be active and not the system ungrouped node.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWConsumerGroupAIQuotaAllocation(request *DescribeAIGWConsumerGroupAIQuotaAllocationRequest) (response *DescribeAIGWConsumerGroupAIQuotaAllocationResponse, err error) {
    return c.DescribeAIGWConsumerGroupAIQuotaAllocationWithContext(context.Background(), request)
}

// DescribeAIGWConsumerGroupAIQuotaAllocation
// This API is used to query the configuration reference when creating or modifying a consumer group quota. It returns AllocatedQuota and optional SuggestedQuotaLimit by the same quota type and period, without reading actual usage, reserving quota, or blocking saving. If there is no valid quota ancestor, SuggestedQuotaLimit is omitted, indicating no upper-level quota constraint. The gateway must be version 3.9.8 or later, and the target group must be active and not the system ungrouped node.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWConsumerGroupAIQuotaAllocationWithContext(ctx context.Context, request *DescribeAIGWConsumerGroupAIQuotaAllocationRequest) (response *DescribeAIGWConsumerGroupAIQuotaAllocationResponse, err error) {
    if request == nil {
        request = NewDescribeAIGWConsumerGroupAIQuotaAllocationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeAIGWConsumerGroupAIQuotaAllocation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAIGWConsumerGroupAIQuotaAllocation require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAIGWConsumerGroupAIQuotaAllocationResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAIGWConsumerGroupAIQuotaListRequest() (request *DescribeAIGWConsumerGroupAIQuotaListRequest) {
    request = &DescribeAIGWConsumerGroupAIQuotaListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeAIGWConsumerGroupAIQuotaList")
    
    
    return
}

func NewDescribeAIGWConsumerGroupAIQuotaListResponse() (response *DescribeAIGWConsumerGroupAIQuotaListResponse) {
    response = &DescribeAIGWConsumerGroupAIQuotaListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAIGWConsumerGroupAIQuotaList
// This API is used to query actual quota rules, usage, and alarms based on the relationship between the current group and its ancestors or descendant groups and direct members. It returns both enabled and disabled rules, does not fill zero for resources without rules, and does not return DefaultPolicy. Filtering is performed before pagination, and alarm statistics cover the full relationship scope. For both custom and synced organizations, the scope is determined by all parent edges and all member affiliations, without filtering by IsPrimary, and duplicate resources are deduplicated. The gateway version must be 3.9.8 or later, and rules can be read for invalid groups.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWConsumerGroupAIQuotaList(request *DescribeAIGWConsumerGroupAIQuotaListRequest) (response *DescribeAIGWConsumerGroupAIQuotaListResponse, err error) {
    return c.DescribeAIGWConsumerGroupAIQuotaListWithContext(context.Background(), request)
}

// DescribeAIGWConsumerGroupAIQuotaList
// This API is used to query actual quota rules, usage, and alarms based on the relationship between the current group and its ancestors or descendant groups and direct members. It returns both enabled and disabled rules, does not fill zero for resources without rules, and does not return DefaultPolicy. Filtering is performed before pagination, and alarm statistics cover the full relationship scope. For both custom and synced organizations, the scope is determined by all parent edges and all member affiliations, without filtering by IsPrimary, and duplicate resources are deduplicated. The gateway version must be 3.9.8 or later, and rules can be read for invalid groups.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWConsumerGroupAIQuotaListWithContext(ctx context.Context, request *DescribeAIGWConsumerGroupAIQuotaListRequest) (response *DescribeAIGWConsumerGroupAIQuotaListResponse, err error) {
    if request == nil {
        request = NewDescribeAIGWConsumerGroupAIQuotaListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeAIGWConsumerGroupAIQuotaList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAIGWConsumerGroupAIQuotaList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAIGWConsumerGroupAIQuotaListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAIGWCustomGuardrailBindableResourcesRequest() (request *DescribeAIGWCustomGuardrailBindableResourcesRequest) {
    request = &DescribeAIGWCustomGuardrailBindableResourcesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeAIGWCustomGuardrailBindableResources")
    
    
    return
}

func NewDescribeAIGWCustomGuardrailBindableResourcesResponse() (response *DescribeAIGWCustomGuardrailBindableResourcesResponse) {
    response = &DescribeAIGWCustomGuardrailBindableResourcesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAIGWCustomGuardrailBindableResources
// This API is used to paginate query binding candidates and Route occupancy by a business resource type. When editing a policy, pass PolicyId to exclude its own occupancy. When selecting, check both Supported and Occupied. Currently blocked Dify/Custom Agent and Legacy SSE MCP do not enter the bindable list. Use ResourceId instead of RouteIds when creating a policy.
//
// 
//
// This product is cngw, and its version is 2023-04-18. Configure common parameters and signatures according to TencentCloud API specifications. In API Explorer, select the target environment. The sample request body contains only business parameters, and the Chinese diagnostic sample assumes the common parameter Language=zh-CN. All business fields in the response are located in Response.Result, and Response.RequestId is the TencentCloud API request ID. An HTTP success does not mean Result.Success=true. The sample IDs, domain names, and authentication values are placeholders and must be replaced with actual values.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWCustomGuardrailBindableResources(request *DescribeAIGWCustomGuardrailBindableResourcesRequest) (response *DescribeAIGWCustomGuardrailBindableResourcesResponse, err error) {
    return c.DescribeAIGWCustomGuardrailBindableResourcesWithContext(context.Background(), request)
}

// DescribeAIGWCustomGuardrailBindableResources
// This API is used to paginate query binding candidates and Route occupancy by a business resource type. When editing a policy, pass PolicyId to exclude its own occupancy. When selecting, check both Supported and Occupied. Currently blocked Dify/Custom Agent and Legacy SSE MCP do not enter the bindable list. Use ResourceId instead of RouteIds when creating a policy.
//
// 
//
// This product is cngw, and its version is 2023-04-18. Configure common parameters and signatures according to TencentCloud API specifications. In API Explorer, select the target environment. The sample request body contains only business parameters, and the Chinese diagnostic sample assumes the common parameter Language=zh-CN. All business fields in the response are located in Response.Result, and Response.RequestId is the TencentCloud API request ID. An HTTP success does not mean Result.Success=true. The sample IDs, domain names, and authentication values are placeholders and must be replaced with actual values.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWCustomGuardrailBindableResourcesWithContext(ctx context.Context, request *DescribeAIGWCustomGuardrailBindableResourcesRequest) (response *DescribeAIGWCustomGuardrailBindableResourcesResponse, err error) {
    if request == nil {
        request = NewDescribeAIGWCustomGuardrailBindableResourcesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeAIGWCustomGuardrailBindableResources")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAIGWCustomGuardrailBindableResources require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAIGWCustomGuardrailBindableResourcesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAIGWCustomGuardrailCapabilitiesRequest() (request *DescribeAIGWCustomGuardrailCapabilitiesRequest) {
    request = &DescribeAIGWCustomGuardrailCapabilitiesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeAIGWCustomGuardrailCapabilities")
    
    
    return
}

func NewDescribeAIGWCustomGuardrailCapabilitiesResponse() (response *DescribeAIGWCustomGuardrailCapabilitiesResponse) {
    response = &DescribeAIGWCustomGuardrailCapabilitiesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAIGWCustomGuardrailCapabilities
// This API is used to query the protocol categories, business resource types, review directions, and limits supported by the current control plane. It validates the gateway version and plugin availability. Limits describe capabilities and are neither fields configurable when creating/modifying policies, nor the real-time status of individual data plane instances.
//
// 
//
// This product is cngw, and its version is 2023-04-18. Configure common parameters and signatures according to TencentCloud API specifications. In API Explorer, select the target environment. The sample request body contains only business parameters, and the Chinese diagnostic sample assumes the common parameter Language=zh-CN. All business fields in the response are located in Response.Result, and Response.RequestId is the TencentCloud API request ID. An HTTP success does not mean Result.Success=true. The sample IDs, domain names, and authentication values are placeholders and must be replaced with actual values.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWCustomGuardrailCapabilities(request *DescribeAIGWCustomGuardrailCapabilitiesRequest) (response *DescribeAIGWCustomGuardrailCapabilitiesResponse, err error) {
    return c.DescribeAIGWCustomGuardrailCapabilitiesWithContext(context.Background(), request)
}

// DescribeAIGWCustomGuardrailCapabilities
// This API is used to query the protocol categories, business resource types, review directions, and limits supported by the current control plane. It validates the gateway version and plugin availability. Limits describe capabilities and are neither fields configurable when creating/modifying policies, nor the real-time status of individual data plane instances.
//
// 
//
// This product is cngw, and its version is 2023-04-18. Configure common parameters and signatures according to TencentCloud API specifications. In API Explorer, select the target environment. The sample request body contains only business parameters, and the Chinese diagnostic sample assumes the common parameter Language=zh-CN. All business fields in the response are located in Response.Result, and Response.RequestId is the TencentCloud API request ID. An HTTP success does not mean Result.Success=true. The sample IDs, domain names, and authentication values are placeholders and must be replaced with actual values.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWCustomGuardrailCapabilitiesWithContext(ctx context.Context, request *DescribeAIGWCustomGuardrailCapabilitiesRequest) (response *DescribeAIGWCustomGuardrailCapabilitiesResponse, err error) {
    if request == nil {
        request = NewDescribeAIGWCustomGuardrailCapabilitiesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeAIGWCustomGuardrailCapabilities")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAIGWCustomGuardrailCapabilities require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAIGWCustomGuardrailCapabilitiesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAIGWCustomGuardrailHitsRequest() (request *DescribeAIGWCustomGuardrailHitsRequest) {
    request = &DescribeAIGWCustomGuardrailHitsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeAIGWCustomGuardrailHits")
    
    
    return
}

func NewDescribeAIGWCustomGuardrailHitsResponse() (response *DescribeAIGWCustomGuardrailHitsResponse) {
    response = &DescribeAIGWCustomGuardrailHitsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAIGWCustomGuardrailHits
// This API is used to query audit records by pagination from the CLS topic corresponding to the gateway RuntimeEventLog. Log delivery must be enabled before calling this API. Records are returned in reverse chronological order. The query time input parameter is in Unix seconds, and the record Timestamp is in Unix milliseconds. Multiple audit records may exist for the same streaming service request. This query does not have the 1000-record truncation limit of the export API. Use Offset/Limit for pagination.
//
// 
//
// This product is cngw, and its version is 2023-04-18. Configure common parameters and signatures according to TencentCloud API specifications. In API Explorer, select the target environment. The sample request body contains only business parameters, and the Chinese diagnostic sample assumes the common parameter Language=zh-CN. All business fields in the response are located in Response.Result, and Response.RequestId is the TencentCloud API request ID. An HTTP success does not mean Result.Success=true. The sample IDs, domain names, and authentication values are placeholders and must be replaced with actual values.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWCustomGuardrailHits(request *DescribeAIGWCustomGuardrailHitsRequest) (response *DescribeAIGWCustomGuardrailHitsResponse, err error) {
    return c.DescribeAIGWCustomGuardrailHitsWithContext(context.Background(), request)
}

// DescribeAIGWCustomGuardrailHits
// This API is used to query audit records by pagination from the CLS topic corresponding to the gateway RuntimeEventLog. Log delivery must be enabled before calling this API. Records are returned in reverse chronological order. The query time input parameter is in Unix seconds, and the record Timestamp is in Unix milliseconds. Multiple audit records may exist for the same streaming service request. This query does not have the 1000-record truncation limit of the export API. Use Offset/Limit for pagination.
//
// 
//
// This product is cngw, and its version is 2023-04-18. Configure common parameters and signatures according to TencentCloud API specifications. In API Explorer, select the target environment. The sample request body contains only business parameters, and the Chinese diagnostic sample assumes the common parameter Language=zh-CN. All business fields in the response are located in Response.Result, and Response.RequestId is the TencentCloud API request ID. An HTTP success does not mean Result.Success=true. The sample IDs, domain names, and authentication values are placeholders and must be replaced with actual values.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWCustomGuardrailHitsWithContext(ctx context.Context, request *DescribeAIGWCustomGuardrailHitsRequest) (response *DescribeAIGWCustomGuardrailHitsResponse, err error) {
    if request == nil {
        request = NewDescribeAIGWCustomGuardrailHitsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeAIGWCustomGuardrailHits")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAIGWCustomGuardrailHits require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAIGWCustomGuardrailHitsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAIGWCustomGuardrailPolicyRequest() (request *DescribeAIGWCustomGuardrailPolicyRequest) {
    request = &DescribeAIGWCustomGuardrailPolicyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeAIGWCustomGuardrailPolicy")
    
    
    return
}

func NewDescribeAIGWCustomGuardrailPolicyResponse() (response *DescribeAIGWCustomGuardrailPolicyResponse) {
    response = &DescribeAIGWCustomGuardrailPolicyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAIGWCustomGuardrailPolicy
// This API is used to query existing policies, desensitized authentication configurations, resource bindings, and configuration synchronization status. Result itself is the policy object, not Result.Policy. The secret key is not returned in plaintext. Omit ApiKey when editing to keep it unchanged.
//
// 
//
// This product is cngw, and its version is 2023-04-18. Configure common parameters and signatures according to TencentCloud API specifications. In API Explorer, select the target environment. The sample request body contains only business parameters, and the Chinese diagnostic sample assumes the common parameter Language=zh-CN. All business fields in the response are located in Response.Result, and Response.RequestId is the TencentCloud API request ID. An HTTP success does not mean Result.Success=true. The sample IDs, domain names, and authentication values are placeholders and must be replaced with actual values.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWCustomGuardrailPolicy(request *DescribeAIGWCustomGuardrailPolicyRequest) (response *DescribeAIGWCustomGuardrailPolicyResponse, err error) {
    return c.DescribeAIGWCustomGuardrailPolicyWithContext(context.Background(), request)
}

// DescribeAIGWCustomGuardrailPolicy
// This API is used to query existing policies, desensitized authentication configurations, resource bindings, and configuration synchronization status. Result itself is the policy object, not Result.Policy. The secret key is not returned in plaintext. Omit ApiKey when editing to keep it unchanged.
//
// 
//
// This product is cngw, and its version is 2023-04-18. Configure common parameters and signatures according to TencentCloud API specifications. In API Explorer, select the target environment. The sample request body contains only business parameters, and the Chinese diagnostic sample assumes the common parameter Language=zh-CN. All business fields in the response are located in Response.Result, and Response.RequestId is the TencentCloud API request ID. An HTTP success does not mean Result.Success=true. The sample IDs, domain names, and authentication values are placeholders and must be replaced with actual values.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWCustomGuardrailPolicyWithContext(ctx context.Context, request *DescribeAIGWCustomGuardrailPolicyRequest) (response *DescribeAIGWCustomGuardrailPolicyResponse, err error) {
    if request == nil {
        request = NewDescribeAIGWCustomGuardrailPolicyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeAIGWCustomGuardrailPolicy")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAIGWCustomGuardrailPolicy require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAIGWCustomGuardrailPolicyResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAIGWCustomGuardrailPolicyListRequest() (request *DescribeAIGWCustomGuardrailPolicyListRequest) {
    request = &DescribeAIGWCustomGuardrailPolicyListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeAIGWCustomGuardrailPolicyList")
    
    
    return
}

func NewDescribeAIGWCustomGuardrailPolicyListResponse() (response *DescribeAIGWCustomGuardrailPolicyListResponse) {
    response = &DescribeAIGWCustomGuardrailPolicyListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAIGWCustomGuardrailPolicyList
// This API is used to query policies by gateway with pagination. Limit is required and ranges from 1 to 100. Offset defaults to 0. Search by name/description and filter by configuration are supported. Multiple values within the same filter item are evaluated with OR, while different filter items are evaluated with AND. Result.DataList is the policy array.
//
// 
//
// This product is cngw, and its version is 2023-04-18. Configure common parameters and signatures according to TencentCloud API specifications. In API Explorer, select the target environment. The sample request body contains only business parameters, and the Chinese diagnostic sample assumes the common parameter Language=zh-CN. All business fields in the response are located in Response.Result, and Response.RequestId is the TencentCloud API request ID. An HTTP success does not mean Result.Success=true. The sample IDs, domain names, and authentication values are placeholders and must be replaced with actual values.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWCustomGuardrailPolicyList(request *DescribeAIGWCustomGuardrailPolicyListRequest) (response *DescribeAIGWCustomGuardrailPolicyListResponse, err error) {
    return c.DescribeAIGWCustomGuardrailPolicyListWithContext(context.Background(), request)
}

// DescribeAIGWCustomGuardrailPolicyList
// This API is used to query policies by gateway with pagination. Limit is required and ranges from 1 to 100. Offset defaults to 0. Search by name/description and filter by configuration are supported. Multiple values within the same filter item are evaluated with OR, while different filter items are evaluated with AND. Result.DataList is the policy array.
//
// 
//
// This product is cngw, and its version is 2023-04-18. Configure common parameters and signatures according to TencentCloud API specifications. In API Explorer, select the target environment. The sample request body contains only business parameters, and the Chinese diagnostic sample assumes the common parameter Language=zh-CN. All business fields in the response are located in Response.Result, and Response.RequestId is the TencentCloud API request ID. An HTTP success does not mean Result.Success=true. The sample IDs, domain names, and authentication values are placeholders and must be replaced with actual values.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWCustomGuardrailPolicyListWithContext(ctx context.Context, request *DescribeAIGWCustomGuardrailPolicyListRequest) (response *DescribeAIGWCustomGuardrailPolicyListResponse, err error) {
    if request == nil {
        request = NewDescribeAIGWCustomGuardrailPolicyListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeAIGWCustomGuardrailPolicyList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAIGWCustomGuardrailPolicyList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAIGWCustomGuardrailPolicyListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAIGWLLMModelAPIIPRestrictionRequest() (request *DescribeAIGWLLMModelAPIIPRestrictionRequest) {
    request = &DescribeAIGWLLMModelAPIIPRestrictionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeAIGWLLMModelAPIIPRestriction")
    
    
    return
}

func NewDescribeAIGWLLMModelAPIIPRestrictionResponse() (response *DescribeAIGWLLMModelAPIIPRestrictionResponse) {
    response = &DescribeAIGWLLMModelAPIIPRestrictionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAIGWLLMModelAPIIPRestriction
// This API is used to query the IP allowlist or blocklist configuration of a specified model API. If configured, it returns the enablement status, list type, and address list.
//
// 
//
// In control plane versions that support empty list responses, if no IP allowlist or blocklist is configured or the gateway does not support this capability, Enable=false and AddressList=[] are returned, and RestrictionType is omitted.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWLLMModelAPIIPRestriction(request *DescribeAIGWLLMModelAPIIPRestrictionRequest) (response *DescribeAIGWLLMModelAPIIPRestrictionResponse, err error) {
    return c.DescribeAIGWLLMModelAPIIPRestrictionWithContext(context.Background(), request)
}

// DescribeAIGWLLMModelAPIIPRestriction
// This API is used to query the IP allowlist or blocklist configuration of a specified model API. If configured, it returns the enablement status, list type, and address list.
//
// 
//
// In control plane versions that support empty list responses, if no IP allowlist or blocklist is configured or the gateway does not support this capability, Enable=false and AddressList=[] are returned, and RestrictionType is omitted.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWLLMModelAPIIPRestrictionWithContext(ctx context.Context, request *DescribeAIGWLLMModelAPIIPRestrictionRequest) (response *DescribeAIGWLLMModelAPIIPRestrictionResponse, err error) {
    if request == nil {
        request = NewDescribeAIGWLLMModelAPIIPRestrictionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeAIGWLLMModelAPIIPRestriction")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAIGWLLMModelAPIIPRestriction require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAIGWLLMModelAPIIPRestrictionResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAIGWLLMModelBillingCatalogsRequest() (request *DescribeAIGWLLMModelBillingCatalogsRequest) {
    request = &DescribeAIGWLLMModelBillingCatalogsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeAIGWLLMModelBillingCatalogs")
    
    
    return
}

func NewDescribeAIGWLLMModelBillingCatalogsResponse() (response *DescribeAIGWLLMModelBillingCatalogsResponse) {
    response = &DescribeAIGWLLMModelBillingCatalogsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAIGWLLMModelBillingCatalogs
// This API is used to query the billing catalog of enabled multimodal models compatible with the current engine, for selecting models, pricing units, and fixed billing items.
//
// error code that may be returned:
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWLLMModelBillingCatalogs(request *DescribeAIGWLLMModelBillingCatalogsRequest) (response *DescribeAIGWLLMModelBillingCatalogsResponse, err error) {
    return c.DescribeAIGWLLMModelBillingCatalogsWithContext(context.Background(), request)
}

// DescribeAIGWLLMModelBillingCatalogs
// This API is used to query the billing catalog of enabled multimodal models compatible with the current engine, for selecting models, pricing units, and fixed billing items.
//
// error code that may be returned:
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWLLMModelBillingCatalogsWithContext(ctx context.Context, request *DescribeAIGWLLMModelBillingCatalogsRequest) (response *DescribeAIGWLLMModelBillingCatalogsResponse, err error) {
    if request == nil {
        request = NewDescribeAIGWLLMModelBillingCatalogsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeAIGWLLMModelBillingCatalogs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAIGWLLMModelBillingCatalogs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAIGWLLMModelBillingCatalogsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAIGWMAGRequest() (request *DescribeAIGWMAGRequest) {
    request = &DescribeAIGWMAGRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeAIGWMAG")
    
    
    return
}

func NewDescribeAIGWMAGResponse() (response *DescribeAIGWMAGResponse) {
    response = &DescribeAIGWMAGResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAIGWMAG
// This API is used to query the details of a model access group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWMAG(request *DescribeAIGWMAGRequest) (response *DescribeAIGWMAGResponse, err error) {
    return c.DescribeAIGWMAGWithContext(context.Background(), request)
}

// DescribeAIGWMAG
// This API is used to query the details of a model access group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWMAGWithContext(ctx context.Context, request *DescribeAIGWMAGRequest) (response *DescribeAIGWMAGResponse, err error) {
    if request == nil {
        request = NewDescribeAIGWMAGRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeAIGWMAG")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAIGWMAG require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAIGWMAGResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAIGWMAGListRequest() (request *DescribeAIGWMAGListRequest) {
    request = &DescribeAIGWMAGListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeAIGWMAGList")
    
    
    return
}

func NewDescribeAIGWMAGListResponse() (response *DescribeAIGWMAGListResponse) {
    response = &DescribeAIGWMAGListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAIGWMAGList
// This API is used to query the list of model access groups.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWMAGList(request *DescribeAIGWMAGListRequest) (response *DescribeAIGWMAGListResponse, err error) {
    return c.DescribeAIGWMAGListWithContext(context.Background(), request)
}

// DescribeAIGWMAGList
// This API is used to query the list of model access groups.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeAIGWMAGListWithContext(ctx context.Context, request *DescribeAIGWMAGListRequest) (response *DescribeAIGWMAGListResponse, err error) {
    if request == nil {
        request = NewDescribeAIGWMAGListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeAIGWMAGList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAIGWMAGList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAIGWMAGListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCNGWServicesWithRoutesRequest() (request *DescribeCNGWServicesWithRoutesRequest) {
    request = &DescribeCNGWServicesWithRoutesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCNGWServicesWithRoutes")
    
    
    return
}

func NewDescribeCNGWServicesWithRoutesResponse() (response *DescribeCNGWServicesWithRoutesResponse) {
    response = &DescribeCNGWServicesWithRoutesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCNGWServicesWithRoutes
// This API is used to query the service and route list of a cloud-native gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_IOERROR = "InternalError.IOError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCNGWServicesWithRoutes(request *DescribeCNGWServicesWithRoutesRequest) (response *DescribeCNGWServicesWithRoutesResponse, err error) {
    return c.DescribeCNGWServicesWithRoutesWithContext(context.Background(), request)
}

// DescribeCNGWServicesWithRoutes
// This API is used to query the service and route list of a cloud-native gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_IOERROR = "InternalError.IOError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCNGWServicesWithRoutesWithContext(ctx context.Context, request *DescribeCNGWServicesWithRoutesRequest) (response *DescribeCNGWServicesWithRoutesResponse, err error) {
    if request == nil {
        request = NewDescribeCNGWServicesWithRoutesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCNGWServicesWithRoutes")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCNGWServicesWithRoutes require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCNGWServicesWithRoutesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayAIQuotaRequest() (request *DescribeCloudNativeAPIGatewayAIQuotaRequest) {
    request = &DescribeCloudNativeAPIGatewayAIQuotaRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayAIQuota")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayAIQuotaResponse() (response *DescribeCloudNativeAPIGatewayAIQuotaResponse) {
    response = &DescribeCloudNativeAPIGatewayAIQuotaResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayAIQuota
// This API is used to query AI gateway quotas.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayAIQuota(request *DescribeCloudNativeAPIGatewayAIQuotaRequest) (response *DescribeCloudNativeAPIGatewayAIQuotaResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayAIQuotaWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayAIQuota
// This API is used to query AI gateway quotas.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayAIQuotaWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayAIQuotaRequest) (response *DescribeCloudNativeAPIGatewayAIQuotaResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayAIQuotaRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayAIQuota")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayAIQuota require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayAIQuotaResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayAIQuotaListRequest() (request *DescribeCloudNativeAPIGatewayAIQuotaListRequest) {
    request = &DescribeCloudNativeAPIGatewayAIQuotaListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayAIQuotaList")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayAIQuotaListResponse() (response *DescribeCloudNativeAPIGatewayAIQuotaListResponse) {
    response = &DescribeCloudNativeAPIGatewayAIQuotaListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayAIQuotaList
// This API is used to query the AI quota configuration list.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayAIQuotaList(request *DescribeCloudNativeAPIGatewayAIQuotaListRequest) (response *DescribeCloudNativeAPIGatewayAIQuotaListResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayAIQuotaListWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayAIQuotaList
// This API is used to query the AI quota configuration list.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayAIQuotaListWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayAIQuotaListRequest) (response *DescribeCloudNativeAPIGatewayAIQuotaListResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayAIQuotaListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayAIQuotaList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayAIQuotaList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayAIQuotaListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayAIServiceSourceListRequest() (request *DescribeCloudNativeAPIGatewayAIServiceSourceListRequest) {
    request = &DescribeCloudNativeAPIGatewayAIServiceSourceListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayAIServiceSourceList")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayAIServiceSourceListResponse() (response *DescribeCloudNativeAPIGatewayAIServiceSourceListResponse) {
    response = &DescribeCloudNativeAPIGatewayAIServiceSourceListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayAIServiceSourceList
// This API is used to query the AI service source of a cloud-native gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayAIServiceSourceList(request *DescribeCloudNativeAPIGatewayAIServiceSourceListRequest) (response *DescribeCloudNativeAPIGatewayAIServiceSourceListResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayAIServiceSourceListWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayAIServiceSourceList
// This API is used to query the AI service source of a cloud-native gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayAIServiceSourceListWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayAIServiceSourceListRequest) (response *DescribeCloudNativeAPIGatewayAIServiceSourceListResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayAIServiceSourceListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayAIServiceSourceList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayAIServiceSourceList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayAIServiceSourceListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayConsumerRequest() (request *DescribeCloudNativeAPIGatewayConsumerRequest) {
    request = &DescribeCloudNativeAPIGatewayConsumerRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayConsumer")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayConsumerResponse() (response *DescribeCloudNativeAPIGatewayConsumerResponse) {
    response = &DescribeCloudNativeAPIGatewayConsumerResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayConsumer
// This API is used to query the details of a cloud-native consumer.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayConsumer(request *DescribeCloudNativeAPIGatewayConsumerRequest) (response *DescribeCloudNativeAPIGatewayConsumerResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayConsumerWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayConsumer
// This API is used to query the details of a cloud-native consumer.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayConsumerWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayConsumerRequest) (response *DescribeCloudNativeAPIGatewayConsumerResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayConsumerRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayConsumer")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayConsumer require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayConsumerResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayConsumerGroupRequest() (request *DescribeCloudNativeAPIGatewayConsumerGroupRequest) {
    request = &DescribeCloudNativeAPIGatewayConsumerGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayConsumerGroup")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayConsumerGroupResponse() (response *DescribeCloudNativeAPIGatewayConsumerGroupResponse) {
    response = &DescribeCloudNativeAPIGatewayConsumerGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayConsumerGroup
// This API is used to query the details of a consumer group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayConsumerGroup(request *DescribeCloudNativeAPIGatewayConsumerGroupRequest) (response *DescribeCloudNativeAPIGatewayConsumerGroupResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayConsumerGroupWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayConsumerGroup
// This API is used to query the details of a consumer group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayConsumerGroupWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayConsumerGroupRequest) (response *DescribeCloudNativeAPIGatewayConsumerGroupResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayConsumerGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayConsumerGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayConsumerGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayConsumerGroupResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayIPRestrictionRequest() (request *DescribeCloudNativeAPIGatewayIPRestrictionRequest) {
    request = &DescribeCloudNativeAPIGatewayIPRestrictionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayIPRestriction")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayIPRestrictionResponse() (response *DescribeCloudNativeAPIGatewayIPRestrictionResponse) {
    response = &DescribeCloudNativeAPIGatewayIPRestrictionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayIPRestriction
// This API is used to query the access control of a cloud-native gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayIPRestriction(request *DescribeCloudNativeAPIGatewayIPRestrictionRequest) (response *DescribeCloudNativeAPIGatewayIPRestrictionResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayIPRestrictionWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayIPRestriction
// This API is used to query the access control of a cloud-native gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayIPRestrictionWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayIPRestrictionRequest) (response *DescribeCloudNativeAPIGatewayIPRestrictionResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayIPRestrictionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayIPRestriction")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayIPRestriction require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayIPRestrictionResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayLLMCacheRequest() (request *DescribeCloudNativeAPIGatewayLLMCacheRequest) {
    request = &DescribeCloudNativeAPIGatewayLLMCacheRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMCache")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayLLMCacheResponse() (response *DescribeCloudNativeAPIGatewayLLMCacheResponse) {
    response = &DescribeCloudNativeAPIGatewayLLMCacheResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayLLMCache
// This API is used to query the cache policy of a model API.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMCache(request *DescribeCloudNativeAPIGatewayLLMCacheRequest) (response *DescribeCloudNativeAPIGatewayLLMCacheResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayLLMCacheWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayLLMCache
// This API is used to query the cache policy of a model API.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMCacheWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayLLMCacheRequest) (response *DescribeCloudNativeAPIGatewayLLMCacheResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayLLMCacheRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMCache")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayLLMCache require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayLLMCacheResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayLLMCacheListRequest() (request *DescribeCloudNativeAPIGatewayLLMCacheListRequest) {
    request = &DescribeCloudNativeAPIGatewayLLMCacheListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMCacheList")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayLLMCacheListResponse() (response *DescribeCloudNativeAPIGatewayLLMCacheListResponse) {
    response = &DescribeCloudNativeAPIGatewayLLMCacheListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayLLMCacheList
// This API is used to query the model API cache policy list by page.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMCacheList(request *DescribeCloudNativeAPIGatewayLLMCacheListRequest) (response *DescribeCloudNativeAPIGatewayLLMCacheListResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayLLMCacheListWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayLLMCacheList
// This API is used to query the model API cache policy list by page.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMCacheListWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayLLMCacheListRequest) (response *DescribeCloudNativeAPIGatewayLLMCacheListResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayLLMCacheListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMCacheList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayLLMCacheList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayLLMCacheListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayLLMCacheOverviewRequest() (request *DescribeCloudNativeAPIGatewayLLMCacheOverviewRequest) {
    request = &DescribeCloudNativeAPIGatewayLLMCacheOverviewRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMCacheOverview")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayLLMCacheOverviewResponse() (response *DescribeCloudNativeAPIGatewayLLMCacheOverviewResponse) {
    response = &DescribeCloudNativeAPIGatewayLLMCacheOverviewResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayLLMCacheOverview
// This API is used to query the summary of cache policy configurations for model APIs.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMCacheOverview(request *DescribeCloudNativeAPIGatewayLLMCacheOverviewRequest) (response *DescribeCloudNativeAPIGatewayLLMCacheOverviewResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayLLMCacheOverviewWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayLLMCacheOverview
// This API is used to query the summary of cache policy configurations for model APIs.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMCacheOverviewWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayLLMCacheOverviewRequest) (response *DescribeCloudNativeAPIGatewayLLMCacheOverviewResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayLLMCacheOverviewRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMCacheOverview")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayLLMCacheOverview require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayLLMCacheOverviewResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayLLMModelAPIRequest() (request *DescribeCloudNativeAPIGatewayLLMModelAPIRequest) {
    request = &DescribeCloudNativeAPIGatewayLLMModelAPIRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMModelAPI")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayLLMModelAPIResponse() (response *DescribeCloudNativeAPIGatewayLLMModelAPIResponse) {
    response = &DescribeCloudNativeAPIGatewayLLMModelAPIResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayLLMModelAPI
// This API is used to query the details of a single LLM model API.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMModelAPI(request *DescribeCloudNativeAPIGatewayLLMModelAPIRequest) (response *DescribeCloudNativeAPIGatewayLLMModelAPIResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayLLMModelAPIWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayLLMModelAPI
// This API is used to query the details of a single LLM model API.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMModelAPIWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayLLMModelAPIRequest) (response *DescribeCloudNativeAPIGatewayLLMModelAPIResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayLLMModelAPIRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMModelAPI")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayLLMModelAPI require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayLLMModelAPIResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayLLMModelAPIsRequest() (request *DescribeCloudNativeAPIGatewayLLMModelAPIsRequest) {
    request = &DescribeCloudNativeAPIGatewayLLMModelAPIsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMModelAPIs")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayLLMModelAPIsResponse() (response *DescribeCloudNativeAPIGatewayLLMModelAPIsResponse) {
    response = &DescribeCloudNativeAPIGatewayLLMModelAPIsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayLLMModelAPIs
// This API is used to query the list of all LLM model APIs under a specified gateway instance. It supports fuzzy search by name keyword, filtering by filter, and paginated queries. For binding scenarios, you can filter the model APIs that can be bound by using the ConsumerGroupId and UseToBind parameters.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMModelAPIs(request *DescribeCloudNativeAPIGatewayLLMModelAPIsRequest) (response *DescribeCloudNativeAPIGatewayLLMModelAPIsResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayLLMModelAPIsWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayLLMModelAPIs
// This API is used to query the list of all LLM model APIs under a specified gateway instance. It supports fuzzy search by name keyword, filtering by filter, and paginated queries. For binding scenarios, you can filter the model APIs that can be bound by using the ConsumerGroupId and UseToBind parameters.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMModelAPIsWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayLLMModelAPIsRequest) (response *DescribeCloudNativeAPIGatewayLLMModelAPIsResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayLLMModelAPIsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMModelAPIs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayLLMModelAPIs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayLLMModelAPIsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayLLMModelPriceListRequest() (request *DescribeCloudNativeAPIGatewayLLMModelPriceListRequest) {
    request = &DescribeCloudNativeAPIGatewayLLMModelPriceListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMModelPriceList")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayLLMModelPriceListResponse() (response *DescribeCloudNativeAPIGatewayLLMModelPriceListResponse) {
    response = &DescribeCloudNativeAPIGatewayLLMModelPriceListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayLLMModelPriceList
// This API is used to query the unit price list of AI Gateway LLM models.
//
// error code that may be returned:
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMModelPriceList(request *DescribeCloudNativeAPIGatewayLLMModelPriceListRequest) (response *DescribeCloudNativeAPIGatewayLLMModelPriceListResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayLLMModelPriceListWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayLLMModelPriceList
// This API is used to query the unit price list of AI Gateway LLM models.
//
// error code that may be returned:
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMModelPriceListWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayLLMModelPriceListRequest) (response *DescribeCloudNativeAPIGatewayLLMModelPriceListResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayLLMModelPriceListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMModelPriceList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayLLMModelPriceList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayLLMModelPriceListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayLLMModelServiceRequest() (request *DescribeCloudNativeAPIGatewayLLMModelServiceRequest) {
    request = &DescribeCloudNativeAPIGatewayLLMModelServiceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMModelService")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayLLMModelServiceResponse() (response *DescribeCloudNativeAPIGatewayLLMModelServiceResponse) {
    response = &DescribeCloudNativeAPIGatewayLLMModelServiceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayLLMModelService
// This API is used to query the details of a single LLM ModelService.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMModelService(request *DescribeCloudNativeAPIGatewayLLMModelServiceRequest) (response *DescribeCloudNativeAPIGatewayLLMModelServiceResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayLLMModelServiceWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayLLMModelService
// This API is used to query the details of a single LLM ModelService.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMModelServiceWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayLLMModelServiceRequest) (response *DescribeCloudNativeAPIGatewayLLMModelServiceResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayLLMModelServiceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMModelService")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayLLMModelService require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayLLMModelServiceResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayLLMModelServicesRequest() (request *DescribeCloudNativeAPIGatewayLLMModelServicesRequest) {
    request = &DescribeCloudNativeAPIGatewayLLMModelServicesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMModelServices")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayLLMModelServicesResponse() (response *DescribeCloudNativeAPIGatewayLLMModelServicesResponse) {
    response = &DescribeCloudNativeAPIGatewayLLMModelServicesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayLLMModelServices
// This API is used to query the list of LLM ModelServices.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMModelServices(request *DescribeCloudNativeAPIGatewayLLMModelServicesRequest) (response *DescribeCloudNativeAPIGatewayLLMModelServicesResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayLLMModelServicesWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayLLMModelServices
// This API is used to query the list of LLM ModelServices.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMModelServicesWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayLLMModelServicesRequest) (response *DescribeCloudNativeAPIGatewayLLMModelServicesResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayLLMModelServicesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMModelServices")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayLLMModelServices require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayLLMModelServicesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayLLMTokenUsageListRequest() (request *DescribeCloudNativeAPIGatewayLLMTokenUsageListRequest) {
    request = &DescribeCloudNativeAPIGatewayLLMTokenUsageListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMTokenUsageList")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayLLMTokenUsageListResponse() (response *DescribeCloudNativeAPIGatewayLLMTokenUsageListResponse) {
    response = &DescribeCloudNativeAPIGatewayLLMTokenUsageListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayLLMTokenUsageList
// This API is used to query AI gateway Token consumption statistics (consumer spending data).
//
// error code that may be returned:
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMTokenUsageList(request *DescribeCloudNativeAPIGatewayLLMTokenUsageListRequest) (response *DescribeCloudNativeAPIGatewayLLMTokenUsageListResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayLLMTokenUsageListWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayLLMTokenUsageList
// This API is used to query AI gateway Token consumption statistics (consumer spending data).
//
// error code that may be returned:
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMTokenUsageListWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayLLMTokenUsageListRequest) (response *DescribeCloudNativeAPIGatewayLLMTokenUsageListResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayLLMTokenUsageListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMTokenUsageList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayLLMTokenUsageList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayLLMTokenUsageListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsRequest() (request *DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsRequest) {
    request = &DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMTokenUsageStatistics")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsResponse() (response *DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsResponse) {
    response = &DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayLLMTokenUsageStatistics
// This API is used to query AI gateway Token consumption statistics, including consumer spending data.
//
// error code that may be returned:
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMTokenUsageStatistics(request *DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsRequest) (response *DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayLLMTokenUsageStatistics
// This API is used to query AI gateway Token consumption statistics, including consumer spending data.
//
// error code that may be returned:
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsRequest) (response *DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayLLMTokenUsageStatistics")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayLLMTokenUsageStatistics require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayMCPRouteListRequest() (request *DescribeCloudNativeAPIGatewayMCPRouteListRequest) {
    request = &DescribeCloudNativeAPIGatewayMCPRouteListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPRouteList")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayMCPRouteListResponse() (response *DescribeCloudNativeAPIGatewayMCPRouteListResponse) {
    response = &DescribeCloudNativeAPIGatewayMCPRouteListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayMCPRouteList
// This API is used to obtain COS-related information before uploading a plugin.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
func (c *Client) DescribeCloudNativeAPIGatewayMCPRouteList(request *DescribeCloudNativeAPIGatewayMCPRouteListRequest) (response *DescribeCloudNativeAPIGatewayMCPRouteListResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayMCPRouteListWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayMCPRouteList
// This API is used to obtain COS-related information before uploading a plugin.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
func (c *Client) DescribeCloudNativeAPIGatewayMCPRouteListWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayMCPRouteListRequest) (response *DescribeCloudNativeAPIGatewayMCPRouteListResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayMCPRouteListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPRouteList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayMCPRouteList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayMCPRouteListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayMCPServerRequest() (request *DescribeCloudNativeAPIGatewayMCPServerRequest) {
    request = &DescribeCloudNativeAPIGatewayMCPServerRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPServer")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayMCPServerResponse() (response *DescribeCloudNativeAPIGatewayMCPServerResponse) {
    response = &DescribeCloudNativeAPIGatewayMCPServerResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayMCPServer
// This API is used to query AI Gateway MCP service information.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayMCPServer(request *DescribeCloudNativeAPIGatewayMCPServerRequest) (response *DescribeCloudNativeAPIGatewayMCPServerResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayMCPServerWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayMCPServer
// This API is used to query AI Gateway MCP service information.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayMCPServerWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayMCPServerRequest) (response *DescribeCloudNativeAPIGatewayMCPServerResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayMCPServerRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPServer")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayMCPServer require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayMCPServerResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayMCPServerACLRequest() (request *DescribeCloudNativeAPIGatewayMCPServerACLRequest) {
    request = &DescribeCloudNativeAPIGatewayMCPServerACLRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPServerACL")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayMCPServerACLResponse() (response *DescribeCloudNativeAPIGatewayMCPServerACLResponse) {
    response = &DescribeCloudNativeAPIGatewayMCPServerACLResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayMCPServerACL
// This API is used to view the MCP Server ACL.
//
// error code that may be returned:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_SECRETIDNOTFOUND = "AuthFailure.SecretIdNotFound"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  DRYRUNOPERATION = "DryRunOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLS = "FailedOperation.Cls"
//  FAILEDOPERATION_CLSCONFIG = "FailedOperation.ClsConfig"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_CLBFAILURE = "InternalError.CLBFailure"
//  INTERNALERROR_CAMNOAUTH = "InternalError.CamNoAuth"
//  INTERNALERROR_CREATEERROR = "InternalError.CreateError"
//  INTERNALERROR_DECODEERROR = "InternalError.DecodeError"
//  INTERNALERROR_EKSFAILURE = "InternalError.EKSFailure"
//  INTERNALERROR_GETCREDENTIAL = "InternalError.GetCredential"
//  INTERNALERROR_GETROLEERROR = "InternalError.GetRoleError"
//  INTERNALERROR_GOVERNANCEFAILURE = "InternalError.GovernanceFailure"
//  INTERNALERROR_HTTPSTATUSCODEERROR = "InternalError.HttpStatusCodeError"
//  INTERNALERROR_IOERROR = "InternalError.IOError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_TKECLUSTERNOTREADY = "InternalError.TKEClusterNotReady"
//  INTERNALERROR_TKEFAILURE = "InternalError.TKEFailure"
//  INTERNALERROR_TAGFAILURE = "InternalError.TagFailure"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INTERNALERROR_UPDATEERROR = "InternalError.UpdateError"
//  INTERNALERROR_VPCFAILURE = "InternalError.VPCFailure"
//  INVALIDFILTER = "InvalidFilter"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_PARSEJSONERROR = "InvalidParameter.ParseJsonError"
//  INVALIDPARAMETERCOMBINATION = "InvalidParameterCombination"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_LBDOMAINS = "LimitExceeded.LBDomains"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_CREATEERROR = "MissingParameter.CreateError"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  MISSINGPARAMETER_UPDATEERROR = "MissingParameter.UpdateError"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  REGIONERROR = "RegionError"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTGROUPS = "ResourceInUse.GatewayServiceExistGroups"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTROUTER = "ResourceInUse.GatewayServiceExistRouter"
//  RESOURCEINUSE_GATEWAYSERVICEGROUPEXISTUPSTREAM = "ResourceInUse.GatewayServiceGroupExistUpstream"
//  RESOURCEINUSE_GATEWAYSERVICESOURCEEXISTSERVICE = "ResourceInUse.GatewayServiceSourceExistService"
//  RESOURCEINUSE_INSTANCESEXISTEDINSERVICE = "ResourceInUse.InstancesExistedInService"
//  RESOURCEINUSE_SERVICESEXISTEDINNAMESPACE = "ResourceInUse.ServicesExistedInNamespace"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONFIGNOTEXIST = "ResourceNotFound.ConfigNotExist"
//  RESOURCENOTFOUND_FORBIDDEN = "ResourceNotFound.Forbidden"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_CLSNOTACTIVATED = "UnauthorizedOperation.ClsNotActivated"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
//  UNSUPPORTEDOPERATION_GOVERNANCENOTSUPPORTVISIBLE = "UnsupportedOperation.GovernanceNotSupportVisible"
func (c *Client) DescribeCloudNativeAPIGatewayMCPServerACL(request *DescribeCloudNativeAPIGatewayMCPServerACLRequest) (response *DescribeCloudNativeAPIGatewayMCPServerACLResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayMCPServerACLWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayMCPServerACL
// This API is used to view the MCP Server ACL.
//
// error code that may be returned:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_SECRETIDNOTFOUND = "AuthFailure.SecretIdNotFound"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  DRYRUNOPERATION = "DryRunOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLS = "FailedOperation.Cls"
//  FAILEDOPERATION_CLSCONFIG = "FailedOperation.ClsConfig"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_CLBFAILURE = "InternalError.CLBFailure"
//  INTERNALERROR_CAMNOAUTH = "InternalError.CamNoAuth"
//  INTERNALERROR_CREATEERROR = "InternalError.CreateError"
//  INTERNALERROR_DECODEERROR = "InternalError.DecodeError"
//  INTERNALERROR_EKSFAILURE = "InternalError.EKSFailure"
//  INTERNALERROR_GETCREDENTIAL = "InternalError.GetCredential"
//  INTERNALERROR_GETROLEERROR = "InternalError.GetRoleError"
//  INTERNALERROR_GOVERNANCEFAILURE = "InternalError.GovernanceFailure"
//  INTERNALERROR_HTTPSTATUSCODEERROR = "InternalError.HttpStatusCodeError"
//  INTERNALERROR_IOERROR = "InternalError.IOError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_TKECLUSTERNOTREADY = "InternalError.TKEClusterNotReady"
//  INTERNALERROR_TKEFAILURE = "InternalError.TKEFailure"
//  INTERNALERROR_TAGFAILURE = "InternalError.TagFailure"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INTERNALERROR_UPDATEERROR = "InternalError.UpdateError"
//  INTERNALERROR_VPCFAILURE = "InternalError.VPCFailure"
//  INVALIDFILTER = "InvalidFilter"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_PARSEJSONERROR = "InvalidParameter.ParseJsonError"
//  INVALIDPARAMETERCOMBINATION = "InvalidParameterCombination"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_LBDOMAINS = "LimitExceeded.LBDomains"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_CREATEERROR = "MissingParameter.CreateError"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  MISSINGPARAMETER_UPDATEERROR = "MissingParameter.UpdateError"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  REGIONERROR = "RegionError"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTGROUPS = "ResourceInUse.GatewayServiceExistGroups"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTROUTER = "ResourceInUse.GatewayServiceExistRouter"
//  RESOURCEINUSE_GATEWAYSERVICEGROUPEXISTUPSTREAM = "ResourceInUse.GatewayServiceGroupExistUpstream"
//  RESOURCEINUSE_GATEWAYSERVICESOURCEEXISTSERVICE = "ResourceInUse.GatewayServiceSourceExistService"
//  RESOURCEINUSE_INSTANCESEXISTEDINSERVICE = "ResourceInUse.InstancesExistedInService"
//  RESOURCEINUSE_SERVICESEXISTEDINNAMESPACE = "ResourceInUse.ServicesExistedInNamespace"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONFIGNOTEXIST = "ResourceNotFound.ConfigNotExist"
//  RESOURCENOTFOUND_FORBIDDEN = "ResourceNotFound.Forbidden"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_CLSNOTACTIVATED = "UnauthorizedOperation.ClsNotActivated"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
//  UNSUPPORTEDOPERATION_GOVERNANCENOTSUPPORTVISIBLE = "UnsupportedOperation.GovernanceNotSupportVisible"
func (c *Client) DescribeCloudNativeAPIGatewayMCPServerACLWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayMCPServerACLRequest) (response *DescribeCloudNativeAPIGatewayMCPServerACLResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayMCPServerACLRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPServerACL")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayMCPServerACL require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayMCPServerACLResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayMCPServerAuthRequest() (request *DescribeCloudNativeAPIGatewayMCPServerAuthRequest) {
    request = &DescribeCloudNativeAPIGatewayMCPServerAuthRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPServerAuth")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayMCPServerAuthResponse() (response *DescribeCloudNativeAPIGatewayMCPServerAuthResponse) {
    response = &DescribeCloudNativeAPIGatewayMCPServerAuthResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayMCPServerAuth
// This API is used to query the authentication configuration of the MCP Server.
//
// error code that may be returned:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_SECRETIDNOTFOUND = "AuthFailure.SecretIdNotFound"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  DRYRUNOPERATION = "DryRunOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLS = "FailedOperation.Cls"
//  FAILEDOPERATION_CLSCONFIG = "FailedOperation.ClsConfig"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_CLBFAILURE = "InternalError.CLBFailure"
//  INTERNALERROR_CAMNOAUTH = "InternalError.CamNoAuth"
//  INTERNALERROR_CREATEERROR = "InternalError.CreateError"
//  INTERNALERROR_DECODEERROR = "InternalError.DecodeError"
//  INTERNALERROR_EKSFAILURE = "InternalError.EKSFailure"
//  INTERNALERROR_GETCREDENTIAL = "InternalError.GetCredential"
//  INTERNALERROR_GETROLEERROR = "InternalError.GetRoleError"
//  INTERNALERROR_GOVERNANCEFAILURE = "InternalError.GovernanceFailure"
//  INTERNALERROR_HTTPSTATUSCODEERROR = "InternalError.HttpStatusCodeError"
//  INTERNALERROR_IOERROR = "InternalError.IOError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_TKECLUSTERNOTREADY = "InternalError.TKEClusterNotReady"
//  INTERNALERROR_TKEFAILURE = "InternalError.TKEFailure"
//  INTERNALERROR_TAGFAILURE = "InternalError.TagFailure"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INTERNALERROR_UPDATEERROR = "InternalError.UpdateError"
//  INTERNALERROR_VPCFAILURE = "InternalError.VPCFailure"
//  INVALIDFILTER = "InvalidFilter"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_PARSEJSONERROR = "InvalidParameter.ParseJsonError"
//  INVALIDPARAMETERCOMBINATION = "InvalidParameterCombination"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_LBDOMAINS = "LimitExceeded.LBDomains"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_CREATEERROR = "MissingParameter.CreateError"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  MISSINGPARAMETER_UPDATEERROR = "MissingParameter.UpdateError"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  REGIONERROR = "RegionError"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTGROUPS = "ResourceInUse.GatewayServiceExistGroups"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTROUTER = "ResourceInUse.GatewayServiceExistRouter"
//  RESOURCEINUSE_GATEWAYSERVICEGROUPEXISTUPSTREAM = "ResourceInUse.GatewayServiceGroupExistUpstream"
//  RESOURCEINUSE_GATEWAYSERVICESOURCEEXISTSERVICE = "ResourceInUse.GatewayServiceSourceExistService"
//  RESOURCEINUSE_INSTANCESEXISTEDINSERVICE = "ResourceInUse.InstancesExistedInService"
//  RESOURCEINUSE_SERVICESEXISTEDINNAMESPACE = "ResourceInUse.ServicesExistedInNamespace"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONFIGNOTEXIST = "ResourceNotFound.ConfigNotExist"
//  RESOURCENOTFOUND_FORBIDDEN = "ResourceNotFound.Forbidden"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_CLSNOTACTIVATED = "UnauthorizedOperation.ClsNotActivated"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
//  UNSUPPORTEDOPERATION_GOVERNANCENOTSUPPORTVISIBLE = "UnsupportedOperation.GovernanceNotSupportVisible"
func (c *Client) DescribeCloudNativeAPIGatewayMCPServerAuth(request *DescribeCloudNativeAPIGatewayMCPServerAuthRequest) (response *DescribeCloudNativeAPIGatewayMCPServerAuthResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayMCPServerAuthWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayMCPServerAuth
// This API is used to query the authentication configuration of the MCP Server.
//
// error code that may be returned:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_SECRETIDNOTFOUND = "AuthFailure.SecretIdNotFound"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  DRYRUNOPERATION = "DryRunOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLS = "FailedOperation.Cls"
//  FAILEDOPERATION_CLSCONFIG = "FailedOperation.ClsConfig"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_CLBFAILURE = "InternalError.CLBFailure"
//  INTERNALERROR_CAMNOAUTH = "InternalError.CamNoAuth"
//  INTERNALERROR_CREATEERROR = "InternalError.CreateError"
//  INTERNALERROR_DECODEERROR = "InternalError.DecodeError"
//  INTERNALERROR_EKSFAILURE = "InternalError.EKSFailure"
//  INTERNALERROR_GETCREDENTIAL = "InternalError.GetCredential"
//  INTERNALERROR_GETROLEERROR = "InternalError.GetRoleError"
//  INTERNALERROR_GOVERNANCEFAILURE = "InternalError.GovernanceFailure"
//  INTERNALERROR_HTTPSTATUSCODEERROR = "InternalError.HttpStatusCodeError"
//  INTERNALERROR_IOERROR = "InternalError.IOError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_TKECLUSTERNOTREADY = "InternalError.TKEClusterNotReady"
//  INTERNALERROR_TKEFAILURE = "InternalError.TKEFailure"
//  INTERNALERROR_TAGFAILURE = "InternalError.TagFailure"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INTERNALERROR_UPDATEERROR = "InternalError.UpdateError"
//  INTERNALERROR_VPCFAILURE = "InternalError.VPCFailure"
//  INVALIDFILTER = "InvalidFilter"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_PARSEJSONERROR = "InvalidParameter.ParseJsonError"
//  INVALIDPARAMETERCOMBINATION = "InvalidParameterCombination"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_LBDOMAINS = "LimitExceeded.LBDomains"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_CREATEERROR = "MissingParameter.CreateError"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  MISSINGPARAMETER_UPDATEERROR = "MissingParameter.UpdateError"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  REGIONERROR = "RegionError"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTGROUPS = "ResourceInUse.GatewayServiceExistGroups"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTROUTER = "ResourceInUse.GatewayServiceExistRouter"
//  RESOURCEINUSE_GATEWAYSERVICEGROUPEXISTUPSTREAM = "ResourceInUse.GatewayServiceGroupExistUpstream"
//  RESOURCEINUSE_GATEWAYSERVICESOURCEEXISTSERVICE = "ResourceInUse.GatewayServiceSourceExistService"
//  RESOURCEINUSE_INSTANCESEXISTEDINSERVICE = "ResourceInUse.InstancesExistedInService"
//  RESOURCEINUSE_SERVICESEXISTEDINNAMESPACE = "ResourceInUse.ServicesExistedInNamespace"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONFIGNOTEXIST = "ResourceNotFound.ConfigNotExist"
//  RESOURCENOTFOUND_FORBIDDEN = "ResourceNotFound.Forbidden"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_CLSNOTACTIVATED = "UnauthorizedOperation.ClsNotActivated"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
//  UNSUPPORTEDOPERATION_GOVERNANCENOTSUPPORTVISIBLE = "UnsupportedOperation.GovernanceNotSupportVisible"
func (c *Client) DescribeCloudNativeAPIGatewayMCPServerAuthWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayMCPServerAuthRequest) (response *DescribeCloudNativeAPIGatewayMCPServerAuthResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayMCPServerAuthRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPServerAuth")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayMCPServerAuth require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayMCPServerAuthResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayMCPServerListRequest() (request *DescribeCloudNativeAPIGatewayMCPServerListRequest) {
    request = &DescribeCloudNativeAPIGatewayMCPServerListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPServerList")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayMCPServerListResponse() (response *DescribeCloudNativeAPIGatewayMCPServerListResponse) {
    response = &DescribeCloudNativeAPIGatewayMCPServerListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayMCPServerList
// This API is used to query the MCP service list in AI Gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayMCPServerList(request *DescribeCloudNativeAPIGatewayMCPServerListRequest) (response *DescribeCloudNativeAPIGatewayMCPServerListResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayMCPServerListWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayMCPServerList
// This API is used to query the MCP service list in AI Gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayMCPServerListWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayMCPServerListRequest) (response *DescribeCloudNativeAPIGatewayMCPServerListResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayMCPServerListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPServerList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayMCPServerList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayMCPServerListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayMCPToolRequest() (request *DescribeCloudNativeAPIGatewayMCPToolRequest) {
    request = &DescribeCloudNativeAPIGatewayMCPToolRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPTool")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayMCPToolResponse() (response *DescribeCloudNativeAPIGatewayMCPToolResponse) {
    response = &DescribeCloudNativeAPIGatewayMCPToolResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayMCPTool
// This API is used to view an AI Gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayMCPTool(request *DescribeCloudNativeAPIGatewayMCPToolRequest) (response *DescribeCloudNativeAPIGatewayMCPToolResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayMCPToolWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayMCPTool
// This API is used to view an AI Gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayMCPToolWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayMCPToolRequest) (response *DescribeCloudNativeAPIGatewayMCPToolResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayMCPToolRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPTool")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayMCPTool require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayMCPToolResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayMCPToolACLListRequest() (request *DescribeCloudNativeAPIGatewayMCPToolACLListRequest) {
    request = &DescribeCloudNativeAPIGatewayMCPToolACLListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPToolACLList")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayMCPToolACLListResponse() (response *DescribeCloudNativeAPIGatewayMCPToolACLListResponse) {
    response = &DescribeCloudNativeAPIGatewayMCPToolACLListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayMCPToolACLList
// This API is used to query the ACL status overview of all tools under a cloud-native gateway MCP Server (including the Server ACLType echo).
//
// error code that may be returned:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_SECRETIDNOTFOUND = "AuthFailure.SecretIdNotFound"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  DRYRUNOPERATION = "DryRunOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLS = "FailedOperation.Cls"
//  FAILEDOPERATION_CLSCONFIG = "FailedOperation.ClsConfig"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_CLBFAILURE = "InternalError.CLBFailure"
//  INTERNALERROR_CAMNOAUTH = "InternalError.CamNoAuth"
//  INTERNALERROR_CREATEERROR = "InternalError.CreateError"
//  INTERNALERROR_DECODEERROR = "InternalError.DecodeError"
//  INTERNALERROR_EKSFAILURE = "InternalError.EKSFailure"
//  INTERNALERROR_GETCREDENTIAL = "InternalError.GetCredential"
//  INTERNALERROR_GETROLEERROR = "InternalError.GetRoleError"
//  INTERNALERROR_GOVERNANCEFAILURE = "InternalError.GovernanceFailure"
//  INTERNALERROR_HTTPSTATUSCODEERROR = "InternalError.HttpStatusCodeError"
//  INTERNALERROR_IOERROR = "InternalError.IOError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_TKECLUSTERNOTREADY = "InternalError.TKEClusterNotReady"
//  INTERNALERROR_TKEFAILURE = "InternalError.TKEFailure"
//  INTERNALERROR_TAGFAILURE = "InternalError.TagFailure"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INTERNALERROR_UPDATEERROR = "InternalError.UpdateError"
//  INTERNALERROR_VPCFAILURE = "InternalError.VPCFailure"
//  INVALIDFILTER = "InvalidFilter"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_PARSEJSONERROR = "InvalidParameter.ParseJsonError"
//  INVALIDPARAMETERCOMBINATION = "InvalidParameterCombination"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_LBDOMAINS = "LimitExceeded.LBDomains"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_CREATEERROR = "MissingParameter.CreateError"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  MISSINGPARAMETER_UPDATEERROR = "MissingParameter.UpdateError"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  REGIONERROR = "RegionError"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTGROUPS = "ResourceInUse.GatewayServiceExistGroups"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTROUTER = "ResourceInUse.GatewayServiceExistRouter"
//  RESOURCEINUSE_GATEWAYSERVICEGROUPEXISTUPSTREAM = "ResourceInUse.GatewayServiceGroupExistUpstream"
//  RESOURCEINUSE_GATEWAYSERVICESOURCEEXISTSERVICE = "ResourceInUse.GatewayServiceSourceExistService"
//  RESOURCEINUSE_INSTANCESEXISTEDINSERVICE = "ResourceInUse.InstancesExistedInService"
//  RESOURCEINUSE_SERVICESEXISTEDINNAMESPACE = "ResourceInUse.ServicesExistedInNamespace"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONFIGNOTEXIST = "ResourceNotFound.ConfigNotExist"
//  RESOURCENOTFOUND_FORBIDDEN = "ResourceNotFound.Forbidden"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_CLSNOTACTIVATED = "UnauthorizedOperation.ClsNotActivated"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
//  UNSUPPORTEDOPERATION_GOVERNANCENOTSUPPORTVISIBLE = "UnsupportedOperation.GovernanceNotSupportVisible"
func (c *Client) DescribeCloudNativeAPIGatewayMCPToolACLList(request *DescribeCloudNativeAPIGatewayMCPToolACLListRequest) (response *DescribeCloudNativeAPIGatewayMCPToolACLListResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayMCPToolACLListWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayMCPToolACLList
// This API is used to query the ACL status overview of all tools under a cloud-native gateway MCP Server (including the Server ACLType echo).
//
// error code that may be returned:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_SECRETIDNOTFOUND = "AuthFailure.SecretIdNotFound"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  DRYRUNOPERATION = "DryRunOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLS = "FailedOperation.Cls"
//  FAILEDOPERATION_CLSCONFIG = "FailedOperation.ClsConfig"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_CLBFAILURE = "InternalError.CLBFailure"
//  INTERNALERROR_CAMNOAUTH = "InternalError.CamNoAuth"
//  INTERNALERROR_CREATEERROR = "InternalError.CreateError"
//  INTERNALERROR_DECODEERROR = "InternalError.DecodeError"
//  INTERNALERROR_EKSFAILURE = "InternalError.EKSFailure"
//  INTERNALERROR_GETCREDENTIAL = "InternalError.GetCredential"
//  INTERNALERROR_GETROLEERROR = "InternalError.GetRoleError"
//  INTERNALERROR_GOVERNANCEFAILURE = "InternalError.GovernanceFailure"
//  INTERNALERROR_HTTPSTATUSCODEERROR = "InternalError.HttpStatusCodeError"
//  INTERNALERROR_IOERROR = "InternalError.IOError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_TKECLUSTERNOTREADY = "InternalError.TKEClusterNotReady"
//  INTERNALERROR_TKEFAILURE = "InternalError.TKEFailure"
//  INTERNALERROR_TAGFAILURE = "InternalError.TagFailure"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INTERNALERROR_UPDATEERROR = "InternalError.UpdateError"
//  INTERNALERROR_VPCFAILURE = "InternalError.VPCFailure"
//  INVALIDFILTER = "InvalidFilter"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_PARSEJSONERROR = "InvalidParameter.ParseJsonError"
//  INVALIDPARAMETERCOMBINATION = "InvalidParameterCombination"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_LBDOMAINS = "LimitExceeded.LBDomains"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_CREATEERROR = "MissingParameter.CreateError"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  MISSINGPARAMETER_UPDATEERROR = "MissingParameter.UpdateError"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  REGIONERROR = "RegionError"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTGROUPS = "ResourceInUse.GatewayServiceExistGroups"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTROUTER = "ResourceInUse.GatewayServiceExistRouter"
//  RESOURCEINUSE_GATEWAYSERVICEGROUPEXISTUPSTREAM = "ResourceInUse.GatewayServiceGroupExistUpstream"
//  RESOURCEINUSE_GATEWAYSERVICESOURCEEXISTSERVICE = "ResourceInUse.GatewayServiceSourceExistService"
//  RESOURCEINUSE_INSTANCESEXISTEDINSERVICE = "ResourceInUse.InstancesExistedInService"
//  RESOURCEINUSE_SERVICESEXISTEDINNAMESPACE = "ResourceInUse.ServicesExistedInNamespace"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONFIGNOTEXIST = "ResourceNotFound.ConfigNotExist"
//  RESOURCENOTFOUND_FORBIDDEN = "ResourceNotFound.Forbidden"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_CLSNOTACTIVATED = "UnauthorizedOperation.ClsNotActivated"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
//  UNSUPPORTEDOPERATION_GOVERNANCENOTSUPPORTVISIBLE = "UnsupportedOperation.GovernanceNotSupportVisible"
func (c *Client) DescribeCloudNativeAPIGatewayMCPToolACLListWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayMCPToolACLListRequest) (response *DescribeCloudNativeAPIGatewayMCPToolACLListResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayMCPToolACLListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPToolACLList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayMCPToolACLList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayMCPToolACLListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayMCPToolImportTaskRequest() (request *DescribeCloudNativeAPIGatewayMCPToolImportTaskRequest) {
    request = &DescribeCloudNativeAPIGatewayMCPToolImportTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPToolImportTask")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayMCPToolImportTaskResponse() (response *DescribeCloudNativeAPIGatewayMCPToolImportTaskResponse) {
    response = &DescribeCloudNativeAPIGatewayMCPToolImportTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayMCPToolImportTask
// This API is used to query the progress of a batch import task for MCP Tools.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayMCPToolImportTask(request *DescribeCloudNativeAPIGatewayMCPToolImportTaskRequest) (response *DescribeCloudNativeAPIGatewayMCPToolImportTaskResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayMCPToolImportTaskWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayMCPToolImportTask
// This API is used to query the progress of a batch import task for MCP Tools.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayMCPToolImportTaskWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayMCPToolImportTaskRequest) (response *DescribeCloudNativeAPIGatewayMCPToolImportTaskResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayMCPToolImportTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPToolImportTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayMCPToolImportTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayMCPToolImportTaskResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayMCPToolListRequest() (request *DescribeCloudNativeAPIGatewayMCPToolListRequest) {
    request = &DescribeCloudNativeAPIGatewayMCPToolListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPToolList")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayMCPToolListResponse() (response *DescribeCloudNativeAPIGatewayMCPToolListResponse) {
    response = &DescribeCloudNativeAPIGatewayMCPToolListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayMCPToolList
// This API is used to query the list of AI Gateway MCP Tools.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayMCPToolList(request *DescribeCloudNativeAPIGatewayMCPToolListRequest) (response *DescribeCloudNativeAPIGatewayMCPToolListResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayMCPToolListWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayMCPToolList
// This API is used to query the list of AI Gateway MCP Tools.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayMCPToolListWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayMCPToolListRequest) (response *DescribeCloudNativeAPIGatewayMCPToolListResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayMCPToolListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPToolList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayMCPToolList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayMCPToolListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayMCPToolVersionRequest() (request *DescribeCloudNativeAPIGatewayMCPToolVersionRequest) {
    request = &DescribeCloudNativeAPIGatewayMCPToolVersionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPToolVersion")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayMCPToolVersionResponse() (response *DescribeCloudNativeAPIGatewayMCPToolVersionResponse) {
    response = &DescribeCloudNativeAPIGatewayMCPToolVersionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayMCPToolVersion
// This API is used to modify a cloud-native intelligent gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayMCPToolVersion(request *DescribeCloudNativeAPIGatewayMCPToolVersionRequest) (response *DescribeCloudNativeAPIGatewayMCPToolVersionResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayMCPToolVersionWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayMCPToolVersion
// This API is used to modify a cloud-native intelligent gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayMCPToolVersionWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayMCPToolVersionRequest) (response *DescribeCloudNativeAPIGatewayMCPToolVersionResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayMCPToolVersionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPToolVersion")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayMCPToolVersion require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayMCPToolVersionResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayMCPToolVersionListRequest() (request *DescribeCloudNativeAPIGatewayMCPToolVersionListRequest) {
    request = &DescribeCloudNativeAPIGatewayMCPToolVersionListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPToolVersionList")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayMCPToolVersionListResponse() (response *DescribeCloudNativeAPIGatewayMCPToolVersionListResponse) {
    response = &DescribeCloudNativeAPIGatewayMCPToolVersionListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayMCPToolVersionList
// This API is used to modify a cloud-native intelligent gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayMCPToolVersionList(request *DescribeCloudNativeAPIGatewayMCPToolVersionListRequest) (response *DescribeCloudNativeAPIGatewayMCPToolVersionListResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayMCPToolVersionListWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayMCPToolVersionList
// This API is used to modify a cloud-native intelligent gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayMCPToolVersionListWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayMCPToolVersionListRequest) (response *DescribeCloudNativeAPIGatewayMCPToolVersionListResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayMCPToolVersionListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPToolVersionList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayMCPToolVersionList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayMCPToolVersionListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewayMCPToolsFromFileRequest() (request *DescribeCloudNativeAPIGatewayMCPToolsFromFileRequest) {
    request = &DescribeCloudNativeAPIGatewayMCPToolsFromFileRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPToolsFromFile")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewayMCPToolsFromFileResponse() (response *DescribeCloudNativeAPIGatewayMCPToolsFromFileResponse) {
    response = &DescribeCloudNativeAPIGatewayMCPToolsFromFileResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewayMCPToolsFromFile
// This API is used to parse importable MCP tools from an OpenAPI file.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayMCPToolsFromFile(request *DescribeCloudNativeAPIGatewayMCPToolsFromFileRequest) (response *DescribeCloudNativeAPIGatewayMCPToolsFromFileResponse, err error) {
    return c.DescribeCloudNativeAPIGatewayMCPToolsFromFileWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewayMCPToolsFromFile
// This API is used to parse importable MCP tools from an OpenAPI file.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewayMCPToolsFromFileWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewayMCPToolsFromFileRequest) (response *DescribeCloudNativeAPIGatewayMCPToolsFromFileResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewayMCPToolsFromFileRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewayMCPToolsFromFile")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewayMCPToolsFromFile require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewayMCPToolsFromFileResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewaySecretKeyRequest() (request *DescribeCloudNativeAPIGatewaySecretKeyRequest) {
    request = &DescribeCloudNativeAPIGatewaySecretKeyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewaySecretKey")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewaySecretKeyResponse() (response *DescribeCloudNativeAPIGatewaySecretKeyResponse) {
    response = &DescribeCloudNativeAPIGatewaySecretKeyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewaySecretKey
// This API is used to query key details. The SecretValue field is masked.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewaySecretKey(request *DescribeCloudNativeAPIGatewaySecretKeyRequest) (response *DescribeCloudNativeAPIGatewaySecretKeyResponse, err error) {
    return c.DescribeCloudNativeAPIGatewaySecretKeyWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewaySecretKey
// This API is used to query key details. The SecretValue field is masked.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewaySecretKeyWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewaySecretKeyRequest) (response *DescribeCloudNativeAPIGatewaySecretKeyResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewaySecretKeyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewaySecretKey")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewaySecretKey require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewaySecretKeyResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewaySecretKeyListRequest() (request *DescribeCloudNativeAPIGatewaySecretKeyListRequest) {
    request = &DescribeCloudNativeAPIGatewaySecretKeyListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewaySecretKeyList")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewaySecretKeyListResponse() (response *DescribeCloudNativeAPIGatewaySecretKeyListResponse) {
    response = &DescribeCloudNativeAPIGatewaySecretKeyListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewaySecretKeyList
// This API is used to query the key list.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewaySecretKeyList(request *DescribeCloudNativeAPIGatewaySecretKeyListRequest) (response *DescribeCloudNativeAPIGatewaySecretKeyListResponse, err error) {
    return c.DescribeCloudNativeAPIGatewaySecretKeyListWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewaySecretKeyList
// This API is used to query the key list.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewaySecretKeyListWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewaySecretKeyListRequest) (response *DescribeCloudNativeAPIGatewaySecretKeyListResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewaySecretKeyListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewaySecretKeyList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewaySecretKeyList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewaySecretKeyListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudNativeAPIGatewaySecretKeyValueRequest() (request *DescribeCloudNativeAPIGatewaySecretKeyValueRequest) {
    request = &DescribeCloudNativeAPIGatewaySecretKeyValueRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "DescribeCloudNativeAPIGatewaySecretKeyValue")
    
    
    return
}

func NewDescribeCloudNativeAPIGatewaySecretKeyValueResponse() (response *DescribeCloudNativeAPIGatewaySecretKeyValueResponse) {
    response = &DescribeCloudNativeAPIGatewaySecretKeyValueResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudNativeAPIGatewaySecretKeyValue
// This API is used to query the plaintext value of a key. The plaintext value of a KMS key cannot be obtained.
//
// [Consumer API Key Validity v1.0.7] The plaintext of a consumer ApiKey can be read only once: in this release, a newly created private System/AutoWithConsumer (including batch System) can be atomically consumed once by an authorized user. Custom, KMS, pre-upgrade existing keys, Public/SourceDeleted replicas, or keys that have already been displayed are rejected. If decryption fails, the Key is not consumed. If the response is lost, the opportunity is not restored. The response is still Result:string. Persistence, logging, and automatic retries are prohibited. Other types follow the original contract.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewaySecretKeyValue(request *DescribeCloudNativeAPIGatewaySecretKeyValueRequest) (response *DescribeCloudNativeAPIGatewaySecretKeyValueResponse, err error) {
    return c.DescribeCloudNativeAPIGatewaySecretKeyValueWithContext(context.Background(), request)
}

// DescribeCloudNativeAPIGatewaySecretKeyValue
// This API is used to query the plaintext value of a key. The plaintext value of a KMS key cannot be obtained.
//
// [Consumer API Key Validity v1.0.7] The plaintext of a consumer ApiKey can be read only once: in this release, a newly created private System/AutoWithConsumer (including batch System) can be atomically consumed once by an authorized user. Custom, KMS, pre-upgrade existing keys, Public/SourceDeleted replicas, or keys that have already been displayed are rejected. If decryption fails, the Key is not consumed. If the response is lost, the opportunity is not restored. The response is still Result:string. Persistence, logging, and automatic retries are prohibited. Other types follow the original contract.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeCloudNativeAPIGatewaySecretKeyValueWithContext(ctx context.Context, request *DescribeCloudNativeAPIGatewaySecretKeyValueRequest) (response *DescribeCloudNativeAPIGatewaySecretKeyValueResponse, err error) {
    if request == nil {
        request = NewDescribeCloudNativeAPIGatewaySecretKeyValueRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "DescribeCloudNativeAPIGatewaySecretKeyValue")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudNativeAPIGatewaySecretKeyValue require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudNativeAPIGatewaySecretKeyValueResponse()
    err = c.Send(request, response)
    return
}

func NewExportAIGWCustomGuardrailHitsRequest() (request *ExportAIGWCustomGuardrailHitsRequest) {
    request = &ExportAIGWCustomGuardrailHitsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ExportAIGWCustomGuardrailHits")
    
    
    return
}

func NewExportAIGWCustomGuardrailHitsResponse() (response *ExportAIGWCustomGuardrailHitsResponse) {
    response = &ExportAIGWCustomGuardrailHitsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ExportAIGWCustomGuardrailHits
// This API is used to synchronously export audit records from the CLS topic corresponding to RuntimeEventLog. Log delivery must be enabled first. A single export can return up to 1000 records. You can choose csv (default) or json. Result.Content is the Base64-encoded file content, not a download link. When Truncated=true, more records may exist. Narrow the time range and export them separately.
//
// 
//
// This product is cngw, and its version is 2023-04-18. Configure common parameters and signatures according to TencentCloud API specifications. In API Explorer, select the target environment. The sample request body contains only business parameters, and the Chinese diagnostic sample assumes the common parameter Language=zh-CN. All business fields in the response are located in Response.Result, and Response.RequestId is the TencentCloud API request ID. An HTTP success does not mean Result.Success=true. The sample IDs, domain names, and authentication values are placeholders and must be replaced with actual values.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ExportAIGWCustomGuardrailHits(request *ExportAIGWCustomGuardrailHitsRequest) (response *ExportAIGWCustomGuardrailHitsResponse, err error) {
    return c.ExportAIGWCustomGuardrailHitsWithContext(context.Background(), request)
}

// ExportAIGWCustomGuardrailHits
// This API is used to synchronously export audit records from the CLS topic corresponding to RuntimeEventLog. Log delivery must be enabled first. A single export can return up to 1000 records. You can choose csv (default) or json. Result.Content is the Base64-encoded file content, not a download link. When Truncated=true, more records may exist. Narrow the time range and export them separately.
//
// 
//
// This product is cngw, and its version is 2023-04-18. Configure common parameters and signatures according to TencentCloud API specifications. In API Explorer, select the target environment. The sample request body contains only business parameters, and the Chinese diagnostic sample assumes the common parameter Language=zh-CN. All business fields in the response are located in Response.Result, and Response.RequestId is the TencentCloud API request ID. An HTTP success does not mean Result.Success=true. The sample IDs, domain names, and authentication values are placeholders and must be replaced with actual values.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ExportAIGWCustomGuardrailHitsWithContext(ctx context.Context, request *ExportAIGWCustomGuardrailHitsRequest) (response *ExportAIGWCustomGuardrailHitsResponse, err error) {
    if request == nil {
        request = NewExportAIGWCustomGuardrailHitsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ExportAIGWCustomGuardrailHits")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ExportAIGWCustomGuardrailHits require credential")
    }

    request.SetContext(ctx)
    
    response = NewExportAIGWCustomGuardrailHitsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyAIGWCustomGuardrailPolicyRequest() (request *ModifyAIGWCustomGuardrailPolicyRequest) {
    request = &ModifyAIGWCustomGuardrailPolicyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyAIGWCustomGuardrailPolicy")
    
    
    return
}

func NewModifyAIGWCustomGuardrailPolicyResponse() (response *ModifyAIGWCustomGuardrailPolicyResponse) {
    response = &ModifyAIGWCustomGuardrailPolicyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyAIGWCustomGuardrailPolicy
// This API is used to modify a custom security service policy. It supports direction-based review, external authentication, review windows, and priorities. Starting from version 3.9.9, a maximum of 50 policies can be bound to each capability of each resource in total. PII is counted separately for logs and forwarding. Repeated binding of the same resource and policy does not occupy additional quota. If the limit is exceeded, LimitExceeded.LimitExceeded is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCEINUSE_CUSTOMGUARDRAILGLOBAL = "ResourceInUse.CustomGuardrailGlobal"
//  RESOURCEINUSE_CUSTOMGUARDRAILROUTE = "ResourceInUse.CustomGuardrailRoute"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyAIGWCustomGuardrailPolicy(request *ModifyAIGWCustomGuardrailPolicyRequest) (response *ModifyAIGWCustomGuardrailPolicyResponse, err error) {
    return c.ModifyAIGWCustomGuardrailPolicyWithContext(context.Background(), request)
}

// ModifyAIGWCustomGuardrailPolicy
// This API is used to modify a custom security service policy. It supports direction-based review, external authentication, review windows, and priorities. Starting from version 3.9.9, a maximum of 50 policies can be bound to each capability of each resource in total. PII is counted separately for logs and forwarding. Repeated binding of the same resource and policy does not occupy additional quota. If the limit is exceeded, LimitExceeded.LimitExceeded is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCEINUSE_CUSTOMGUARDRAILGLOBAL = "ResourceInUse.CustomGuardrailGlobal"
//  RESOURCEINUSE_CUSTOMGUARDRAILROUTE = "ResourceInUse.CustomGuardrailRoute"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyAIGWCustomGuardrailPolicyWithContext(ctx context.Context, request *ModifyAIGWCustomGuardrailPolicyRequest) (response *ModifyAIGWCustomGuardrailPolicyResponse, err error) {
    if request == nil {
        request = NewModifyAIGWCustomGuardrailPolicyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyAIGWCustomGuardrailPolicy")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyAIGWCustomGuardrailPolicy require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyAIGWCustomGuardrailPolicyResponse()
    err = c.Send(request, response)
    return
}

func NewModifyAIGWLLMModelAPIIPRestrictionRequest() (request *ModifyAIGWLLMModelAPIIPRestrictionRequest) {
    request = &ModifyAIGWLLMModelAPIIPRestrictionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyAIGWLLMModelAPIIPRestriction")
    
    
    return
}

func NewModifyAIGWLLMModelAPIIPRestrictionResponse() (response *ModifyAIGWLLMModelAPIIPRestrictionResponse) {
    response = &ModifyAIGWLLMModelAPIIPRestrictionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyAIGWLLMModelAPIIPRestriction
// This API is used to enable, update, or disable an IP allowlist or blocklist for a specified model API. When enabling, you must provide the list type and IP address list. Each request overwrites the original configuration.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyAIGWLLMModelAPIIPRestriction(request *ModifyAIGWLLMModelAPIIPRestrictionRequest) (response *ModifyAIGWLLMModelAPIIPRestrictionResponse, err error) {
    return c.ModifyAIGWLLMModelAPIIPRestrictionWithContext(context.Background(), request)
}

// ModifyAIGWLLMModelAPIIPRestriction
// This API is used to enable, update, or disable an IP allowlist or blocklist for a specified model API. When enabling, you must provide the list type and IP address list. Each request overwrites the original configuration.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyAIGWLLMModelAPIIPRestrictionWithContext(ctx context.Context, request *ModifyAIGWLLMModelAPIIPRestrictionRequest) (response *ModifyAIGWLLMModelAPIIPRestrictionResponse, err error) {
    if request == nil {
        request = NewModifyAIGWLLMModelAPIIPRestrictionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyAIGWLLMModelAPIIPRestriction")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyAIGWLLMModelAPIIPRestriction require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyAIGWLLMModelAPIIPRestrictionResponse()
    err = c.Send(request, response)
    return
}

func NewModifyAIGWMAGRequest() (request *ModifyAIGWMAGRequest) {
    request = &ModifyAIGWMAGRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyAIGWMAG")
    
    
    return
}

func NewModifyAIGWMAGResponse() (response *ModifyAIGWMAGResponse) {
    response = &ModifyAIGWMAGResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyAIGWMAG
// This API is used to modify an AI gateway model access group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyAIGWMAG(request *ModifyAIGWMAGRequest) (response *ModifyAIGWMAGResponse, err error) {
    return c.ModifyAIGWMAGWithContext(context.Background(), request)
}

// ModifyAIGWMAG
// This API is used to modify an AI gateway model access group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyAIGWMAGWithContext(ctx context.Context, request *ModifyAIGWMAGRequest) (response *ModifyAIGWMAGResponse, err error) {
    if request == nil {
        request = NewModifyAIGWMAGRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyAIGWMAG")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyAIGWMAG require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyAIGWMAGResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCloudNativeAPIGatewayAIQuotaRequest() (request *ModifyCloudNativeAPIGatewayAIQuotaRequest) {
    request = &ModifyCloudNativeAPIGatewayAIQuotaRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyCloudNativeAPIGatewayAIQuota")
    
    
    return
}

func NewModifyCloudNativeAPIGatewayAIQuotaResponse() (response *ModifyCloudNativeAPIGatewayAIQuotaResponse) {
    response = &ModifyCloudNativeAPIGatewayAIQuotaResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCloudNativeAPIGatewayAIQuota
// This API is used to modify AI gateway quotas.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_QUOTALIMITBELOWUSED = "InvalidParameterValue.QuotaLimitBelowUsed"
//  INVALIDPARAMETERVALUE_QUOTAPERIODCONFLICT = "InvalidParameterValue.QuotaPeriodConflict"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayAIQuota(request *ModifyCloudNativeAPIGatewayAIQuotaRequest) (response *ModifyCloudNativeAPIGatewayAIQuotaResponse, err error) {
    return c.ModifyCloudNativeAPIGatewayAIQuotaWithContext(context.Background(), request)
}

// ModifyCloudNativeAPIGatewayAIQuota
// This API is used to modify AI gateway quotas.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_QUOTALIMITBELOWUSED = "InvalidParameterValue.QuotaLimitBelowUsed"
//  INVALIDPARAMETERVALUE_QUOTAPERIODCONFLICT = "InvalidParameterValue.QuotaPeriodConflict"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayAIQuotaWithContext(ctx context.Context, request *ModifyCloudNativeAPIGatewayAIQuotaRequest) (response *ModifyCloudNativeAPIGatewayAIQuotaResponse, err error) {
    if request == nil {
        request = NewModifyCloudNativeAPIGatewayAIQuotaRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyCloudNativeAPIGatewayAIQuota")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCloudNativeAPIGatewayAIQuota require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCloudNativeAPIGatewayAIQuotaResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCloudNativeAPIGatewayAIServiceSourceRequest() (request *ModifyCloudNativeAPIGatewayAIServiceSourceRequest) {
    request = &ModifyCloudNativeAPIGatewayAIServiceSourceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyCloudNativeAPIGatewayAIServiceSource")
    
    
    return
}

func NewModifyCloudNativeAPIGatewayAIServiceSourceResponse() (response *ModifyCloudNativeAPIGatewayAIServiceSourceResponse) {
    response = &ModifyCloudNativeAPIGatewayAIServiceSourceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCloudNativeAPIGatewayAIServiceSource
// This API is used to modify the AI service source of a cloud-native gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayAIServiceSource(request *ModifyCloudNativeAPIGatewayAIServiceSourceRequest) (response *ModifyCloudNativeAPIGatewayAIServiceSourceResponse, err error) {
    return c.ModifyCloudNativeAPIGatewayAIServiceSourceWithContext(context.Background(), request)
}

// ModifyCloudNativeAPIGatewayAIServiceSource
// This API is used to modify the AI service source of a cloud-native gateway.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayAIServiceSourceWithContext(ctx context.Context, request *ModifyCloudNativeAPIGatewayAIServiceSourceRequest) (response *ModifyCloudNativeAPIGatewayAIServiceSourceResponse, err error) {
    if request == nil {
        request = NewModifyCloudNativeAPIGatewayAIServiceSourceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyCloudNativeAPIGatewayAIServiceSource")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCloudNativeAPIGatewayAIServiceSource require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCloudNativeAPIGatewayAIServiceSourceResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCloudNativeAPIGatewayConsumerRequest() (request *ModifyCloudNativeAPIGatewayConsumerRequest) {
    request = &ModifyCloudNativeAPIGatewayConsumerRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyCloudNativeAPIGatewayConsumer")
    
    
    return
}

func NewModifyCloudNativeAPIGatewayConsumerResponse() (response *ModifyCloudNativeAPIGatewayConsumerResponse) {
    response = &ModifyCloudNativeAPIGatewayConsumerResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCloudNativeAPIGatewayConsumer
// This API is used to modify an AI gateway consumer.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayConsumer(request *ModifyCloudNativeAPIGatewayConsumerRequest) (response *ModifyCloudNativeAPIGatewayConsumerResponse, err error) {
    return c.ModifyCloudNativeAPIGatewayConsumerWithContext(context.Background(), request)
}

// ModifyCloudNativeAPIGatewayConsumer
// This API is used to modify an AI gateway consumer.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayConsumerWithContext(ctx context.Context, request *ModifyCloudNativeAPIGatewayConsumerRequest) (response *ModifyCloudNativeAPIGatewayConsumerResponse, err error) {
    if request == nil {
        request = NewModifyCloudNativeAPIGatewayConsumerRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyCloudNativeAPIGatewayConsumer")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCloudNativeAPIGatewayConsumer require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCloudNativeAPIGatewayConsumerResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCloudNativeAPIGatewayConsumerGroupRequest() (request *ModifyCloudNativeAPIGatewayConsumerGroupRequest) {
    request = &ModifyCloudNativeAPIGatewayConsumerGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyCloudNativeAPIGatewayConsumerGroup")
    
    
    return
}

func NewModifyCloudNativeAPIGatewayConsumerGroupResponse() (response *ModifyCloudNativeAPIGatewayConsumerGroupResponse) {
    response = &ModifyCloudNativeAPIGatewayConsumerGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCloudNativeAPIGatewayConsumerGroup
// This API is used to modify a consumer group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayConsumerGroup(request *ModifyCloudNativeAPIGatewayConsumerGroupRequest) (response *ModifyCloudNativeAPIGatewayConsumerGroupResponse, err error) {
    return c.ModifyCloudNativeAPIGatewayConsumerGroupWithContext(context.Background(), request)
}

// ModifyCloudNativeAPIGatewayConsumerGroup
// This API is used to modify a consumer group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayConsumerGroupWithContext(ctx context.Context, request *ModifyCloudNativeAPIGatewayConsumerGroupRequest) (response *ModifyCloudNativeAPIGatewayConsumerGroupResponse, err error) {
    if request == nil {
        request = NewModifyCloudNativeAPIGatewayConsumerGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyCloudNativeAPIGatewayConsumerGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCloudNativeAPIGatewayConsumerGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCloudNativeAPIGatewayConsumerGroupResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCloudNativeAPIGatewayLLMModelAPIRequest() (request *ModifyCloudNativeAPIGatewayLLMModelAPIRequest) {
    request = &ModifyCloudNativeAPIGatewayLLMModelAPIRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyCloudNativeAPIGatewayLLMModelAPI")
    
    
    return
}

func NewModifyCloudNativeAPIGatewayLLMModelAPIResponse() (response *ModifyCloudNativeAPIGatewayLLMModelAPIResponse) {
    response = &ModifyCloudNativeAPIGatewayLLMModelAPIResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCloudNativeAPIGatewayLLMModelAPI
// This API is used to modify an LLM model API. AUTO intelligent routing can enable intelligent compression through ModelServiceRoute.AutoRouteConfig.CompressionEnabled, which requires the Chat scenario, gateway version 3.9.9 or later, and context compression capability. CompressionStatus and CompressionError are read-only query fields and are ignored when submitted. Sensitive information routing can reference enabled content security policies that cover this model API through SensitiveWordRoute.PolicyIds.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayLLMModelAPI(request *ModifyCloudNativeAPIGatewayLLMModelAPIRequest) (response *ModifyCloudNativeAPIGatewayLLMModelAPIResponse, err error) {
    return c.ModifyCloudNativeAPIGatewayLLMModelAPIWithContext(context.Background(), request)
}

// ModifyCloudNativeAPIGatewayLLMModelAPI
// This API is used to modify an LLM model API. AUTO intelligent routing can enable intelligent compression through ModelServiceRoute.AutoRouteConfig.CompressionEnabled, which requires the Chat scenario, gateway version 3.9.9 or later, and context compression capability. CompressionStatus and CompressionError are read-only query fields and are ignored when submitted. Sensitive information routing can reference enabled content security policies that cover this model API through SensitiveWordRoute.PolicyIds.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayLLMModelAPIWithContext(ctx context.Context, request *ModifyCloudNativeAPIGatewayLLMModelAPIRequest) (response *ModifyCloudNativeAPIGatewayLLMModelAPIResponse, err error) {
    if request == nil {
        request = NewModifyCloudNativeAPIGatewayLLMModelAPIRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyCloudNativeAPIGatewayLLMModelAPI")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCloudNativeAPIGatewayLLMModelAPI require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCloudNativeAPIGatewayLLMModelAPIResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCloudNativeAPIGatewayLLMModelPriceRequest() (request *ModifyCloudNativeAPIGatewayLLMModelPriceRequest) {
    request = &ModifyCloudNativeAPIGatewayLLMModelPriceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyCloudNativeAPIGatewayLLMModelPrice")
    
    
    return
}

func NewModifyCloudNativeAPIGatewayLLMModelPriceResponse() (response *ModifyCloudNativeAPIGatewayLLMModelPriceResponse) {
    response = &ModifyCloudNativeAPIGatewayLLMModelPriceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCloudNativeAPIGatewayLLMModelPrice
// This API is used to modify the unit price configuration of an LLM model.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayLLMModelPrice(request *ModifyCloudNativeAPIGatewayLLMModelPriceRequest) (response *ModifyCloudNativeAPIGatewayLLMModelPriceResponse, err error) {
    return c.ModifyCloudNativeAPIGatewayLLMModelPriceWithContext(context.Background(), request)
}

// ModifyCloudNativeAPIGatewayLLMModelPrice
// This API is used to modify the unit price configuration of an LLM model.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayLLMModelPriceWithContext(ctx context.Context, request *ModifyCloudNativeAPIGatewayLLMModelPriceRequest) (response *ModifyCloudNativeAPIGatewayLLMModelPriceResponse, err error) {
    if request == nil {
        request = NewModifyCloudNativeAPIGatewayLLMModelPriceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyCloudNativeAPIGatewayLLMModelPrice")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCloudNativeAPIGatewayLLMModelPrice require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCloudNativeAPIGatewayLLMModelPriceResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCloudNativeAPIGatewayLLMModelServiceRequest() (request *ModifyCloudNativeAPIGatewayLLMModelServiceRequest) {
    request = &ModifyCloudNativeAPIGatewayLLMModelServiceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyCloudNativeAPIGatewayLLMModelService")
    
    
    return
}

func NewModifyCloudNativeAPIGatewayLLMModelServiceResponse() (response *ModifyCloudNativeAPIGatewayLLMModelServiceResponse) {
    response = &ModifyCloudNativeAPIGatewayLLMModelServiceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCloudNativeAPIGatewayLLMModelService
// This API is used to modify an LLM ModelService.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayLLMModelService(request *ModifyCloudNativeAPIGatewayLLMModelServiceRequest) (response *ModifyCloudNativeAPIGatewayLLMModelServiceResponse, err error) {
    return c.ModifyCloudNativeAPIGatewayLLMModelServiceWithContext(context.Background(), request)
}

// ModifyCloudNativeAPIGatewayLLMModelService
// This API is used to modify an LLM ModelService.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayLLMModelServiceWithContext(ctx context.Context, request *ModifyCloudNativeAPIGatewayLLMModelServiceRequest) (response *ModifyCloudNativeAPIGatewayLLMModelServiceResponse, err error) {
    if request == nil {
        request = NewModifyCloudNativeAPIGatewayLLMModelServiceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyCloudNativeAPIGatewayLLMModelService")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCloudNativeAPIGatewayLLMModelService require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCloudNativeAPIGatewayLLMModelServiceResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCloudNativeAPIGatewayMCPRouteRequest() (request *ModifyCloudNativeAPIGatewayMCPRouteRequest) {
    request = &ModifyCloudNativeAPIGatewayMCPRouteRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPRoute")
    
    
    return
}

func NewModifyCloudNativeAPIGatewayMCPRouteResponse() (response *ModifyCloudNativeAPIGatewayMCPRouteResponse) {
    response = &ModifyCloudNativeAPIGatewayMCPRouteResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCloudNativeAPIGatewayMCPRoute
// This API is used to obtain COS-related information before uploading a plugin.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
func (c *Client) ModifyCloudNativeAPIGatewayMCPRoute(request *ModifyCloudNativeAPIGatewayMCPRouteRequest) (response *ModifyCloudNativeAPIGatewayMCPRouteResponse, err error) {
    return c.ModifyCloudNativeAPIGatewayMCPRouteWithContext(context.Background(), request)
}

// ModifyCloudNativeAPIGatewayMCPRoute
// This API is used to obtain COS-related information before uploading a plugin.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
func (c *Client) ModifyCloudNativeAPIGatewayMCPRouteWithContext(ctx context.Context, request *ModifyCloudNativeAPIGatewayMCPRouteRequest) (response *ModifyCloudNativeAPIGatewayMCPRouteResponse, err error) {
    if request == nil {
        request = NewModifyCloudNativeAPIGatewayMCPRouteRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPRoute")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCloudNativeAPIGatewayMCPRoute require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCloudNativeAPIGatewayMCPRouteResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCloudNativeAPIGatewayMCPRouteStatusRequest() (request *ModifyCloudNativeAPIGatewayMCPRouteStatusRequest) {
    request = &ModifyCloudNativeAPIGatewayMCPRouteStatusRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPRouteStatus")
    
    
    return
}

func NewModifyCloudNativeAPIGatewayMCPRouteStatusResponse() (response *ModifyCloudNativeAPIGatewayMCPRouteStatusResponse) {
    response = &ModifyCloudNativeAPIGatewayMCPRouteStatusResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCloudNativeAPIGatewayMCPRouteStatus
// This API is used to obtain COS-related information before uploading a plugin.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
func (c *Client) ModifyCloudNativeAPIGatewayMCPRouteStatus(request *ModifyCloudNativeAPIGatewayMCPRouteStatusRequest) (response *ModifyCloudNativeAPIGatewayMCPRouteStatusResponse, err error) {
    return c.ModifyCloudNativeAPIGatewayMCPRouteStatusWithContext(context.Background(), request)
}

// ModifyCloudNativeAPIGatewayMCPRouteStatus
// This API is used to obtain COS-related information before uploading a plugin.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
func (c *Client) ModifyCloudNativeAPIGatewayMCPRouteStatusWithContext(ctx context.Context, request *ModifyCloudNativeAPIGatewayMCPRouteStatusRequest) (response *ModifyCloudNativeAPIGatewayMCPRouteStatusResponse, err error) {
    if request == nil {
        request = NewModifyCloudNativeAPIGatewayMCPRouteStatusRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPRouteStatus")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCloudNativeAPIGatewayMCPRouteStatus require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCloudNativeAPIGatewayMCPRouteStatusResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCloudNativeAPIGatewayMCPServerRequest() (request *ModifyCloudNativeAPIGatewayMCPServerRequest) {
    request = &ModifyCloudNativeAPIGatewayMCPServerRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPServer")
    
    
    return
}

func NewModifyCloudNativeAPIGatewayMCPServerResponse() (response *ModifyCloudNativeAPIGatewayMCPServerResponse) {
    response = &ModifyCloudNativeAPIGatewayMCPServerResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCloudNativeAPIGatewayMCPServer
// This API is used to modify the MCP service configuration.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayMCPServer(request *ModifyCloudNativeAPIGatewayMCPServerRequest) (response *ModifyCloudNativeAPIGatewayMCPServerResponse, err error) {
    return c.ModifyCloudNativeAPIGatewayMCPServerWithContext(context.Background(), request)
}

// ModifyCloudNativeAPIGatewayMCPServer
// This API is used to modify the MCP service configuration.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayMCPServerWithContext(ctx context.Context, request *ModifyCloudNativeAPIGatewayMCPServerRequest) (response *ModifyCloudNativeAPIGatewayMCPServerResponse, err error) {
    if request == nil {
        request = NewModifyCloudNativeAPIGatewayMCPServerRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPServer")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCloudNativeAPIGatewayMCPServer require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCloudNativeAPIGatewayMCPServerResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCloudNativeAPIGatewayMCPServerACLRequest() (request *ModifyCloudNativeAPIGatewayMCPServerACLRequest) {
    request = &ModifyCloudNativeAPIGatewayMCPServerACLRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPServerACL")
    
    
    return
}

func NewModifyCloudNativeAPIGatewayMCPServerACLResponse() (response *ModifyCloudNativeAPIGatewayMCPServerACLResponse) {
    response = &ModifyCloudNativeAPIGatewayMCPServerACLResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCloudNativeAPIGatewayMCPServerACL
// This API is used to modify the MCP Server ACL.
//
// error code that may be returned:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_SECRETIDNOTFOUND = "AuthFailure.SecretIdNotFound"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  DRYRUNOPERATION = "DryRunOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLS = "FailedOperation.Cls"
//  FAILEDOPERATION_CLSCONFIG = "FailedOperation.ClsConfig"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_CLBFAILURE = "InternalError.CLBFailure"
//  INTERNALERROR_CAMNOAUTH = "InternalError.CamNoAuth"
//  INTERNALERROR_CREATEERROR = "InternalError.CreateError"
//  INTERNALERROR_DECODEERROR = "InternalError.DecodeError"
//  INTERNALERROR_EKSFAILURE = "InternalError.EKSFailure"
//  INTERNALERROR_GETCREDENTIAL = "InternalError.GetCredential"
//  INTERNALERROR_GETROLEERROR = "InternalError.GetRoleError"
//  INTERNALERROR_GOVERNANCEFAILURE = "InternalError.GovernanceFailure"
//  INTERNALERROR_HTTPSTATUSCODEERROR = "InternalError.HttpStatusCodeError"
//  INTERNALERROR_IOERROR = "InternalError.IOError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_TKECLUSTERNOTREADY = "InternalError.TKEClusterNotReady"
//  INTERNALERROR_TKEFAILURE = "InternalError.TKEFailure"
//  INTERNALERROR_TAGFAILURE = "InternalError.TagFailure"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INTERNALERROR_UPDATEERROR = "InternalError.UpdateError"
//  INTERNALERROR_VPCFAILURE = "InternalError.VPCFailure"
//  INVALIDFILTER = "InvalidFilter"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_PARSEJSONERROR = "InvalidParameter.ParseJsonError"
//  INVALIDPARAMETERCOMBINATION = "InvalidParameterCombination"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_LBDOMAINS = "LimitExceeded.LBDomains"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_CREATEERROR = "MissingParameter.CreateError"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  MISSINGPARAMETER_UPDATEERROR = "MissingParameter.UpdateError"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  REGIONERROR = "RegionError"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTGROUPS = "ResourceInUse.GatewayServiceExistGroups"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTROUTER = "ResourceInUse.GatewayServiceExistRouter"
//  RESOURCEINUSE_GATEWAYSERVICEGROUPEXISTUPSTREAM = "ResourceInUse.GatewayServiceGroupExistUpstream"
//  RESOURCEINUSE_GATEWAYSERVICESOURCEEXISTSERVICE = "ResourceInUse.GatewayServiceSourceExistService"
//  RESOURCEINUSE_INSTANCESEXISTEDINSERVICE = "ResourceInUse.InstancesExistedInService"
//  RESOURCEINUSE_SERVICESEXISTEDINNAMESPACE = "ResourceInUse.ServicesExistedInNamespace"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONFIGNOTEXIST = "ResourceNotFound.ConfigNotExist"
//  RESOURCENOTFOUND_FORBIDDEN = "ResourceNotFound.Forbidden"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_CLSNOTACTIVATED = "UnauthorizedOperation.ClsNotActivated"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
//  UNSUPPORTEDOPERATION_GOVERNANCENOTSUPPORTVISIBLE = "UnsupportedOperation.GovernanceNotSupportVisible"
func (c *Client) ModifyCloudNativeAPIGatewayMCPServerACL(request *ModifyCloudNativeAPIGatewayMCPServerACLRequest) (response *ModifyCloudNativeAPIGatewayMCPServerACLResponse, err error) {
    return c.ModifyCloudNativeAPIGatewayMCPServerACLWithContext(context.Background(), request)
}

// ModifyCloudNativeAPIGatewayMCPServerACL
// This API is used to modify the MCP Server ACL.
//
// error code that may be returned:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_SECRETIDNOTFOUND = "AuthFailure.SecretIdNotFound"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  DRYRUNOPERATION = "DryRunOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLS = "FailedOperation.Cls"
//  FAILEDOPERATION_CLSCONFIG = "FailedOperation.ClsConfig"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_CLBFAILURE = "InternalError.CLBFailure"
//  INTERNALERROR_CAMNOAUTH = "InternalError.CamNoAuth"
//  INTERNALERROR_CREATEERROR = "InternalError.CreateError"
//  INTERNALERROR_DECODEERROR = "InternalError.DecodeError"
//  INTERNALERROR_EKSFAILURE = "InternalError.EKSFailure"
//  INTERNALERROR_GETCREDENTIAL = "InternalError.GetCredential"
//  INTERNALERROR_GETROLEERROR = "InternalError.GetRoleError"
//  INTERNALERROR_GOVERNANCEFAILURE = "InternalError.GovernanceFailure"
//  INTERNALERROR_HTTPSTATUSCODEERROR = "InternalError.HttpStatusCodeError"
//  INTERNALERROR_IOERROR = "InternalError.IOError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_TKECLUSTERNOTREADY = "InternalError.TKEClusterNotReady"
//  INTERNALERROR_TKEFAILURE = "InternalError.TKEFailure"
//  INTERNALERROR_TAGFAILURE = "InternalError.TagFailure"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INTERNALERROR_UPDATEERROR = "InternalError.UpdateError"
//  INTERNALERROR_VPCFAILURE = "InternalError.VPCFailure"
//  INVALIDFILTER = "InvalidFilter"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_PARSEJSONERROR = "InvalidParameter.ParseJsonError"
//  INVALIDPARAMETERCOMBINATION = "InvalidParameterCombination"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_LBDOMAINS = "LimitExceeded.LBDomains"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_CREATEERROR = "MissingParameter.CreateError"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  MISSINGPARAMETER_UPDATEERROR = "MissingParameter.UpdateError"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  REGIONERROR = "RegionError"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTGROUPS = "ResourceInUse.GatewayServiceExistGroups"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTROUTER = "ResourceInUse.GatewayServiceExistRouter"
//  RESOURCEINUSE_GATEWAYSERVICEGROUPEXISTUPSTREAM = "ResourceInUse.GatewayServiceGroupExistUpstream"
//  RESOURCEINUSE_GATEWAYSERVICESOURCEEXISTSERVICE = "ResourceInUse.GatewayServiceSourceExistService"
//  RESOURCEINUSE_INSTANCESEXISTEDINSERVICE = "ResourceInUse.InstancesExistedInService"
//  RESOURCEINUSE_SERVICESEXISTEDINNAMESPACE = "ResourceInUse.ServicesExistedInNamespace"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONFIGNOTEXIST = "ResourceNotFound.ConfigNotExist"
//  RESOURCENOTFOUND_FORBIDDEN = "ResourceNotFound.Forbidden"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_CLSNOTACTIVATED = "UnauthorizedOperation.ClsNotActivated"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
//  UNSUPPORTEDOPERATION_GOVERNANCENOTSUPPORTVISIBLE = "UnsupportedOperation.GovernanceNotSupportVisible"
func (c *Client) ModifyCloudNativeAPIGatewayMCPServerACLWithContext(ctx context.Context, request *ModifyCloudNativeAPIGatewayMCPServerACLRequest) (response *ModifyCloudNativeAPIGatewayMCPServerACLResponse, err error) {
    if request == nil {
        request = NewModifyCloudNativeAPIGatewayMCPServerACLRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPServerACL")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCloudNativeAPIGatewayMCPServerACL require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCloudNativeAPIGatewayMCPServerACLResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCloudNativeAPIGatewayMCPServerAuthRequest() (request *ModifyCloudNativeAPIGatewayMCPServerAuthRequest) {
    request = &ModifyCloudNativeAPIGatewayMCPServerAuthRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPServerAuth")
    
    
    return
}

func NewModifyCloudNativeAPIGatewayMCPServerAuthResponse() (response *ModifyCloudNativeAPIGatewayMCPServerAuthResponse) {
    response = &ModifyCloudNativeAPIGatewayMCPServerAuthResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCloudNativeAPIGatewayMCPServerAuth
// This API is used to modify the authentication configuration of an MCP Server.
//
// error code that may be returned:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_SECRETIDNOTFOUND = "AuthFailure.SecretIdNotFound"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  DRYRUNOPERATION = "DryRunOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLS = "FailedOperation.Cls"
//  FAILEDOPERATION_CLSCONFIG = "FailedOperation.ClsConfig"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_CLBFAILURE = "InternalError.CLBFailure"
//  INTERNALERROR_CAMNOAUTH = "InternalError.CamNoAuth"
//  INTERNALERROR_CREATEERROR = "InternalError.CreateError"
//  INTERNALERROR_DECODEERROR = "InternalError.DecodeError"
//  INTERNALERROR_EKSFAILURE = "InternalError.EKSFailure"
//  INTERNALERROR_GETCREDENTIAL = "InternalError.GetCredential"
//  INTERNALERROR_GETROLEERROR = "InternalError.GetRoleError"
//  INTERNALERROR_GOVERNANCEFAILURE = "InternalError.GovernanceFailure"
//  INTERNALERROR_HTTPSTATUSCODEERROR = "InternalError.HttpStatusCodeError"
//  INTERNALERROR_IOERROR = "InternalError.IOError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_TKECLUSTERNOTREADY = "InternalError.TKEClusterNotReady"
//  INTERNALERROR_TKEFAILURE = "InternalError.TKEFailure"
//  INTERNALERROR_TAGFAILURE = "InternalError.TagFailure"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INTERNALERROR_UPDATEERROR = "InternalError.UpdateError"
//  INTERNALERROR_VPCFAILURE = "InternalError.VPCFailure"
//  INVALIDFILTER = "InvalidFilter"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_PARSEJSONERROR = "InvalidParameter.ParseJsonError"
//  INVALIDPARAMETERCOMBINATION = "InvalidParameterCombination"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_LBDOMAINS = "LimitExceeded.LBDomains"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_CREATEERROR = "MissingParameter.CreateError"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  MISSINGPARAMETER_UPDATEERROR = "MissingParameter.UpdateError"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  REGIONERROR = "RegionError"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTGROUPS = "ResourceInUse.GatewayServiceExistGroups"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTROUTER = "ResourceInUse.GatewayServiceExistRouter"
//  RESOURCEINUSE_GATEWAYSERVICEGROUPEXISTUPSTREAM = "ResourceInUse.GatewayServiceGroupExistUpstream"
//  RESOURCEINUSE_GATEWAYSERVICESOURCEEXISTSERVICE = "ResourceInUse.GatewayServiceSourceExistService"
//  RESOURCEINUSE_INSTANCESEXISTEDINSERVICE = "ResourceInUse.InstancesExistedInService"
//  RESOURCEINUSE_SERVICESEXISTEDINNAMESPACE = "ResourceInUse.ServicesExistedInNamespace"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONFIGNOTEXIST = "ResourceNotFound.ConfigNotExist"
//  RESOURCENOTFOUND_FORBIDDEN = "ResourceNotFound.Forbidden"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_CLSNOTACTIVATED = "UnauthorizedOperation.ClsNotActivated"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
//  UNSUPPORTEDOPERATION_GOVERNANCENOTSUPPORTVISIBLE = "UnsupportedOperation.GovernanceNotSupportVisible"
func (c *Client) ModifyCloudNativeAPIGatewayMCPServerAuth(request *ModifyCloudNativeAPIGatewayMCPServerAuthRequest) (response *ModifyCloudNativeAPIGatewayMCPServerAuthResponse, err error) {
    return c.ModifyCloudNativeAPIGatewayMCPServerAuthWithContext(context.Background(), request)
}

// ModifyCloudNativeAPIGatewayMCPServerAuth
// This API is used to modify the authentication configuration of an MCP Server.
//
// error code that may be returned:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_SECRETIDNOTFOUND = "AuthFailure.SecretIdNotFound"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  DRYRUNOPERATION = "DryRunOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLS = "FailedOperation.Cls"
//  FAILEDOPERATION_CLSCONFIG = "FailedOperation.ClsConfig"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_CLBFAILURE = "InternalError.CLBFailure"
//  INTERNALERROR_CAMNOAUTH = "InternalError.CamNoAuth"
//  INTERNALERROR_CREATEERROR = "InternalError.CreateError"
//  INTERNALERROR_DECODEERROR = "InternalError.DecodeError"
//  INTERNALERROR_EKSFAILURE = "InternalError.EKSFailure"
//  INTERNALERROR_GETCREDENTIAL = "InternalError.GetCredential"
//  INTERNALERROR_GETROLEERROR = "InternalError.GetRoleError"
//  INTERNALERROR_GOVERNANCEFAILURE = "InternalError.GovernanceFailure"
//  INTERNALERROR_HTTPSTATUSCODEERROR = "InternalError.HttpStatusCodeError"
//  INTERNALERROR_IOERROR = "InternalError.IOError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_TKECLUSTERNOTREADY = "InternalError.TKEClusterNotReady"
//  INTERNALERROR_TKEFAILURE = "InternalError.TKEFailure"
//  INTERNALERROR_TAGFAILURE = "InternalError.TagFailure"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INTERNALERROR_UPDATEERROR = "InternalError.UpdateError"
//  INTERNALERROR_VPCFAILURE = "InternalError.VPCFailure"
//  INVALIDFILTER = "InvalidFilter"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_PARSEJSONERROR = "InvalidParameter.ParseJsonError"
//  INVALIDPARAMETERCOMBINATION = "InvalidParameterCombination"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_LBDOMAINS = "LimitExceeded.LBDomains"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_CREATEERROR = "MissingParameter.CreateError"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  MISSINGPARAMETER_UPDATEERROR = "MissingParameter.UpdateError"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  REGIONERROR = "RegionError"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTGROUPS = "ResourceInUse.GatewayServiceExistGroups"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTROUTER = "ResourceInUse.GatewayServiceExistRouter"
//  RESOURCEINUSE_GATEWAYSERVICEGROUPEXISTUPSTREAM = "ResourceInUse.GatewayServiceGroupExistUpstream"
//  RESOURCEINUSE_GATEWAYSERVICESOURCEEXISTSERVICE = "ResourceInUse.GatewayServiceSourceExistService"
//  RESOURCEINUSE_INSTANCESEXISTEDINSERVICE = "ResourceInUse.InstancesExistedInService"
//  RESOURCEINUSE_SERVICESEXISTEDINNAMESPACE = "ResourceInUse.ServicesExistedInNamespace"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONFIGNOTEXIST = "ResourceNotFound.ConfigNotExist"
//  RESOURCENOTFOUND_FORBIDDEN = "ResourceNotFound.Forbidden"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_CLSNOTACTIVATED = "UnauthorizedOperation.ClsNotActivated"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
//  UNSUPPORTEDOPERATION_GOVERNANCENOTSUPPORTVISIBLE = "UnsupportedOperation.GovernanceNotSupportVisible"
func (c *Client) ModifyCloudNativeAPIGatewayMCPServerAuthWithContext(ctx context.Context, request *ModifyCloudNativeAPIGatewayMCPServerAuthRequest) (response *ModifyCloudNativeAPIGatewayMCPServerAuthResponse, err error) {
    if request == nil {
        request = NewModifyCloudNativeAPIGatewayMCPServerAuthRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPServerAuth")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCloudNativeAPIGatewayMCPServerAuth require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCloudNativeAPIGatewayMCPServerAuthResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCloudNativeAPIGatewayMCPServerStatusRequest() (request *ModifyCloudNativeAPIGatewayMCPServerStatusRequest) {
    request = &ModifyCloudNativeAPIGatewayMCPServerStatusRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPServerStatus")
    
    
    return
}

func NewModifyCloudNativeAPIGatewayMCPServerStatusResponse() (response *ModifyCloudNativeAPIGatewayMCPServerStatusResponse) {
    response = &ModifyCloudNativeAPIGatewayMCPServerStatusResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCloudNativeAPIGatewayMCPServerStatus
// This API is used to create an AI Gateway MCP Server.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayMCPServerStatus(request *ModifyCloudNativeAPIGatewayMCPServerStatusRequest) (response *ModifyCloudNativeAPIGatewayMCPServerStatusResponse, err error) {
    return c.ModifyCloudNativeAPIGatewayMCPServerStatusWithContext(context.Background(), request)
}

// ModifyCloudNativeAPIGatewayMCPServerStatus
// This API is used to create an AI Gateway MCP Server.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayMCPServerStatusWithContext(ctx context.Context, request *ModifyCloudNativeAPIGatewayMCPServerStatusRequest) (response *ModifyCloudNativeAPIGatewayMCPServerStatusResponse, err error) {
    if request == nil {
        request = NewModifyCloudNativeAPIGatewayMCPServerStatusRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPServerStatus")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCloudNativeAPIGatewayMCPServerStatus require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCloudNativeAPIGatewayMCPServerStatusResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCloudNativeAPIGatewayMCPToolRequest() (request *ModifyCloudNativeAPIGatewayMCPToolRequest) {
    request = &ModifyCloudNativeAPIGatewayMCPToolRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPTool")
    
    
    return
}

func NewModifyCloudNativeAPIGatewayMCPToolResponse() (response *ModifyCloudNativeAPIGatewayMCPToolResponse) {
    response = &ModifyCloudNativeAPIGatewayMCPToolResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCloudNativeAPIGatewayMCPTool
// This API is used to modify an AI Gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_INVALIDVERSIONFORMAT = "InvalidParameterValue.InvalidVersionFormat"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_VERSIONDUPLICATED = "InvalidParameterValue.VersionDuplicated"
//  INVALIDPARAMETERVALUE_VERSIONREQUIRED = "InvalidParameterValue.VersionRequired"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayMCPTool(request *ModifyCloudNativeAPIGatewayMCPToolRequest) (response *ModifyCloudNativeAPIGatewayMCPToolResponse, err error) {
    return c.ModifyCloudNativeAPIGatewayMCPToolWithContext(context.Background(), request)
}

// ModifyCloudNativeAPIGatewayMCPTool
// This API is used to modify an AI Gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_INVALIDVERSIONFORMAT = "InvalidParameterValue.InvalidVersionFormat"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_VERSIONDUPLICATED = "InvalidParameterValue.VersionDuplicated"
//  INVALIDPARAMETERVALUE_VERSIONREQUIRED = "InvalidParameterValue.VersionRequired"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayMCPToolWithContext(ctx context.Context, request *ModifyCloudNativeAPIGatewayMCPToolRequest) (response *ModifyCloudNativeAPIGatewayMCPToolResponse, err error) {
    if request == nil {
        request = NewModifyCloudNativeAPIGatewayMCPToolRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPTool")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCloudNativeAPIGatewayMCPTool require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCloudNativeAPIGatewayMCPToolResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCloudNativeAPIGatewayMCPToolACLRequest() (request *ModifyCloudNativeAPIGatewayMCPToolACLRequest) {
    request = &ModifyCloudNativeAPIGatewayMCPToolACLRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPToolACL")
    
    
    return
}

func NewModifyCloudNativeAPIGatewayMCPToolACLResponse() (response *ModifyCloudNativeAPIGatewayMCPToolACLResponse) {
    response = &ModifyCloudNativeAPIGatewayMCPToolACLResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCloudNativeAPIGatewayMCPToolACL
// This API is used to modify the MCP Server Tool ACL.
//
// error code that may be returned:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_SECRETIDNOTFOUND = "AuthFailure.SecretIdNotFound"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  DRYRUNOPERATION = "DryRunOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLS = "FailedOperation.Cls"
//  FAILEDOPERATION_CLSCONFIG = "FailedOperation.ClsConfig"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_CLBFAILURE = "InternalError.CLBFailure"
//  INTERNALERROR_CAMNOAUTH = "InternalError.CamNoAuth"
//  INTERNALERROR_CREATEERROR = "InternalError.CreateError"
//  INTERNALERROR_DECODEERROR = "InternalError.DecodeError"
//  INTERNALERROR_EKSFAILURE = "InternalError.EKSFailure"
//  INTERNALERROR_GETCREDENTIAL = "InternalError.GetCredential"
//  INTERNALERROR_GETROLEERROR = "InternalError.GetRoleError"
//  INTERNALERROR_GOVERNANCEFAILURE = "InternalError.GovernanceFailure"
//  INTERNALERROR_HTTPSTATUSCODEERROR = "InternalError.HttpStatusCodeError"
//  INTERNALERROR_IOERROR = "InternalError.IOError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_TKECLUSTERNOTREADY = "InternalError.TKEClusterNotReady"
//  INTERNALERROR_TKEFAILURE = "InternalError.TKEFailure"
//  INTERNALERROR_TAGFAILURE = "InternalError.TagFailure"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INTERNALERROR_UPDATEERROR = "InternalError.UpdateError"
//  INTERNALERROR_VPCFAILURE = "InternalError.VPCFailure"
//  INVALIDFILTER = "InvalidFilter"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_PARSEJSONERROR = "InvalidParameter.ParseJsonError"
//  INVALIDPARAMETERCOMBINATION = "InvalidParameterCombination"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_LBDOMAINS = "LimitExceeded.LBDomains"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_CREATEERROR = "MissingParameter.CreateError"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  MISSINGPARAMETER_UPDATEERROR = "MissingParameter.UpdateError"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  REGIONERROR = "RegionError"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTGROUPS = "ResourceInUse.GatewayServiceExistGroups"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTROUTER = "ResourceInUse.GatewayServiceExistRouter"
//  RESOURCEINUSE_GATEWAYSERVICEGROUPEXISTUPSTREAM = "ResourceInUse.GatewayServiceGroupExistUpstream"
//  RESOURCEINUSE_GATEWAYSERVICESOURCEEXISTSERVICE = "ResourceInUse.GatewayServiceSourceExistService"
//  RESOURCEINUSE_INSTANCESEXISTEDINSERVICE = "ResourceInUse.InstancesExistedInService"
//  RESOURCEINUSE_SERVICESEXISTEDINNAMESPACE = "ResourceInUse.ServicesExistedInNamespace"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONFIGNOTEXIST = "ResourceNotFound.ConfigNotExist"
//  RESOURCENOTFOUND_FORBIDDEN = "ResourceNotFound.Forbidden"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_CLSNOTACTIVATED = "UnauthorizedOperation.ClsNotActivated"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
//  UNSUPPORTEDOPERATION_GOVERNANCENOTSUPPORTVISIBLE = "UnsupportedOperation.GovernanceNotSupportVisible"
func (c *Client) ModifyCloudNativeAPIGatewayMCPToolACL(request *ModifyCloudNativeAPIGatewayMCPToolACLRequest) (response *ModifyCloudNativeAPIGatewayMCPToolACLResponse, err error) {
    return c.ModifyCloudNativeAPIGatewayMCPToolACLWithContext(context.Background(), request)
}

// ModifyCloudNativeAPIGatewayMCPToolACL
// This API is used to modify the MCP Server Tool ACL.
//
// error code that may be returned:
//  AUTHFAILURE = "AuthFailure"
//  AUTHFAILURE_SECRETIDNOTFOUND = "AuthFailure.SecretIdNotFound"
//  AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"
//  DRYRUNOPERATION = "DryRunOperation"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CLS = "FailedOperation.Cls"
//  FAILEDOPERATION_CLSCONFIG = "FailedOperation.ClsConfig"
//  FAILEDOPERATION_COS = "FailedOperation.Cos"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_PLUGIN = "FailedOperation.Plugin"
//  FAILEDOPERATION_RESOURCE = "FailedOperation.Resource"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_CLBFAILURE = "InternalError.CLBFailure"
//  INTERNALERROR_CAMNOAUTH = "InternalError.CamNoAuth"
//  INTERNALERROR_CREATEERROR = "InternalError.CreateError"
//  INTERNALERROR_DECODEERROR = "InternalError.DecodeError"
//  INTERNALERROR_EKSFAILURE = "InternalError.EKSFailure"
//  INTERNALERROR_GETCREDENTIAL = "InternalError.GetCredential"
//  INTERNALERROR_GETROLEERROR = "InternalError.GetRoleError"
//  INTERNALERROR_GOVERNANCEFAILURE = "InternalError.GovernanceFailure"
//  INTERNALERROR_HTTPSTATUSCODEERROR = "InternalError.HttpStatusCodeError"
//  INTERNALERROR_IOERROR = "InternalError.IOError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INTERNALERROR_OPERATIONFAILED = "InternalError.OperationFailed"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_TKECLUSTERNOTREADY = "InternalError.TKEClusterNotReady"
//  INTERNALERROR_TKEFAILURE = "InternalError.TKEFailure"
//  INTERNALERROR_TAGFAILURE = "InternalError.TagFailure"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INTERNALERROR_UPDATEERROR = "InternalError.UpdateError"
//  INTERNALERROR_VPCFAILURE = "InternalError.VPCFailure"
//  INVALIDFILTER = "InvalidFilter"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_PARSEJSONERROR = "InvalidParameter.ParseJsonError"
//  INVALIDPARAMETERCOMBINATION = "InvalidParameterCombination"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_ACTION = "InvalidParameterValue.Action"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_BUCKETNAME = "InvalidParameterValue.BucketName"
//  INVALIDPARAMETERVALUE_COS = "InvalidParameterValue.Cos"
//  INVALIDPARAMETERVALUE_CREATEERROR = "InvalidParameterValue.CreateError"
//  INVALIDPARAMETERVALUE_DESCRIPTION = "InvalidParameterValue.Description"
//  INVALIDPARAMETERVALUE_GATEWAYID = "InvalidParameterValue.GatewayId"
//  INVALIDPARAMETERVALUE_GATEWAYVERSION = "InvalidParameterValue.GatewayVersion"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_KEYNOTEXIST = "InvalidParameterValue.KeyNotExist"
//  INVALIDPARAMETERVALUE_NAME = "InvalidParameterValue.Name"
//  INVALIDPARAMETERVALUE_OBJECTNAME = "InvalidParameterValue.ObjectName"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_PLUGIN = "InvalidParameterValue.Plugin"
//  INVALIDPARAMETERVALUE_QUERYERROR = "InvalidParameterValue.QueryError"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_SYSTEMPARAMETER = "InvalidParameterValue.SystemParameter"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  INVALIDPARAMETERVALUE_UPDATEERROR = "InvalidParameterValue.UpdateError"
//  INVALIDPARAMETERVALUE_ZIPFILE = "InvalidParameterValue.ZipFile"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_LBDOMAINS = "LimitExceeded.LBDomains"
//  LIMITEXCEEDED_LIMITEXCEEDED = "LimitExceeded.LimitExceeded"
//  MISSINGPARAMETER = "MissingParameter"
//  MISSINGPARAMETER_CREATEERROR = "MissingParameter.CreateError"
//  MISSINGPARAMETER_MISSPARAMETER = "MissingParameter.MissParameter"
//  MISSINGPARAMETER_UPDATEERROR = "MissingParameter.UpdateError"
//  OPERATIONDENIED = "OperationDenied"
//  OPERATIONDENIED_LIMITEXCEEDED = "OperationDenied.LimitExceeded"
//  OPERATIONDENIED_OPERATIONDENIED = "OperationDenied.OperationDenied"
//  REGIONERROR = "RegionError"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTGROUPS = "ResourceInUse.GatewayServiceExistGroups"
//  RESOURCEINUSE_GATEWAYSERVICEEXISTROUTER = "ResourceInUse.GatewayServiceExistRouter"
//  RESOURCEINUSE_GATEWAYSERVICEGROUPEXISTUPSTREAM = "ResourceInUse.GatewayServiceGroupExistUpstream"
//  RESOURCEINUSE_GATEWAYSERVICESOURCEEXISTSERVICE = "ResourceInUse.GatewayServiceSourceExistService"
//  RESOURCEINUSE_INSTANCESEXISTEDINSERVICE = "ResourceInUse.InstancesExistedInService"
//  RESOURCEINUSE_SERVICESEXISTEDINNAMESPACE = "ResourceInUse.ServicesExistedInNamespace"
//  RESOURCEINSUFFICIENT = "ResourceInsufficient"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_CONFIGNOTEXIST = "ResourceNotFound.ConfigNotExist"
//  RESOURCENOTFOUND_FORBIDDEN = "ResourceNotFound.Forbidden"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  RESOURCESSOLDOUT = "ResourcesSoldOut"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_CLSNOTACTIVATED = "UnauthorizedOperation.ClsNotActivated"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
//  UNSUPPORTEDOPERATION_GOVERNANCENOTSUPPORTVISIBLE = "UnsupportedOperation.GovernanceNotSupportVisible"
func (c *Client) ModifyCloudNativeAPIGatewayMCPToolACLWithContext(ctx context.Context, request *ModifyCloudNativeAPIGatewayMCPToolACLRequest) (response *ModifyCloudNativeAPIGatewayMCPToolACLResponse, err error) {
    if request == nil {
        request = NewModifyCloudNativeAPIGatewayMCPToolACLRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPToolACL")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCloudNativeAPIGatewayMCPToolACL require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCloudNativeAPIGatewayMCPToolACLResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCloudNativeAPIGatewayMCPToolStatusRequest() (request *ModifyCloudNativeAPIGatewayMCPToolStatusRequest) {
    request = &ModifyCloudNativeAPIGatewayMCPToolStatusRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPToolStatus")
    
    
    return
}

func NewModifyCloudNativeAPIGatewayMCPToolStatusResponse() (response *ModifyCloudNativeAPIGatewayMCPToolStatusResponse) {
    response = &ModifyCloudNativeAPIGatewayMCPToolStatusResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCloudNativeAPIGatewayMCPToolStatus
// This API is used to modify the online/offline status of an AI Gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayMCPToolStatus(request *ModifyCloudNativeAPIGatewayMCPToolStatusRequest) (response *ModifyCloudNativeAPIGatewayMCPToolStatusResponse, err error) {
    return c.ModifyCloudNativeAPIGatewayMCPToolStatusWithContext(context.Background(), request)
}

// ModifyCloudNativeAPIGatewayMCPToolStatus
// This API is used to modify the online/offline status of an AI Gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewayMCPToolStatusWithContext(ctx context.Context, request *ModifyCloudNativeAPIGatewayMCPToolStatusRequest) (response *ModifyCloudNativeAPIGatewayMCPToolStatusResponse, err error) {
    if request == nil {
        request = NewModifyCloudNativeAPIGatewayMCPToolStatusRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyCloudNativeAPIGatewayMCPToolStatus")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCloudNativeAPIGatewayMCPToolStatus require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCloudNativeAPIGatewayMCPToolStatusResponse()
    err = c.Send(request, response)
    return
}

func NewModifyCloudNativeAPIGatewaySecretKeyRequest() (request *ModifyCloudNativeAPIGatewaySecretKeyRequest) {
    request = &ModifyCloudNativeAPIGatewaySecretKeyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "ModifyCloudNativeAPIGatewaySecretKey")
    
    
    return
}

func NewModifyCloudNativeAPIGatewaySecretKeyResponse() (response *ModifyCloudNativeAPIGatewaySecretKeyResponse) {
    response = &ModifyCloudNativeAPIGatewaySecretKeyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyCloudNativeAPIGatewaySecretKey
// This API is used to modify an AI gateway key.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_BATCHKEYPENDING = "OperationDenied.BatchKeyPending"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewaySecretKey(request *ModifyCloudNativeAPIGatewaySecretKeyRequest) (response *ModifyCloudNativeAPIGatewaySecretKeyResponse, err error) {
    return c.ModifyCloudNativeAPIGatewaySecretKeyWithContext(context.Background(), request)
}

// ModifyCloudNativeAPIGatewaySecretKey
// This API is used to modify an AI gateway key.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_BATCHKEYPENDING = "OperationDenied.BatchKeyPending"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyCloudNativeAPIGatewaySecretKeyWithContext(ctx context.Context, request *ModifyCloudNativeAPIGatewaySecretKeyRequest) (response *ModifyCloudNativeAPIGatewaySecretKeyResponse, err error) {
    if request == nil {
        request = NewModifyCloudNativeAPIGatewaySecretKeyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "ModifyCloudNativeAPIGatewaySecretKey")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyCloudNativeAPIGatewaySecretKey require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyCloudNativeAPIGatewaySecretKeyResponse()
    err = c.Send(request, response)
    return
}

func NewRemoveCloudNativeAPIGatewayConsumerGroupAuthRequest() (request *RemoveCloudNativeAPIGatewayConsumerGroupAuthRequest) {
    request = &RemoveCloudNativeAPIGatewayConsumerGroupAuthRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "RemoveCloudNativeAPIGatewayConsumerGroupAuth")
    
    
    return
}

func NewRemoveCloudNativeAPIGatewayConsumerGroupAuthResponse() (response *RemoveCloudNativeAPIGatewayConsumerGroupAuthResponse) {
    response = &RemoveCloudNativeAPIGatewayConsumerGroupAuthResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RemoveCloudNativeAPIGatewayConsumerGroupAuth
// This API is used to remove a consumer group authorization from a resource (model API / MCP Server).
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) RemoveCloudNativeAPIGatewayConsumerGroupAuth(request *RemoveCloudNativeAPIGatewayConsumerGroupAuthRequest) (response *RemoveCloudNativeAPIGatewayConsumerGroupAuthResponse, err error) {
    return c.RemoveCloudNativeAPIGatewayConsumerGroupAuthWithContext(context.Background(), request)
}

// RemoveCloudNativeAPIGatewayConsumerGroupAuth
// This API is used to remove a consumer group authorization from a resource (model API / MCP Server).
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) RemoveCloudNativeAPIGatewayConsumerGroupAuthWithContext(ctx context.Context, request *RemoveCloudNativeAPIGatewayConsumerGroupAuthRequest) (response *RemoveCloudNativeAPIGatewayConsumerGroupAuthResponse, err error) {
    if request == nil {
        request = NewRemoveCloudNativeAPIGatewayConsumerGroupAuthRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "RemoveCloudNativeAPIGatewayConsumerGroupAuth")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RemoveCloudNativeAPIGatewayConsumerGroupAuth require credential")
    }

    request.SetContext(ctx)
    
    response = NewRemoveCloudNativeAPIGatewayConsumerGroupAuthResponse()
    err = c.Send(request, response)
    return
}

func NewRemoveCloudNativeAPIGatewayConsumerInGroupRequest() (request *RemoveCloudNativeAPIGatewayConsumerInGroupRequest) {
    request = &RemoveCloudNativeAPIGatewayConsumerInGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "RemoveCloudNativeAPIGatewayConsumerInGroup")
    
    
    return
}

func NewRemoveCloudNativeAPIGatewayConsumerInGroupResponse() (response *RemoveCloudNativeAPIGatewayConsumerInGroupResponse) {
    response = &RemoveCloudNativeAPIGatewayConsumerInGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RemoveCloudNativeAPIGatewayConsumerInGroup
// This API is used to remove a consumer from a consumer group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) RemoveCloudNativeAPIGatewayConsumerInGroup(request *RemoveCloudNativeAPIGatewayConsumerInGroupRequest) (response *RemoveCloudNativeAPIGatewayConsumerInGroupResponse, err error) {
    return c.RemoveCloudNativeAPIGatewayConsumerInGroupWithContext(context.Background(), request)
}

// RemoveCloudNativeAPIGatewayConsumerInGroup
// This API is used to remove a consumer from a consumer group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) RemoveCloudNativeAPIGatewayConsumerInGroupWithContext(ctx context.Context, request *RemoveCloudNativeAPIGatewayConsumerInGroupRequest) (response *RemoveCloudNativeAPIGatewayConsumerInGroupResponse, err error) {
    if request == nil {
        request = NewRemoveCloudNativeAPIGatewayConsumerInGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "RemoveCloudNativeAPIGatewayConsumerInGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RemoveCloudNativeAPIGatewayConsumerInGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewRemoveCloudNativeAPIGatewayConsumerInGroupResponse()
    err = c.Send(request, response)
    return
}

func NewRollbackCloudNativeAPIGatewayMCPToolVersionRequest() (request *RollbackCloudNativeAPIGatewayMCPToolVersionRequest) {
    request = &RollbackCloudNativeAPIGatewayMCPToolVersionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "RollbackCloudNativeAPIGatewayMCPToolVersion")
    
    
    return
}

func NewRollbackCloudNativeAPIGatewayMCPToolVersionResponse() (response *RollbackCloudNativeAPIGatewayMCPToolVersionResponse) {
    response = &RollbackCloudNativeAPIGatewayMCPToolVersionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RollbackCloudNativeAPIGatewayMCPToolVersion
// This API is used to modify a cloud-native intelligent gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) RollbackCloudNativeAPIGatewayMCPToolVersion(request *RollbackCloudNativeAPIGatewayMCPToolVersionRequest) (response *RollbackCloudNativeAPIGatewayMCPToolVersionResponse, err error) {
    return c.RollbackCloudNativeAPIGatewayMCPToolVersionWithContext(context.Background(), request)
}

// RollbackCloudNativeAPIGatewayMCPToolVersion
// This API is used to modify a cloud-native intelligent gateway MCP Tool.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) RollbackCloudNativeAPIGatewayMCPToolVersionWithContext(ctx context.Context, request *RollbackCloudNativeAPIGatewayMCPToolVersionRequest) (response *RollbackCloudNativeAPIGatewayMCPToolVersionResponse, err error) {
    if request == nil {
        request = NewRollbackCloudNativeAPIGatewayMCPToolVersionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "RollbackCloudNativeAPIGatewayMCPToolVersion")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RollbackCloudNativeAPIGatewayMCPToolVersion require credential")
    }

    request.SetContext(ctx)
    
    response = NewRollbackCloudNativeAPIGatewayMCPToolVersionResponse()
    err = c.Send(request, response)
    return
}

func NewUnbindCloudNativeAPIGatewaySecretKeyRequest() (request *UnbindCloudNativeAPIGatewaySecretKeyRequest) {
    request = &UnbindCloudNativeAPIGatewaySecretKeyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "UnbindCloudNativeAPIGatewaySecretKey")
    
    
    return
}

func NewUnbindCloudNativeAPIGatewaySecretKeyResponse() (response *UnbindCloudNativeAPIGatewaySecretKeyResponse) {
    response = &UnbindCloudNativeAPIGatewaySecretKeyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UnbindCloudNativeAPIGatewaySecretKey
// This API is used to unbind a key.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_BATCHKEYPENDING = "OperationDenied.BatchKeyPending"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) UnbindCloudNativeAPIGatewaySecretKey(request *UnbindCloudNativeAPIGatewaySecretKeyRequest) (response *UnbindCloudNativeAPIGatewaySecretKeyResponse, err error) {
    return c.UnbindCloudNativeAPIGatewaySecretKeyWithContext(context.Background(), request)
}

// UnbindCloudNativeAPIGatewaySecretKey
// This API is used to unbind a key.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_BATCHKEYPENDING = "OperationDenied.BatchKeyPending"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) UnbindCloudNativeAPIGatewaySecretKeyWithContext(ctx context.Context, request *UnbindCloudNativeAPIGatewaySecretKeyRequest) (response *UnbindCloudNativeAPIGatewaySecretKeyResponse, err error) {
    if request == nil {
        request = NewUnbindCloudNativeAPIGatewaySecretKeyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "UnbindCloudNativeAPIGatewaySecretKey")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UnbindCloudNativeAPIGatewaySecretKey require credential")
    }

    request.SetContext(ctx)
    
    response = NewUnbindCloudNativeAPIGatewaySecretKeyResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateCloudNativeAPIGatewayMCPToolsRequest() (request *UpdateCloudNativeAPIGatewayMCPToolsRequest) {
    request = &UpdateCloudNativeAPIGatewayMCPToolsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("cngw", APIVersion, "UpdateCloudNativeAPIGatewayMCPTools")
    
    
    return
}

func NewUpdateCloudNativeAPIGatewayMCPToolsResponse() (response *UpdateCloudNativeAPIGatewayMCPToolsResponse) {
    response = &UpdateCloudNativeAPIGatewayMCPToolsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateCloudNativeAPIGatewayMCPTools
// This API is used to import MCP Tools parsed from OpenAPI files in batches.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_BATCHKEYPENDING = "OperationDenied.BatchKeyPending"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) UpdateCloudNativeAPIGatewayMCPTools(request *UpdateCloudNativeAPIGatewayMCPToolsRequest) (response *UpdateCloudNativeAPIGatewayMCPToolsResponse, err error) {
    return c.UpdateCloudNativeAPIGatewayMCPToolsWithContext(context.Background(), request)
}

// UpdateCloudNativeAPIGatewayMCPTools
// This API is used to import MCP Tools parsed from OpenAPI files in batches.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_FAILEDOPERATION = "FailedOperation.FailedOperation"
//  FAILEDOPERATION_INTERNALERROR = "FailedOperation.InternalError"
//  FAILEDOPERATION_ROLE = "FailedOperation.Role"
//  FAILEDOPERATION_VPC = "FailedOperation.Vpc"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_QUERYERROR = "InternalError.QueryError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_BADREQUESTFORMAT = "InvalidParameterValue.BadRequestFormat"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  INVALIDPARAMETERVALUE_OPERATIONFAILED = "InvalidParameterValue.OperationFailed"
//  INVALIDPARAMETERVALUE_REGION = "InvalidParameterValue.Region"
//  INVALIDPARAMETERVALUE_RESOURCEALREADYEXIST = "InvalidParameterValue.ResourceAlreadyExist"
//  INVALIDPARAMETERVALUE_SPECIFICATION = "InvalidParameterValue.Specification"
//  INVALIDPARAMETERVALUE_TYPE = "InvalidParameterValue.Type"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED_BATCHKEYPENDING = "OperationDenied.BatchKeyPending"
//  RESOURCENOTFOUND_INSTANCENOTFOUND = "ResourceNotFound.InstanceNotFound"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_CAMNOAUTH = "UnauthorizedOperation.CamNoAuth"
//  UNAUTHORIZEDOPERATION_CAMPASSROLENOTEXIST = "UnauthorizedOperation.CamPassRoleNotExist"
//  UNAUTHORIZEDOPERATION_UIN = "UnauthorizedOperation.Uin"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) UpdateCloudNativeAPIGatewayMCPToolsWithContext(ctx context.Context, request *UpdateCloudNativeAPIGatewayMCPToolsRequest) (response *UpdateCloudNativeAPIGatewayMCPToolsResponse, err error) {
    if request == nil {
        request = NewUpdateCloudNativeAPIGatewayMCPToolsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "cngw", APIVersion, "UpdateCloudNativeAPIGatewayMCPTools")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateCloudNativeAPIGatewayMCPTools require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateCloudNativeAPIGatewayMCPToolsResponse()
    err = c.Send(request, response)
    return
}
