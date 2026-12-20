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

package v20260322

import (
    "context"
    "errors"
    "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/profile"
)

const APIVersion = "2026-03-22"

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


func NewCreateApiKeyRequest() (request *CreateApiKeyRequest) {
    request = &CreateApiKeyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "CreateApiKey")
    
    
    return
}

func NewCreateApiKeyResponse() (response *CreateApiKeyResponse) {
    response = &CreateApiKeyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateApiKey
// Create an API key.
//
// 
//
// Create an API key. The API Key ID will be returned upon success. Specify the platform type, binding method, and initial status.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED = "LimitExceeded"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateApiKey(request *CreateApiKeyRequest) (response *CreateApiKeyResponse, err error) {
    return c.CreateApiKeyWithContext(context.Background(), request)
}

// CreateApiKey
// Create an API key.
//
// 
//
// Create an API key. The API Key ID will be returned upon success. Specify the platform type, binding method, and initial status.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  LIMITEXCEEDED = "LimitExceeded"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateApiKeyWithContext(ctx context.Context, request *CreateApiKeyRequest) (response *CreateApiKeyResponse, err error) {
    if request == nil {
        request = NewCreateApiKeyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "CreateApiKey")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateApiKey require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateApiKeyResponse()
    err = c.Send(request, response)
    return
}

func NewCreateGlossaryRequest() (request *CreateGlossaryRequest) {
    request = &CreateGlossaryRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "CreateGlossary")
    
    
    return
}

func NewCreateGlossaryResponse() (response *CreateGlossaryResponse) {
    response = &CreateGlossaryResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateGlossary
// This API is used to create a termbase. A single user can create up to 50 termbases by default.
//
// 
//
// Create a new translation termbase in this application to map terms from a custom source language to a target language. Return the termbase ID upon success. You can use this ID to carry out other management operations on terminology entries.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateGlossary(request *CreateGlossaryRequest) (response *CreateGlossaryResponse, err error) {
    return c.CreateGlossaryWithContext(context.Background(), request)
}

// CreateGlossary
// This API is used to create a termbase. A single user can create up to 50 termbases by default.
//
// 
//
// Create a new translation termbase in this application to map terms from a custom source language to a target language. Return the termbase ID upon success. You can use this ID to carry out other management operations on terminology entries.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateGlossaryWithContext(ctx context.Context, request *CreateGlossaryRequest) (response *CreateGlossaryResponse, err error) {
    if request == nil {
        request = NewCreateGlossaryRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "CreateGlossary")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateGlossary require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateGlossaryResponse()
    err = c.Send(request, response)
    return
}

func NewCreateGlossaryEntriesRequest() (request *CreateGlossaryEntriesRequest) {
    request = &CreateGlossaryEntriesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "CreateGlossaryEntries")
    
    
    return
}

func NewCreateGlossaryEntriesResponse() (response *CreateGlossaryEntriesResponse) {
    response = &CreateGlossaryEntriesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateGlossaryEntries
// Batch create terminology entries.
//
// 
//
// Batch create terminology entries in a specified termbase. Up to 100 entries can be created at a time.
//
// A termbase can contain up to 10,000 term pairs by default.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_GLOSSARYNOTFOUND = "ResourceNotFound.GlossaryNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateGlossaryEntries(request *CreateGlossaryEntriesRequest) (response *CreateGlossaryEntriesResponse, err error) {
    return c.CreateGlossaryEntriesWithContext(context.Background(), request)
}

// CreateGlossaryEntries
// Batch create terminology entries.
//
// 
//
// Batch create terminology entries in a specified termbase. Up to 100 entries can be created at a time.
//
// A termbase can contain up to 10,000 term pairs by default.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_GLOSSARYNOTFOUND = "ResourceNotFound.GlossaryNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateGlossaryEntriesWithContext(ctx context.Context, request *CreateGlossaryEntriesRequest) (response *CreateGlossaryEntriesResponse, err error) {
    if request == nil {
        request = NewCreateGlossaryEntriesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "CreateGlossaryEntries")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateGlossaryEntries require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateGlossaryEntriesResponse()
    err = c.Send(request, response)
    return
}

func NewCreateTokenPlanApiKeysRequest() (request *CreateTokenPlanApiKeysRequest) {
    request = &CreateTokenPlanApiKeysRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "CreateTokenPlanApiKeys")
    
    
    return
}

func NewCreateTokenPlanApiKeysResponse() (response *CreateTokenPlanApiKeysResponse) {
    response = &CreateTokenPlanApiKeysResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateTokenPlanApiKeys
// This API is used to create TokenPlan API keys in batches.
//
// 
//
// Import a name prefix and quantity to automatically generate names in the `{Api Key Name}-{serial number}` format (for example, aaa-1, aaa-2). Duplicate names are allowed. Partial success is supported for up to 100 entries.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateTokenPlanApiKeys(request *CreateTokenPlanApiKeysRequest) (response *CreateTokenPlanApiKeysResponse, err error) {
    return c.CreateTokenPlanApiKeysWithContext(context.Background(), request)
}

// CreateTokenPlanApiKeys
// This API is used to create TokenPlan API keys in batches.
//
// 
//
// Import a name prefix and quantity to automatically generate names in the `{Api Key Name}-{serial number}` format (for example, aaa-1, aaa-2). Duplicate names are allowed. Partial success is supported for up to 100 entries.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateTokenPlanApiKeysWithContext(ctx context.Context, request *CreateTokenPlanApiKeysRequest) (response *CreateTokenPlanApiKeysResponse, err error) {
    if request == nil {
        request = NewCreateTokenPlanApiKeysRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "CreateTokenPlanApiKeys")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateTokenPlanApiKeys require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateTokenPlanApiKeysResponse()
    err = c.Send(request, response)
    return
}

func NewCreateTokenPlanTeamOrderAndBuyRequest() (request *CreateTokenPlanTeamOrderAndBuyRequest) {
    request = &CreateTokenPlanTeamOrderAndBuyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "CreateTokenPlanTeamOrderAndBuy")
    
    
    return
}

func NewCreateTokenPlanTeamOrderAndBuyResponse() (response *CreateTokenPlanTeamOrderAndBuyResponse) {
    response = &CreateTokenPlanTeamOrderAndBuyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateTokenPlanTeamOrderAndBuy
// Purchase a package (reactivating an expired package renewal is also implemented through this API, and the expired package teamId is required. Note: after the renewal is successful, the total cycle count (TotalCycles) of the package will include historical cycles. The actual effective cycle of the package is based on the effective time (StartTime) and expiration time (ExpireTime)).
//
// 
//
// Initiate an order for a TokenPlan package and complete payment. Return the order ID and associated sub-orders and resource information upon success.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateTokenPlanTeamOrderAndBuy(request *CreateTokenPlanTeamOrderAndBuyRequest) (response *CreateTokenPlanTeamOrderAndBuyResponse, err error) {
    return c.CreateTokenPlanTeamOrderAndBuyWithContext(context.Background(), request)
}

// CreateTokenPlanTeamOrderAndBuy
// Purchase a package (reactivating an expired package renewal is also implemented through this API, and the expired package teamId is required. Note: after the renewal is successful, the total cycle count (TotalCycles) of the package will include historical cycles. The actual effective cycle of the package is based on the effective time (StartTime) and expiration time (ExpireTime)).
//
// 
//
// Initiate an order for a TokenPlan package and complete payment. Return the order ID and associated sub-orders and resource information upon success.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) CreateTokenPlanTeamOrderAndBuyWithContext(ctx context.Context, request *CreateTokenPlanTeamOrderAndBuyRequest) (response *CreateTokenPlanTeamOrderAndBuyResponse, err error) {
    if request == nil {
        request = NewCreateTokenPlanTeamOrderAndBuyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "CreateTokenPlanTeamOrderAndBuy")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateTokenPlanTeamOrderAndBuy require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateTokenPlanTeamOrderAndBuyResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteApiKeyRequest() (request *DeleteApiKeyRequest) {
    request = &DeleteApiKeyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DeleteApiKey")
    
    
    return
}

func NewDeleteApiKeyResponse() (response *DeleteApiKeyResponse) {
    response = &DeleteApiKeyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteApiKey
// Delete the specified API key and clean up associated model binding relationships.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteApiKey(request *DeleteApiKeyRequest) (response *DeleteApiKeyResponse, err error) {
    return c.DeleteApiKeyWithContext(context.Background(), request)
}

// DeleteApiKey
// Delete the specified API key and clean up associated model binding relationships.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteApiKeyWithContext(ctx context.Context, request *DeleteApiKeyRequest) (response *DeleteApiKeyResponse, err error) {
    if request == nil {
        request = NewDeleteApiKeyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DeleteApiKey")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteApiKey require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteApiKeyResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteEndpointRequest() (request *DeleteEndpointRequest) {
    request = &DeleteEndpointRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DeleteEndpoint")
    
    
    return
}

func NewDeleteEndpointResponse() (response *DeleteEndpointResponse) {
    response = &DeleteEndpointResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteEndpoint
// This API is used to delete an inference service.
//
// 
//
// This API is used to delete a specified reasoning server endpoint. This operation is irreversible. After calling the API, if the corresponding endpoint cannot be queried through the DescribeEndpoint API, it indicates successful deletion.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_ENDPOINTNOTFOUND = "ResourceNotFound.EndpointNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteEndpoint(request *DeleteEndpointRequest) (response *DeleteEndpointResponse, err error) {
    return c.DeleteEndpointWithContext(context.Background(), request)
}

// DeleteEndpoint
// This API is used to delete an inference service.
//
// 
//
// This API is used to delete a specified reasoning server endpoint. This operation is irreversible. After calling the API, if the corresponding endpoint cannot be queried through the DescribeEndpoint API, it indicates successful deletion.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_ENDPOINTNOTFOUND = "ResourceNotFound.EndpointNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteEndpointWithContext(ctx context.Context, request *DeleteEndpointRequest) (response *DeleteEndpointResponse, err error) {
    if request == nil {
        request = NewDeleteEndpointRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DeleteEndpoint")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteEndpoint require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteEndpointResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteGlossaryRequest() (request *DeleteGlossaryRequest) {
    request = &DeleteGlossaryRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DeleteGlossary")
    
    
    return
}

func NewDeleteGlossaryResponse() (response *DeleteGlossaryResponse) {
    response = &DeleteGlossaryResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteGlossary
// Delete a termbase.
//
// 
//
// Deletes a specified Termbase and all its terminology entries. The deletion is idempotent and returns success for a non-existing Termbase. After calling the API, if the corresponding Termbase cannot be queried through the DescribeGlossaries API, it indicates successful deletion.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteGlossary(request *DeleteGlossaryRequest) (response *DeleteGlossaryResponse, err error) {
    return c.DeleteGlossaryWithContext(context.Background(), request)
}

// DeleteGlossary
// Delete a termbase.
//
// 
//
// Deletes a specified Termbase and all its terminology entries. The deletion is idempotent and returns success for a non-existing Termbase. After calling the API, if the corresponding Termbase cannot be queried through the DescribeGlossaries API, it indicates successful deletion.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteGlossaryWithContext(ctx context.Context, request *DeleteGlossaryRequest) (response *DeleteGlossaryResponse, err error) {
    if request == nil {
        request = NewDeleteGlossaryRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DeleteGlossary")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteGlossary require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteGlossaryResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteGlossaryEntriesRequest() (request *DeleteGlossaryEntriesRequest) {
    request = &DeleteGlossaryEntriesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DeleteGlossaryEntries")
    
    
    return
}

func NewDeleteGlossaryEntriesResponse() (response *DeleteGlossaryEntriesResponse) {
    response = &DeleteGlossaryEntriesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteGlossaryEntries
// Delete terminology entries in batches.
//
// 
//
// Delete terminology entries in batches under a specified termbase. Delete up to 200 entries at a time. If the termbase does not exist or is not within this application, a ResourceNotFound error is returned.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_GLOSSARYNOTFOUND = "ResourceNotFound.GlossaryNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteGlossaryEntries(request *DeleteGlossaryEntriesRequest) (response *DeleteGlossaryEntriesResponse, err error) {
    return c.DeleteGlossaryEntriesWithContext(context.Background(), request)
}

// DeleteGlossaryEntries
// Delete terminology entries in batches.
//
// 
//
// Delete terminology entries in batches under a specified termbase. Delete up to 200 entries at a time. If the termbase does not exist or is not within this application, a ResourceNotFound error is returned.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_GLOSSARYNOTFOUND = "ResourceNotFound.GlossaryNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteGlossaryEntriesWithContext(ctx context.Context, request *DeleteGlossaryEntriesRequest) (response *DeleteGlossaryEntriesResponse, err error) {
    if request == nil {
        request = NewDeleteGlossaryEntriesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DeleteGlossaryEntries")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteGlossaryEntries require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteGlossaryEntriesResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteTokenPlanApiKeyRequest() (request *DeleteTokenPlanApiKeyRequest) {
    request = &DeleteTokenPlanApiKeyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DeleteTokenPlanApiKey")
    
    
    return
}

func NewDeleteTokenPlanApiKeyResponse() (response *DeleteTokenPlanApiKeyResponse) {
    response = &DeleteTokenPlanApiKeyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteTokenPlanApiKey
// Delete the TokenPlan API key.
//
// 
//
// Simultaneously delete the limit center sub-limit package and notify the Notification Gateway to purge cache.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteTokenPlanApiKey(request *DeleteTokenPlanApiKeyRequest) (response *DeleteTokenPlanApiKeyResponse, err error) {
    return c.DeleteTokenPlanApiKeyWithContext(context.Background(), request)
}

// DeleteTokenPlanApiKey
// Delete the TokenPlan API key.
//
// 
//
// Simultaneously delete the limit center sub-limit package and notify the Notification Gateway to purge cache.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DeleteTokenPlanApiKeyWithContext(ctx context.Context, request *DeleteTokenPlanApiKeyRequest) (response *DeleteTokenPlanApiKeyResponse, err error) {
    if request == nil {
        request = NewDeleteTokenPlanApiKeyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DeleteTokenPlanApiKey")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteTokenPlanApiKey require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteTokenPlanApiKeyResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeApiKeyRequest() (request *DescribeApiKeyRequest) {
    request = &DescribeApiKeyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DescribeApiKey")
    
    
    return
}

func NewDescribeApiKeyResponse() (response *DescribeApiKeyResponse) {
    response = &DescribeApiKeyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeApiKey
// This API is used to query the details of an API key by API Key ID or key value and return the plaintext key. You need to import at least one of ApiKeyId and ApiKey, preferentially use ApiKeyId.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeApiKey(request *DescribeApiKeyRequest) (response *DescribeApiKeyResponse, err error) {
    return c.DescribeApiKeyWithContext(context.Background(), request)
}

// DescribeApiKey
// This API is used to query the details of an API key by API Key ID or key value and return the plaintext key. You need to import at least one of ApiKeyId and ApiKey, preferentially use ApiKeyId.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeApiKeyWithContext(ctx context.Context, request *DescribeApiKeyRequest) (response *DescribeApiKeyResponse, err error) {
    if request == nil {
        request = NewDescribeApiKeyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DescribeApiKey")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeApiKey require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeApiKeyResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeApiKeyListRequest() (request *DescribeApiKeyListRequest) {
    request = &DescribeApiKeyListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DescribeApiKeyList")
    
    
    return
}

func NewDescribeApiKeyListResponse() (response *DescribeApiKeyListResponse) {
    response = &DescribeApiKeyListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeApiKeyList
// Query the API key list.
//
// 
//
// This API is used to check the current user's API key list with masking display of key values. Pagination, filtering, and sorting are supported.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeApiKeyList(request *DescribeApiKeyListRequest) (response *DescribeApiKeyListResponse, err error) {
    return c.DescribeApiKeyListWithContext(context.Background(), request)
}

// DescribeApiKeyList
// Query the API key list.
//
// 
//
// This API is used to check the current user's API key list with masking display of key values. Pagination, filtering, and sorting are supported.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeApiKeyListWithContext(ctx context.Context, request *DescribeApiKeyListRequest) (response *DescribeApiKeyListResponse, err error) {
    if request == nil {
        request = NewDescribeApiKeyListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DescribeApiKeyList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeApiKeyList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeApiKeyListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEndpointRequest() (request *DescribeEndpointRequest) {
    request = &DescribeEndpointRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DescribeEndpoint")
    
    
    return
}

func NewDescribeEndpointResponse() (response *DescribeEndpointResponse) {
    response = &DescribeEndpointResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEndpoint
// Query inference service details.
//
// 
//
// This API is used to query detailed information of an inference service by its ID, including billing information, free quota, and API call address.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_ENDPOINTNOTFOUND = "ResourceNotFound.EndpointNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeEndpoint(request *DescribeEndpointRequest) (response *DescribeEndpointResponse, err error) {
    return c.DescribeEndpointWithContext(context.Background(), request)
}

// DescribeEndpoint
// Query inference service details.
//
// 
//
// This API is used to query detailed information of an inference service by its ID, including billing information, free quota, and API call address.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_ENDPOINTNOTFOUND = "ResourceNotFound.EndpointNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeEndpointWithContext(ctx context.Context, request *DescribeEndpointRequest) (response *DescribeEndpointResponse, err error) {
    if request == nil {
        request = NewDescribeEndpointRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DescribeEndpoint")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEndpoint require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEndpointResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeGlossariesRequest() (request *DescribeGlossariesRequest) {
    request = &DescribeGlossariesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DescribeGlossaries")
    
    
    return
}

func NewDescribeGlossariesResponse() (response *DescribeGlossariesResponse) {
    response = &DescribeGlossariesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeGlossaries
// Query the terminology repository list.
//
// 
//
// Query the termbase list under this application. Pagination, filtering, and sorting are supported.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeGlossaries(request *DescribeGlossariesRequest) (response *DescribeGlossariesResponse, err error) {
    return c.DescribeGlossariesWithContext(context.Background(), request)
}

// DescribeGlossaries
// Query the terminology repository list.
//
// 
//
// Query the termbase list under this application. Pagination, filtering, and sorting are supported.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeGlossariesWithContext(ctx context.Context, request *DescribeGlossariesRequest) (response *DescribeGlossariesResponse, err error) {
    if request == nil {
        request = NewDescribeGlossariesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DescribeGlossaries")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeGlossaries require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeGlossariesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeGlossaryEntriesRequest() (request *DescribeGlossaryEntriesRequest) {
    request = &DescribeGlossaryEntriesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DescribeGlossaryEntries")
    
    
    return
}

func NewDescribeGlossaryEntriesResponse() (response *DescribeGlossaryEntriesResponse) {
    response = &DescribeGlossaryEntriesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeGlossaryEntries
// Query the terminology entry list.
//
// 
//
// Query specified terminology entries in a termbase. Pagination is supported.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_GLOSSARYNOTFOUND = "ResourceNotFound.GlossaryNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeGlossaryEntries(request *DescribeGlossaryEntriesRequest) (response *DescribeGlossaryEntriesResponse, err error) {
    return c.DescribeGlossaryEntriesWithContext(context.Background(), request)
}

// DescribeGlossaryEntries
// Query the terminology entry list.
//
// 
//
// Query specified terminology entries in a termbase. Pagination is supported.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_GLOSSARYNOTFOUND = "ResourceNotFound.GlossaryNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeGlossaryEntriesWithContext(ctx context.Context, request *DescribeGlossaryEntriesRequest) (response *DescribeGlossaryEntriesResponse, err error) {
    if request == nil {
        request = NewDescribeGlossaryEntriesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DescribeGlossaryEntries")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeGlossaryEntries require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeGlossaryEntriesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeModelCapabilityListRequest() (request *DescribeModelCapabilityListRequest) {
    request = &DescribeModelCapabilityListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DescribeModelCapabilityList")
    
    
    return
}

func NewDescribeModelCapabilityListResponse() (response *DescribeModelCapabilityListResponse) {
    response = &DescribeModelCapabilityListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeModelCapabilityList
// Queries the model capability list.
//
// 
//
// This API is used to query the ability list of all models or a specified model with pagination.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeModelCapabilityList(request *DescribeModelCapabilityListRequest) (response *DescribeModelCapabilityListResponse, err error) {
    return c.DescribeModelCapabilityListWithContext(context.Background(), request)
}

// DescribeModelCapabilityList
// Queries the model capability list.
//
// 
//
// This API is used to query the ability list of all models or a specified model with pagination.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeModelCapabilityListWithContext(ctx context.Context, request *DescribeModelCapabilityListRequest) (response *DescribeModelCapabilityListResponse, err error) {
    if request == nil {
        request = NewDescribeModelCapabilityListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DescribeModelCapabilityList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeModelCapabilityList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeModelCapabilityListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeModelEndpointListRequest() (request *DescribeModelEndpointListRequest) {
    request = &DescribeModelEndpointListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DescribeModelEndpointList")
    
    
    return
}

func NewDescribeModelEndpointListResponse() (response *DescribeModelEndpointListResponse) {
    response = &DescribeModelEndpointListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeModelEndpointList
// This API is used to query the model access point list.
//
// 
//
// Display an overview of access points for all online text type models based on the model, support conditional filtering by status, billing mode, and Create Source, and use Offset/Limit for pagination.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_LIMIT = "InvalidParameter.Limit"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeModelEndpointList(request *DescribeModelEndpointListRequest) (response *DescribeModelEndpointListResponse, err error) {
    return c.DescribeModelEndpointListWithContext(context.Background(), request)
}

// DescribeModelEndpointList
// This API is used to query the model access point list.
//
// 
//
// Display an overview of access points for all online text type models based on the model, support conditional filtering by status, billing mode, and Create Source, and use Offset/Limit for pagination.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_LIMIT = "InvalidParameter.Limit"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeModelEndpointListWithContext(ctx context.Context, request *DescribeModelEndpointListRequest) (response *DescribeModelEndpointListResponse, err error) {
    if request == nil {
        request = NewDescribeModelEndpointListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DescribeModelEndpointList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeModelEndpointList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeModelEndpointListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeModelListRequest() (request *DescribeModelListRequest) {
    request = &DescribeModelListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DescribeModelList")
    
    
    return
}

func NewDescribeModelListResponse() (response *DescribeModelListResponse) {
    response = &DescribeModelListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeModelList
// Queries the model list.
//
// 
//
// Support filtering by model ID, model name, and other conditions, with pagination and sorting.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeModelList(request *DescribeModelListRequest) (response *DescribeModelListResponse, err error) {
    return c.DescribeModelListWithContext(context.Background(), request)
}

// DescribeModelList
// Queries the model list.
//
// 
//
// Support filtering by model ID, model name, and other conditions, with pagination and sorting.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeModelListWithContext(ctx context.Context, request *DescribeModelListRequest) (response *DescribeModelListResponse, err error) {
    if request == nil {
        request = NewDescribeModelListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DescribeModelList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeModelList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeModelListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeModelQuotaRequest() (request *DescribeModelQuotaRequest) {
    request = &DescribeModelQuotaRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DescribeModelQuota")
    
    
    return
}

func NewDescribeModelQuotaResponse() (response *DescribeModelQuotaResponse) {
    response = &DescribeModelQuotaResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeModelQuota
// Query the TPM and QPM quota upper limits of a specified model.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_MODELNOTFOUND = "ResourceNotFound.ModelNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeModelQuota(request *DescribeModelQuotaRequest) (response *DescribeModelQuotaResponse, err error) {
    return c.DescribeModelQuotaWithContext(context.Background(), request)
}

// DescribeModelQuota
// Query the TPM and QPM quota upper limits of a specified model.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_MODELNOTFOUND = "ResourceNotFound.ModelNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeModelQuotaWithContext(ctx context.Context, request *DescribeModelQuotaRequest) (response *DescribeModelQuotaResponse, err error) {
    if request == nil {
        request = NewDescribeModelQuotaRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DescribeModelQuota")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeModelQuota require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeModelQuotaResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTokenPlanRequest() (request *DescribeTokenPlanRequest) {
    request = &DescribeTokenPlanRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DescribeTokenPlan")
    
    
    return
}

func NewDescribeTokenPlanResponse() (response *DescribeTokenPlanResponse) {
    response = &DescribeTokenPlanResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTokenPlan
// Query the TokenPlan package details.
//
// 
//
// Return the package basic info and the remaining quota of the package.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeTokenPlan(request *DescribeTokenPlanRequest) (response *DescribeTokenPlanResponse, err error) {
    return c.DescribeTokenPlanWithContext(context.Background(), request)
}

// DescribeTokenPlan
// Query the TokenPlan package details.
//
// 
//
// Return the package basic info and the remaining quota of the package.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeTokenPlanWithContext(ctx context.Context, request *DescribeTokenPlanRequest) (response *DescribeTokenPlanResponse, err error) {
    if request == nil {
        request = NewDescribeTokenPlanRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DescribeTokenPlan")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTokenPlan require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTokenPlanResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTokenPlanApiKeyRequest() (request *DescribeTokenPlanApiKeyRequest) {
    request = &DescribeTokenPlanApiKeyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DescribeTokenPlanApiKey")
    
    
    return
}

func NewDescribeTokenPlanApiKeyResponse() (response *DescribeTokenPlanApiKeyResponse) {
    response = &DescribeTokenPlanApiKeyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTokenPlanApiKey
// Query TokenPlan APIKey details.
//
// 
//
// Return the complete APIKey information (including the plaintext key) and the remaining quota of the sub-quota package.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeTokenPlanApiKey(request *DescribeTokenPlanApiKeyRequest) (response *DescribeTokenPlanApiKeyResponse, err error) {
    return c.DescribeTokenPlanApiKeyWithContext(context.Background(), request)
}

// DescribeTokenPlanApiKey
// Query TokenPlan APIKey details.
//
// 
//
// Return the complete APIKey information (including the plaintext key) and the remaining quota of the sub-quota package.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeTokenPlanApiKeyWithContext(ctx context.Context, request *DescribeTokenPlanApiKeyRequest) (response *DescribeTokenPlanApiKeyResponse, err error) {
    if request == nil {
        request = NewDescribeTokenPlanApiKeyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DescribeTokenPlanApiKey")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTokenPlanApiKey require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTokenPlanApiKeyResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTokenPlanApiKeyListRequest() (request *DescribeTokenPlanApiKeyListRequest) {
    request = &DescribeTokenPlanApiKeyListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DescribeTokenPlanApiKeyList")
    
    
    return
}

func NewDescribeTokenPlanApiKeyListResponse() (response *DescribeTokenPlanApiKeyListResponse) {
    response = &DescribeTokenPlanApiKeyListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTokenPlanApiKeyList
// Query the list of Token Plan API keys.
//
// 
//
// Returns the API key list under a specified package. Keys are masked. Root accounts can view all keys, while sub-accounts can only view keys created by themselves.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeTokenPlanApiKeyList(request *DescribeTokenPlanApiKeyListRequest) (response *DescribeTokenPlanApiKeyListResponse, err error) {
    return c.DescribeTokenPlanApiKeyListWithContext(context.Background(), request)
}

// DescribeTokenPlanApiKeyList
// Query the list of Token Plan API keys.
//
// 
//
// Returns the API key list under a specified package. Keys are masked. Root accounts can view all keys, while sub-accounts can only view keys created by themselves.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeTokenPlanApiKeyListWithContext(ctx context.Context, request *DescribeTokenPlanApiKeyListRequest) (response *DescribeTokenPlanApiKeyListResponse, err error) {
    if request == nil {
        request = NewDescribeTokenPlanApiKeyListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DescribeTokenPlanApiKeyList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTokenPlanApiKeyList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTokenPlanApiKeyListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTokenPlanApiKeySecretRequest() (request *DescribeTokenPlanApiKeySecretRequest) {
    request = &DescribeTokenPlanApiKeySecretRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DescribeTokenPlanApiKeySecret")
    
    
    return
}

func NewDescribeTokenPlanApiKeySecretResponse() (response *DescribeTokenPlanApiKeySecretResponse) {
    response = &DescribeTokenPlanApiKeySecretResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTokenPlanApiKeySecret
// Query the TokenPlan APIKey (plaintext).
//
// 
//
// Return the plaintext key value of the designated APIKey. Keep it safe.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeTokenPlanApiKeySecret(request *DescribeTokenPlanApiKeySecretRequest) (response *DescribeTokenPlanApiKeySecretResponse, err error) {
    return c.DescribeTokenPlanApiKeySecretWithContext(context.Background(), request)
}

// DescribeTokenPlanApiKeySecret
// Query the TokenPlan APIKey (plaintext).
//
// 
//
// Return the plaintext key value of the designated APIKey. Keep it safe.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeTokenPlanApiKeySecretWithContext(ctx context.Context, request *DescribeTokenPlanApiKeySecretRequest) (response *DescribeTokenPlanApiKeySecretResponse, err error) {
    if request == nil {
        request = NewDescribeTokenPlanApiKeySecretRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DescribeTokenPlanApiKeySecret")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTokenPlanApiKeySecret require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTokenPlanApiKeySecretResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTokenPlanApiKeyUsageDetailRequest() (request *DescribeTokenPlanApiKeyUsageDetailRequest) {
    request = &DescribeTokenPlanApiKeyUsageDetailRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DescribeTokenPlanApiKeyUsageDetail")
    
    
    return
}

func NewDescribeTokenPlanApiKeyUsageDetailResponse() (response *DescribeTokenPlanApiKeyUsageDetailResponse) {
    response = &DescribeTokenPlanApiKeyUsageDetailResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTokenPlanApiKeyUsageDetail
// Query the API call details of TokenPlan APIKey.
//
// 
//
// This API is used to query call details under a package from CLS log service, filter by team_id, and support cursor-based pagination.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeTokenPlanApiKeyUsageDetail(request *DescribeTokenPlanApiKeyUsageDetailRequest) (response *DescribeTokenPlanApiKeyUsageDetailResponse, err error) {
    return c.DescribeTokenPlanApiKeyUsageDetailWithContext(context.Background(), request)
}

// DescribeTokenPlanApiKeyUsageDetail
// Query the API call details of TokenPlan APIKey.
//
// 
//
// This API is used to query call details under a package from CLS log service, filter by team_id, and support cursor-based pagination.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeTokenPlanApiKeyUsageDetailWithContext(ctx context.Context, request *DescribeTokenPlanApiKeyUsageDetailRequest) (response *DescribeTokenPlanApiKeyUsageDetailResponse, err error) {
    if request == nil {
        request = NewDescribeTokenPlanApiKeyUsageDetailRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DescribeTokenPlanApiKeyUsageDetail")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTokenPlanApiKeyUsageDetail require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTokenPlanApiKeyUsageDetailResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTokenPlanListRequest() (request *DescribeTokenPlanListRequest) {
    request = &DescribeTokenPlanListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DescribeTokenPlanList")
    
    
    return
}

func NewDescribeTokenPlanListResponse() (response *DescribeTokenPlanListResponse) {
    response = &DescribeTokenPlanListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTokenPlanList
// Query the list of TokenPlan package options.
//
// 
//
// Supports pagination, filtering, and sorting. Root accounts can view all packages, while sub-accounts can only view packages created by themselves. Returned results include the main limit package details associated with each package in the limit center.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) DescribeTokenPlanList(request *DescribeTokenPlanListRequest) (response *DescribeTokenPlanListResponse, err error) {
    return c.DescribeTokenPlanListWithContext(context.Background(), request)
}

// DescribeTokenPlanList
// Query the list of TokenPlan package options.
//
// 
//
// Supports pagination, filtering, and sorting. Root accounts can view all packages, while sub-accounts can only view packages created by themselves. Returned results include the main limit package details associated with each package in the limit center.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) DescribeTokenPlanListWithContext(ctx context.Context, request *DescribeTokenPlanListRequest) (response *DescribeTokenPlanListResponse, err error) {
    if request == nil {
        request = NewDescribeTokenPlanListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DescribeTokenPlanList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTokenPlanList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTokenPlanListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTokenPlanPersonalPackageRequest() (request *DescribeTokenPlanPersonalPackageRequest) {
    request = &DescribeTokenPlanPersonalPackageRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DescribeTokenPlanPersonalPackage")
    
    
    return
}

func NewDescribeTokenPlanPersonalPackageResponse() (response *DescribeTokenPlanPersonalPackageResponse) {
    response = &DescribeTokenPlanPersonalPackageResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTokenPlanPersonalPackage
// Query the details of a personal edition plan.
//
// 
//
// Queries the status, limit, and renewal information of the personal edition Token Plan package for a specified product type.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeTokenPlanPersonalPackage(request *DescribeTokenPlanPersonalPackageRequest) (response *DescribeTokenPlanPersonalPackageResponse, err error) {
    return c.DescribeTokenPlanPersonalPackageWithContext(context.Background(), request)
}

// DescribeTokenPlanPersonalPackage
// Query the details of a personal edition plan.
//
// 
//
// Queries the status, limit, and renewal information of the personal edition Token Plan package for a specified product type.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeTokenPlanPersonalPackageWithContext(ctx context.Context, request *DescribeTokenPlanPersonalPackageRequest) (response *DescribeTokenPlanPersonalPackageResponse, err error) {
    if request == nil {
        request = NewDescribeTokenPlanPersonalPackageRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DescribeTokenPlanPersonalPackage")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTokenPlanPersonalPackage require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTokenPlanPersonalPackageResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeUsageRankListRequest() (request *DescribeUsageRankListRequest) {
    request = &DescribeUsageRankListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "DescribeUsageRankList")
    
    
    return
}

func NewDescribeUsageRankListResponse() (response *DescribeUsageRankListResponse) {
    response = &DescribeUsageRankListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeUsageRankList
// Query the usage ranking list.
//
// 
//
// Metric type
//
// - `tokens` (default): Token usage statistics. Supports Dimension = apikey / endpoint / model.
//
// Returned metrics: TotalToken (total) / InputTotalToken (input) / OutputTotalToken (output) / CacheTotalToken (read cache).
//
// - `search`: Online search usage statistics. Supports Dimension = apikey / endpoint / model.
//
// Returns metrics: SearchRequestCount (search request count) / SearchCount (search engine call count).
//
// - `apikey_usage`: APIKey anchored usage statistics (unfolded by model or access point under an APIKey). Supports Dimension = endpoint / model.
//
// Returned metrics: TotalToken (total tokens) / InputTotalToken (input tokens) / OutputTotalToken (output tokens) / CacheTotalToken (read cache) / RequestCount (request count) / SuccessCount (number of successes).
//
// 
//
// content
//
// -The MetricType field is used to switch metric families, and the response echoes back MetricType and MetricKeys.
//
// -TotalStats: The aggregated value of all objects within the time window.
//
// -PageStats: The aggregated value of the entire segment of objects on the current page.
//
// - TopList: A list of objects sorted by MetricKeys[0] in descending order, including the aggregated value for the entire period and the curve at each time point.
//
// error code that may be returned:
//  INTERNALERROR_BARADERROR = "InternalError.BaradError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_PERIODEXCEEDSSPAN = "InvalidParameter.PeriodExceedsSpan"
//  INVALIDPARAMETER_PERIODTOOFINEFORDATA = "InvalidParameter.PeriodTooFineForData"
//  INVALIDPARAMETER_TOOMANYOBJECTS = "InvalidParameter.TooManyObjects"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeUsageRankList(request *DescribeUsageRankListRequest) (response *DescribeUsageRankListResponse, err error) {
    return c.DescribeUsageRankListWithContext(context.Background(), request)
}

// DescribeUsageRankList
// Query the usage ranking list.
//
// 
//
// Metric type
//
// - `tokens` (default): Token usage statistics. Supports Dimension = apikey / endpoint / model.
//
// Returned metrics: TotalToken (total) / InputTotalToken (input) / OutputTotalToken (output) / CacheTotalToken (read cache).
//
// - `search`: Online search usage statistics. Supports Dimension = apikey / endpoint / model.
//
// Returns metrics: SearchRequestCount (search request count) / SearchCount (search engine call count).
//
// - `apikey_usage`: APIKey anchored usage statistics (unfolded by model or access point under an APIKey). Supports Dimension = endpoint / model.
//
// Returned metrics: TotalToken (total tokens) / InputTotalToken (input tokens) / OutputTotalToken (output tokens) / CacheTotalToken (read cache) / RequestCount (request count) / SuccessCount (number of successes).
//
// 
//
// content
//
// -The MetricType field is used to switch metric families, and the response echoes back MetricType and MetricKeys.
//
// -TotalStats: The aggregated value of all objects within the time window.
//
// -PageStats: The aggregated value of the entire segment of objects on the current page.
//
// - TopList: A list of objects sorted by MetricKeys[0] in descending order, including the aggregated value for the entire period and the curve at each time point.
//
// error code that may be returned:
//  INTERNALERROR_BARADERROR = "InternalError.BaradError"
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETER_PERIODEXCEEDSSPAN = "InvalidParameter.PeriodExceedsSpan"
//  INVALIDPARAMETER_PERIODTOOFINEFORDATA = "InvalidParameter.PeriodTooFineForData"
//  INVALIDPARAMETER_TOOMANYOBJECTS = "InvalidParameter.TooManyObjects"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) DescribeUsageRankListWithContext(ctx context.Context, request *DescribeUsageRankListRequest) (response *DescribeUsageRankListResponse, err error) {
    if request == nil {
        request = NewDescribeUsageRankListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "DescribeUsageRankList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeUsageRankList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeUsageRankListResponse()
    err = c.Send(request, response)
    return
}

func NewModifyApiKeyBindingsRequest() (request *ModifyApiKeyBindingsRequest) {
    request = &ModifyApiKeyBindingsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "ModifyApiKeyBindings")
    
    
    return
}

func NewModifyApiKeyBindingsResponse() (response *ModifyApiKeyBindingsResponse) {
    response = &ModifyApiKeyBindingsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyApiKeyBindings
// Update API key binding.
//
// 
//
// Update the binding relationship and binding type of an API key. When BindType is all, Bindings must be empty. When BindType includes custom, Bindings is the bound list.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyApiKeyBindings(request *ModifyApiKeyBindingsRequest) (response *ModifyApiKeyBindingsResponse, err error) {
    return c.ModifyApiKeyBindingsWithContext(context.Background(), request)
}

// ModifyApiKeyBindings
// Update API key binding.
//
// 
//
// Update the binding relationship and binding type of an API key. When BindType is all, Bindings must be empty. When BindType includes custom, Bindings is the bound list.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyApiKeyBindingsWithContext(ctx context.Context, request *ModifyApiKeyBindingsRequest) (response *ModifyApiKeyBindingsResponse, err error) {
    if request == nil {
        request = NewModifyApiKeyBindingsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "ModifyApiKeyBindings")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyApiKeyBindings require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyApiKeyBindingsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyApiKeyInfoRequest() (request *ModifyApiKeyInfoRequest) {
    request = &ModifyApiKeyInfoRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "ModifyApiKeyInfo")
    
    
    return
}

func NewModifyApiKeyInfoResponse() (response *ModifyApiKeyInfoResponse) {
    response = &ModifyApiKeyInfoResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyApiKeyInfo
// Update API key information.
//
// 
//
// This API is used to update the remark information, IP allowlist, and Token quota of an API key. To modify the quota, the QuotaDesired parameter is recommended. If all optional parameters are not passed, no modification is made.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyApiKeyInfo(request *ModifyApiKeyInfoRequest) (response *ModifyApiKeyInfoResponse, err error) {
    return c.ModifyApiKeyInfoWithContext(context.Background(), request)
}

// ModifyApiKeyInfo
// Update API key information.
//
// 
//
// This API is used to update the remark information, IP allowlist, and Token quota of an API key. To modify the quota, the QuotaDesired parameter is recommended. If all optional parameters are not passed, no modification is made.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyApiKeyInfoWithContext(ctx context.Context, request *ModifyApiKeyInfoRequest) (response *ModifyApiKeyInfoResponse, err error) {
    if request == nil {
        request = NewModifyApiKeyInfoRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "ModifyApiKeyInfo")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyApiKeyInfo require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyApiKeyInfoResponse()
    err = c.Send(request, response)
    return
}

func NewModifyApiKeyStatusRequest() (request *ModifyApiKeyStatusRequest) {
    request = &ModifyApiKeyStatusRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "ModifyApiKeyStatus")
    
    
    return
}

func NewModifyApiKeyStatusResponse() (response *ModifyApiKeyStatusResponse) {
    response = &ModifyApiKeyStatusResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyApiKeyStatus
// Update the enable or disable status of an API key.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyApiKeyStatus(request *ModifyApiKeyStatusRequest) (response *ModifyApiKeyStatusResponse, err error) {
    return c.ModifyApiKeyStatusWithContext(context.Background(), request)
}

// ModifyApiKeyStatus
// Update the enable or disable status of an API key.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyApiKeyStatusWithContext(ctx context.Context, request *ModifyApiKeyStatusRequest) (response *ModifyApiKeyStatusResponse, err error) {
    if request == nil {
        request = NewModifyApiKeyStatusRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "ModifyApiKeyStatus")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyApiKeyStatus require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyApiKeyStatusResponse()
    err = c.Send(request, response)
    return
}

func NewModifyGlossaryEntriesRequest() (request *ModifyGlossaryEntriesRequest) {
    request = &ModifyGlossaryEntriesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "ModifyGlossaryEntries")
    
    
    return
}

func NewModifyGlossaryEntriesResponse() (response *ModifyGlossaryEntriesResponse) {
    response = &ModifyGlossaryEntriesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyGlossaryEntries
// Batch modify terminology entries.
//
// 
//
// Batch modify terminology entries in a specified termbase. Up to 200 entries can be modified at a time.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_GLOSSARYNOTFOUND = "ResourceNotFound.GlossaryNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyGlossaryEntries(request *ModifyGlossaryEntriesRequest) (response *ModifyGlossaryEntriesResponse, err error) {
    return c.ModifyGlossaryEntriesWithContext(context.Background(), request)
}

// ModifyGlossaryEntries
// Batch modify terminology entries.
//
// 
//
// Batch modify terminology entries in a specified termbase. Up to 200 entries can be modified at a time.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_GLOSSARYNOTFOUND = "ResourceNotFound.GlossaryNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyGlossaryEntriesWithContext(ctx context.Context, request *ModifyGlossaryEntriesRequest) (response *ModifyGlossaryEntriesResponse, err error) {
    if request == nil {
        request = NewModifyGlossaryEntriesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "ModifyGlossaryEntries")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyGlossaryEntries require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyGlossaryEntriesResponse()
    err = c.Send(request, response)
    return
}

func NewModifyTokenPlanApiKeyRequest() (request *ModifyTokenPlanApiKeyRequest) {
    request = &ModifyTokenPlanApiKeyRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "ModifyTokenPlanApiKey")
    
    
    return
}

func NewModifyTokenPlanApiKeyResponse() (response *ModifyTokenPlanApiKeyResponse) {
    response = &ModifyTokenPlanApiKeyResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyTokenPlanApiKey
// Modify the TokenPlan APIKey configuration (gateway focus field).
//
// 
//
// After modification, automatically notify the gateway to update the cache and sync the limit center.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyTokenPlanApiKey(request *ModifyTokenPlanApiKeyRequest) (response *ModifyTokenPlanApiKeyResponse, err error) {
    return c.ModifyTokenPlanApiKeyWithContext(context.Background(), request)
}

// ModifyTokenPlanApiKey
// Modify the TokenPlan APIKey configuration (gateway focus field).
//
// 
//
// After modification, automatically notify the gateway to update the cache and sync the limit center.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyTokenPlanApiKeyWithContext(ctx context.Context, request *ModifyTokenPlanApiKeyRequest) (response *ModifyTokenPlanApiKeyResponse, err error) {
    if request == nil {
        request = NewModifyTokenPlanApiKeyRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "ModifyTokenPlanApiKey")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyTokenPlanApiKey require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyTokenPlanApiKeyResponse()
    err = c.Send(request, response)
    return
}

func NewModifyTokenPlanApiKeySecretRequest() (request *ModifyTokenPlanApiKeySecretRequest) {
    request = &ModifyTokenPlanApiKeySecretRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "ModifyTokenPlanApiKeySecret")
    
    
    return
}

func NewModifyTokenPlanApiKeySecretResponse() (response *ModifyTokenPlanApiKeySecretResponse) {
    response = &ModifyTokenPlanApiKeySecretResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyTokenPlanApiKeySecret
// Reset the TokenPlan APIKey.
//
// 
//
// Regenerate the key value. The key version increments and the old key expires immediately. The API Key ID remains unchanged. After resetting, the new key can be queried through DescribeTokenPlanApiKeySecret.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyTokenPlanApiKeySecret(request *ModifyTokenPlanApiKeySecretRequest) (response *ModifyTokenPlanApiKeySecretResponse, err error) {
    return c.ModifyTokenPlanApiKeySecretWithContext(context.Background(), request)
}

// ModifyTokenPlanApiKeySecret
// Reset the TokenPlan APIKey.
//
// 
//
// Regenerate the key value. The key version increments and the old key expires immediately. The API Key ID remains unchanged. After resetting, the new key can be queried through DescribeTokenPlanApiKeySecret.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) ModifyTokenPlanApiKeySecretWithContext(ctx context.Context, request *ModifyTokenPlanApiKeySecretRequest) (response *ModifyTokenPlanApiKeySecretResponse, err error) {
    if request == nil {
        request = NewModifyTokenPlanApiKeySecretRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "ModifyTokenPlanApiKeySecret")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyTokenPlanApiKeySecret require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyTokenPlanApiKeySecretResponse()
    err = c.Send(request, response)
    return
}

func NewRenewTokenPlanTeamOrderRequest() (request *RenewTokenPlanTeamOrderRequest) {
    request = &RenewTokenPlanTeamOrderRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "RenewTokenPlanTeamOrder")
    
    
    return
}

func NewRenewTokenPlanTeamOrderResponse() (response *RenewTokenPlanTeamOrderResponse) {
    response = &RenewTokenPlanTeamOrderResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RenewTokenPlanTeamOrder
// Renew a package.
//
// 
//
// Initiate a renewal order for an existing Token Plan package and complete payment. Return the order ID and associated sub-orders and resource information upon success.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) RenewTokenPlanTeamOrder(request *RenewTokenPlanTeamOrderRequest) (response *RenewTokenPlanTeamOrderResponse, err error) {
    return c.RenewTokenPlanTeamOrderWithContext(context.Background(), request)
}

// RenewTokenPlanTeamOrder
// Renew a package.
//
// 
//
// Initiate a renewal order for an existing Token Plan package and complete payment. Return the order ID and associated sub-orders and resource information upon success.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) RenewTokenPlanTeamOrderWithContext(ctx context.Context, request *RenewTokenPlanTeamOrderRequest) (response *RenewTokenPlanTeamOrderResponse, err error) {
    if request == nil {
        request = NewRenewTokenPlanTeamOrderRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "RenewTokenPlanTeamOrder")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RenewTokenPlanTeamOrder require credential")
    }

    request.SetContext(ctx)
    
    response = NewRenewTokenPlanTeamOrderResponse()
    err = c.Send(request, response)
    return
}

func NewUpgradeTokenPlanTeamOrderRequest() (request *UpgradeTokenPlanTeamOrderRequest) {
    request = &UpgradeTokenPlanTeamOrderRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("tokenhub", APIVersion, "UpgradeTokenPlanTeamOrder")
    
    
    return
}

func NewUpgradeTokenPlanTeamOrderResponse() (response *UpgradeTokenPlanTeamOrderResponse) {
    response = &UpgradeTokenPlanTeamOrderResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpgradeTokenPlanTeamOrder
// Upgrade the package.
//
// 
//
// Initiate an upgrade order for an existing Token Plan package and complete payment to expand point or token limits. Return the order ID and associated sub-orders and resource information upon success. The new limit must be greater than the current limit.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) UpgradeTokenPlanTeamOrder(request *UpgradeTokenPlanTeamOrderRequest) (response *UpgradeTokenPlanTeamOrderResponse, err error) {
    return c.UpgradeTokenPlanTeamOrderWithContext(context.Background(), request)
}

// UpgradeTokenPlanTeamOrder
// Upgrade the package.
//
// 
//
// Initiate an upgrade order for an existing Token Plan package and complete payment to expand point or token limits. Return the order ID and associated sub-orders and resource information upon success. The new limit must be greater than the current limit.
//
// error code that may be returned:
//  INTERNALERROR_INTERNALERROR = "InternalError.InternalError"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETERVALUE = "InvalidParameterValue.InvalidParameterValue"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_RESOURCENOTFOUND = "ResourceNotFound.ResourceNotFound"
//  UNAUTHORIZEDOPERATION_UNAUTHORIZEDOPERATION = "UnauthorizedOperation.UnauthorizedOperation"
func (c *Client) UpgradeTokenPlanTeamOrderWithContext(ctx context.Context, request *UpgradeTokenPlanTeamOrderRequest) (response *UpgradeTokenPlanTeamOrderResponse, err error) {
    if request == nil {
        request = NewUpgradeTokenPlanTeamOrderRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "tokenhub", APIVersion, "UpgradeTokenPlanTeamOrder")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpgradeTokenPlanTeamOrder require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpgradeTokenPlanTeamOrderResponse()
    err = c.Send(request, response)
    return
}
