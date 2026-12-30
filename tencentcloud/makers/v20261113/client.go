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

package v20261113

import (
    "context"
    "errors"
    "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/profile"
)

const APIVersion = "2026-11-13"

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


func NewBindDatabaseRequest() (request *BindDatabaseRequest) {
    request = &BindDatabaseRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "BindDatabase")
    
    
    return
}

func NewBindDatabaseResponse() (response *BindDatabaseResponse) {
    response = &BindDatabaseResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// BindDatabase
// This API is used to bind a READY database to a project in the same site. On the next deployment, {Alias}_URL, {Alias}_PUBLISHABLE_KEY, and {Alias}_SECRET_KEY are injected by alias. The default alias is MY_PG.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DATABASENOTREADY = "FailedOperation.DatabaseNotReady"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCEINUSE_ALIAS = "ResourceInUse.Alias"
//  RESOURCEINUSE_BINDING = "ResourceInUse.Binding"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) BindDatabase(request *BindDatabaseRequest) (response *BindDatabaseResponse, err error) {
    return c.BindDatabaseWithContext(context.Background(), request)
}

// BindDatabase
// This API is used to bind a READY database to a project in the same site. On the next deployment, {Alias}_URL, {Alias}_PUBLISHABLE_KEY, and {Alias}_SECRET_KEY are injected by alias. The default alias is MY_PG.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DATABASENOTREADY = "FailedOperation.DatabaseNotReady"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCEINUSE_ALIAS = "ResourceInUse.Alias"
//  RESOURCEINUSE_BINDING = "ResourceInUse.Binding"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) BindDatabaseWithContext(ctx context.Context, request *BindDatabaseRequest) (response *BindDatabaseResponse, err error) {
    if request == nil {
        request = NewBindDatabaseRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "BindDatabase")
    
    if c.GetCredential() == nil {
        return nil, errors.New("BindDatabase require credential")
    }

    request.SetContext(ctx)
    
    response = NewBindDatabaseResponse()
    err = c.Send(request, response)
    return
}

func NewBindKVNamespaceToProjectRequest() (request *BindKVNamespaceToProjectRequest) {
    request = &BindKVNamespaceToProjectRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "BindKVNamespaceToProject")
    
    
    return
}

func NewBindKVNamespaceToProjectResponse() (response *BindKVNamespaceToProjectResponse) {
    response = &BindKVNamespaceToProjectResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// BindKVNamespaceToProject
// This API is used to bind a new KV namespace under the current account and site to a live project at the same site by variable name. Old KV namespaces are not accepted. No business fields are returned on success.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) BindKVNamespaceToProject(request *BindKVNamespaceToProjectRequest) (response *BindKVNamespaceToProjectResponse, err error) {
    return c.BindKVNamespaceToProjectWithContext(context.Background(), request)
}

// BindKVNamespaceToProject
// This API is used to bind a new KV namespace under the current account and site to a live project at the same site by variable name. Old KV namespaces are not accepted. No business fields are returned on success.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) BindKVNamespaceToProjectWithContext(ctx context.Context, request *BindKVNamespaceToProjectRequest) (response *BindKVNamespaceToProjectResponse, err error) {
    if request == nil {
        request = NewBindKVNamespaceToProjectRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "BindKVNamespaceToProject")
    
    if c.GetCredential() == nil {
        return nil, errors.New("BindKVNamespaceToProject require credential")
    }

    request.SetContext(ctx)
    
    response = NewBindKVNamespaceToProjectResponse()
    err = c.Send(request, response)
    return
}

func NewBlockProjectRequest() (request *BlockProjectRequest) {
    request = &BlockProjectRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "BlockProject")
    
    
    return
}

func NewBlockProjectResponse() (response *BlockProjectResponse) {
    response = &BlockProjectResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// BlockProject
// This API is used to ban or unban projects and domains under the specified site of the current account. Status supports Ban or Normal.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) BlockProject(request *BlockProjectRequest) (response *BlockProjectResponse, err error) {
    return c.BlockProjectWithContext(context.Background(), request)
}

// BlockProject
// This API is used to ban or unban projects and domains under the specified site of the current account. Status supports Ban or Normal.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) BlockProjectWithContext(ctx context.Context, request *BlockProjectRequest) (response *BlockProjectResponse, err error) {
    if request == nil {
        request = NewBlockProjectRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "BlockProject")
    
    if c.GetCredential() == nil {
        return nil, errors.New("BlockProject require credential")
    }

    request.SetContext(ctx)
    
    response = NewBlockProjectResponse()
    err = c.Send(request, response)
    return
}

func NewCancelDeploymentRequest() (request *CancelDeploymentRequest) {
    request = &CancelDeploymentRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CancelDeployment")
    
    
    return
}

func NewCancelDeploymentResponse() (response *CancelDeploymentResponse) {
    response = &CancelDeploymentResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CancelDeployment
// This API is used to cancel a deployment in the `Pending` or `Process` state.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CancelDeployment(request *CancelDeploymentRequest) (response *CancelDeploymentResponse, err error) {
    return c.CancelDeploymentWithContext(context.Background(), request)
}

// CancelDeployment
// This API is used to cancel a deployment in the `Pending` or `Process` state.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CancelDeploymentWithContext(ctx context.Context, request *CancelDeploymentRequest) (response *CancelDeploymentResponse, err error) {
    if request == nil {
        request = NewCancelDeploymentRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CancelDeployment")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CancelDeployment require credential")
    }

    request.SetContext(ctx)
    
    response = NewCancelDeploymentResponse()
    err = c.Send(request, response)
    return
}

func NewCreateDatabaseRequest() (request *CreateDatabaseRequest) {
    request = &CreateDatabaseRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CreateDatabase")
    
    
    return
}

func NewCreateDatabaseResponse() (response *CreateDatabaseResponse) {
    response = &CreateDatabaseResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateDatabase
// This API is used to create a platform-managed PostgreSQL instance. It is completed synchronously, and Status is READY on success. Use DatabaseRegion instead of the common parameter Region for the database region. You can optionally bind it to a project after it is ready.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DATABASECREATING = "FailedOperation.DatabaseCreating"
//  FAILEDOPERATION_DATABASENOTREADY = "FailedOperation.DatabaseNotReady"
//  FAILEDOPERATION_ZONENOTREADY = "FailedOperation.ZoneNotReady"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  OPERATIONDENIED_DATABASEACCESSNOTAPPROVED = "OperationDenied.DatabaseAccessNotApproved"
//  RESOURCEINUSE_ALIAS = "ResourceInUse.Alias"
//  RESOURCEINUSE_BINDING = "ResourceInUse.Binding"
//  RESOURCEINUSE_DATABASENAME = "ResourceInUse.DatabaseName"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateDatabase(request *CreateDatabaseRequest) (response *CreateDatabaseResponse, err error) {
    return c.CreateDatabaseWithContext(context.Background(), request)
}

// CreateDatabase
// This API is used to create a platform-managed PostgreSQL instance. It is completed synchronously, and Status is READY on success. Use DatabaseRegion instead of the common parameter Region for the database region. You can optionally bind it to a project after it is ready.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_DATABASECREATING = "FailedOperation.DatabaseCreating"
//  FAILEDOPERATION_DATABASENOTREADY = "FailedOperation.DatabaseNotReady"
//  FAILEDOPERATION_ZONENOTREADY = "FailedOperation.ZoneNotReady"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  OPERATIONDENIED_DATABASEACCESSNOTAPPROVED = "OperationDenied.DatabaseAccessNotApproved"
//  RESOURCEINUSE_ALIAS = "ResourceInUse.Alias"
//  RESOURCEINUSE_BINDING = "ResourceInUse.Binding"
//  RESOURCEINUSE_DATABASENAME = "ResourceInUse.DatabaseName"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateDatabaseWithContext(ctx context.Context, request *CreateDatabaseRequest) (response *CreateDatabaseResponse, err error) {
    if request == nil {
        request = NewCreateDatabaseRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CreateDatabase")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateDatabase require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateDatabaseResponse()
    err = c.Send(request, response)
    return
}

func NewCreateDeploymentRequest() (request *CreateDeploymentRequest) {
    request = &CreateDeploymentRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CreateDeployment")
    
    
    return
}

func NewCreateDeploymentResponse() (response *CreateDeploymentResponse) {
    response = &CreateDeploymentResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateDeployment
// This API is used to create a deployment. When uploading artifacts, pass `Upload` for `ViaMeta` and `Provider`, and pass the path of the uploaded object for `TempBucketPath`.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_GITAUTHEXPIRED = "FailedOperation.GitAuthExpired"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateDeployment(request *CreateDeploymentRequest) (response *CreateDeploymentResponse, err error) {
    return c.CreateDeploymentWithContext(context.Background(), request)
}

// CreateDeployment
// This API is used to create a deployment. When uploading artifacts, pass `Upload` for `ViaMeta` and `Provider`, and pass the path of the uploaded object for `TempBucketPath`.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_GITAUTHEXPIRED = "FailedOperation.GitAuthExpired"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateDeploymentWithContext(ctx context.Context, request *CreateDeploymentRequest) (response *CreateDeploymentResponse, err error) {
    if request == nil {
        request = NewCreateDeploymentRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CreateDeployment")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateDeployment require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateDeploymentResponse()
    err = c.Send(request, response)
    return
}

func NewCreateEnvironmentRequest() (request *CreateEnvironmentRequest) {
    request = &CreateEnvironmentRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CreateEnvironment")
    
    
    return
}

func NewCreateEnvironmentResponse() (response *CreateEnvironmentResponse) {
    response = &CreateEnvironmentResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateEnvironment
// This API is used to create a custom environment (Custom type) for a project. You can specify the environment Slug, associated Git branch, auto-deployment switch, and environment-specific environment variables. The number of custom environments is limited by the site plan, and the free plan does not support them. Branch rules cannot overlap with those of other environments in the project.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateEnvironment(request *CreateEnvironmentRequest) (response *CreateEnvironmentResponse, err error) {
    return c.CreateEnvironmentWithContext(context.Background(), request)
}

// CreateEnvironment
// This API is used to create a custom environment (Custom type) for a project. You can specify the environment Slug, associated Git branch, auto-deployment switch, and environment-specific environment variables. The number of custom environments is limited by the site plan, and the free plan does not support them. Branch rules cannot overlap with those of other environments in the project.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateEnvironmentWithContext(ctx context.Context, request *CreateEnvironmentRequest) (response *CreateEnvironmentResponse, err error) {
    if request == nil {
        request = NewCreateEnvironmentRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CreateEnvironment")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateEnvironment require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateEnvironmentResponse()
    err = c.Send(request, response)
    return
}

func NewCreateEventSubscriptionsRequest() (request *CreateEventSubscriptionsRequest) {
    request = &CreateEventSubscriptionsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CreateEventSubscriptions")
    
    
    return
}

func NewCreateEventSubscriptionsResponse() (response *CreateEventSubscriptionsResponse) {
    response = &CreateEventSubscriptionsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateEventSubscriptions
// This API is used to create an event subscription at a site. When events such as project deployment, project changes, and domain changes occur, notifications are pushed according to the notification method. Only one subscription can be created for each notification method at each site. For the Webhook method, you need to provide a push URL. When pushing, the WebhookToken is used by the receiver to verify the source. If it is not specified, it is automatically generated.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
func (c *Client) CreateEventSubscriptions(request *CreateEventSubscriptionsRequest) (response *CreateEventSubscriptionsResponse, err error) {
    return c.CreateEventSubscriptionsWithContext(context.Background(), request)
}

// CreateEventSubscriptions
// This API is used to create an event subscription at a site. When events such as project deployment, project changes, and domain changes occur, notifications are pushed according to the notification method. Only one subscription can be created for each notification method at each site. For the Webhook method, you need to provide a push URL. When pushing, the WebhookToken is used by the receiver to verify the source. If it is not specified, it is automatically generated.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
func (c *Client) CreateEventSubscriptionsWithContext(ctx context.Context, request *CreateEventSubscriptionsRequest) (response *CreateEventSubscriptionsResponse, err error) {
    if request == nil {
        request = NewCreateEventSubscriptionsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CreateEventSubscriptions")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateEventSubscriptions require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateEventSubscriptionsResponse()
    err = c.Send(request, response)
    return
}

func NewCreateKVNamespaceRequest() (request *CreateKVNamespaceRequest) {
    request = &CreateKVNamespaceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CreateKVNamespace")
    
    
    return
}

func NewCreateKVNamespaceResponse() (response *CreateKVNamespaceResponse) {
    response = &CreateKVNamespaceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateKVNamespace
// This API is used to create a new KV namespace in an explicitly specified site and return its `NamespaceId`. `NamespaceId` cannot be passed in during creation.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) CreateKVNamespace(request *CreateKVNamespaceRequest) (response *CreateKVNamespaceResponse, err error) {
    return c.CreateKVNamespaceWithContext(context.Background(), request)
}

// CreateKVNamespace
// This API is used to create a new KV namespace in an explicitly specified site and return its `NamespaceId`. `NamespaceId` cannot be passed in during creation.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) CreateKVNamespaceWithContext(ctx context.Context, request *CreateKVNamespaceRequest) (response *CreateKVNamespaceResponse, err error) {
    if request == nil {
        request = NewCreateKVNamespaceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CreateKVNamespace")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateKVNamespace require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateKVNamespaceResponse()
    err = c.Send(request, response)
    return
}

func NewCreateProjectRequest() (request *CreateProjectRequest) {
    request = &CreateProjectRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CreateProject")
    
    
    return
}

func NewCreateProjectResponse() (response *CreateProjectResponse) {
    response = &CreateProjectResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateProject
// This API is used to create a project. When uploading artifacts, pass `Upload` for `Provider` and `Custom` for `Channel`.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateProject(request *CreateProjectRequest) (response *CreateProjectResponse, err error) {
    return c.CreateProjectWithContext(context.Background(), request)
}

// CreateProject
// This API is used to create a project. When uploading artifacts, pass `Upload` for `Provider` and `Custom` for `Channel`.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateProjectWithContext(ctx context.Context, request *CreateProjectRequest) (response *CreateProjectResponse, err error) {
    if request == nil {
        request = NewCreateProjectRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CreateProject")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateProject require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateProjectResponse()
    err = c.Send(request, response)
    return
}

func NewCreateTenantTokenRequest() (request *CreateTenantTokenRequest) {
    request = &CreateTenantTokenRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CreateTenantToken")
    
    
    return
}

func NewCreateTenantTokenResponse() (response *CreateTenantTokenResponse) {
    response = &CreateTenantTokenResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateTenantToken
// This API is used to issue a sub API Token for a tenant (Type is tenant). A sub Token can only access projects with the same TenantId. A tenant can have only one sub Token. Issuing it again renews it based on the new Expired value and returns the same Token. You can delete it by TenantId using the DeleteTokens API.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) CreateTenantToken(request *CreateTenantTokenRequest) (response *CreateTenantTokenResponse, err error) {
    return c.CreateTenantTokenWithContext(context.Background(), request)
}

// CreateTenantToken
// This API is used to issue a sub API Token for a tenant (Type is tenant). A sub Token can only access projects with the same TenantId. A tenant can have only one sub Token. Issuing it again renews it based on the new Expired value and returns the same Token. You can delete it by TenantId using the DeleteTokens API.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) CreateTenantTokenWithContext(ctx context.Context, request *CreateTenantTokenRequest) (response *CreateTenantTokenResponse, err error) {
    if request == nil {
        request = NewCreateTenantTokenRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CreateTenantToken")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateTenantToken require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateTenantTokenResponse()
    err = c.Send(request, response)
    return
}

func NewCreateZoneCustomDomainRequest() (request *CreateZoneCustomDomainRequest) {
    request = &CreateZoneCustomDomainRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "CreateZoneCustomDomain")
    
    
    return
}

func NewCreateZoneCustomDomainResponse() (response *CreateZoneCustomDomainResponse) {
    response = &CreateZoneCustomDomainResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateZoneCustomDomain
// This API is used to bind a custom domain to a specified environment of a project.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateZoneCustomDomain(request *CreateZoneCustomDomainRequest) (response *CreateZoneCustomDomainResponse, err error) {
    return c.CreateZoneCustomDomainWithContext(context.Background(), request)
}

// CreateZoneCustomDomain
// This API is used to bind a custom domain to a specified environment of a project.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) CreateZoneCustomDomainWithContext(ctx context.Context, request *CreateZoneCustomDomainRequest) (response *CreateZoneCustomDomainResponse, err error) {
    if request == nil {
        request = NewCreateZoneCustomDomainRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "CreateZoneCustomDomain")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateZoneCustomDomain require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateZoneCustomDomainResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteDatabaseRequest() (request *DeleteDatabaseRequest) {
    request = &DeleteDatabaseRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteDatabase")
    
    
    return
}

func NewDeleteDatabaseResponse() (response *DeleteDatabaseResponse) {
    response = &DeleteDatabaseResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteDatabase
// This API is used to delete a platform-managed PostgreSQL database. If the database is already in the DELETED state, the deletion succeeds directly. If it is in the MIGRATING state, the deletion is rejected.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteDatabase(request *DeleteDatabaseRequest) (response *DeleteDatabaseResponse, err error) {
    return c.DeleteDatabaseWithContext(context.Background(), request)
}

// DeleteDatabase
// This API is used to delete a platform-managed PostgreSQL database. If the database is already in the DELETED state, the deletion succeeds directly. If it is in the MIGRATING state, the deletion is rejected.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteDatabaseWithContext(ctx context.Context, request *DeleteDatabaseRequest) (response *DeleteDatabaseResponse, err error) {
    if request == nil {
        request = NewDeleteDatabaseRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteDatabase")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteDatabase require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteDatabaseResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteEnvironmentRequest() (request *DeleteEnvironmentRequest) {
    request = &DeleteEnvironmentRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteEnvironment")
    
    
    return
}

func NewDeleteEnvironmentResponse() (response *DeleteEnvironmentResponse) {
    response = &DeleteEnvironmentResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteEnvironment
// This API is used to delete a custom environment of a project. Built-in environments (Production and Preview) cannot be deleted. After deletion, the deployment records under this environment are moved to the Preview environment. Environment variables that apply only to this environment are deleted, and for variables shared by multiple environments, only the scope of this environment is removed.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteEnvironment(request *DeleteEnvironmentRequest) (response *DeleteEnvironmentResponse, err error) {
    return c.DeleteEnvironmentWithContext(context.Background(), request)
}

// DeleteEnvironment
// This API is used to delete a custom environment of a project. Built-in environments (Production and Preview) cannot be deleted. After deletion, the deployment records under this environment are moved to the Preview environment. Environment variables that apply only to this environment are deleted, and for variables shared by multiple environments, only the scope of this environment is removed.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteEnvironmentWithContext(ctx context.Context, request *DeleteEnvironmentRequest) (response *DeleteEnvironmentResponse, err error) {
    if request == nil {
        request = NewDeleteEnvironmentRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteEnvironment")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteEnvironment require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteEnvironmentResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteEventSubscriptionsRequest() (request *DeleteEventSubscriptionsRequest) {
    request = &DeleteEventSubscriptionsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteEventSubscriptions")
    
    
    return
}

func NewDeleteEventSubscriptionsResponse() (response *DeleteEventSubscriptionsResponse) {
    response = &DeleteEventSubscriptionsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteEventSubscriptions
// This API is used to delete event subscriptions under a site in batches. A maximum of 100 subscriptions can be deleted at a time, and duplicate IDs are automatically deduplicated. If any subscription does not exist or does not belong to the site, the entire batch is not deleted and an error is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DeleteEventSubscriptions(request *DeleteEventSubscriptionsRequest) (response *DeleteEventSubscriptionsResponse, err error) {
    return c.DeleteEventSubscriptionsWithContext(context.Background(), request)
}

// DeleteEventSubscriptions
// This API is used to delete event subscriptions under a site in batches. A maximum of 100 subscriptions can be deleted at a time, and duplicate IDs are automatically deduplicated. If any subscription does not exist or does not belong to the site, the entire batch is not deleted and an error is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) DeleteEventSubscriptionsWithContext(ctx context.Context, request *DeleteEventSubscriptionsRequest) (response *DeleteEventSubscriptionsResponse, err error) {
    if request == nil {
        request = NewDeleteEventSubscriptionsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteEventSubscriptions")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteEventSubscriptions require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteEventSubscriptionsResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteKVNamespaceRequest() (request *DeleteKVNamespaceRequest) {
    request = &DeleteKVNamespaceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteKVNamespace")
    
    
    return
}

func NewDeleteKVNamespaceResponse() (response *DeleteKVNamespaceResponse) {
    response = &DeleteKVNamespaceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteKVNamespace
// This API is used to delete a new KV namespace that is no longer bound to any project in a specified site. If the namespace is still bound to any project, `ResourceInUse.KVNamespaceBound` is returned, and all bindings must be removed first. The `Force` parameter is not supported, and cascading unbinding is not performed. If the namespace does not exist, an error is returned instead of treating the deletion as successful. No business fields are returned upon success.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEINUSE_KVNAMESPACEBOUND = "ResourceInUse.KVNamespaceBound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DeleteKVNamespace(request *DeleteKVNamespaceRequest) (response *DeleteKVNamespaceResponse, err error) {
    return c.DeleteKVNamespaceWithContext(context.Background(), request)
}

// DeleteKVNamespace
// This API is used to delete a new KV namespace that is no longer bound to any project in a specified site. If the namespace is still bound to any project, `ResourceInUse.KVNamespaceBound` is returned, and all bindings must be removed first. The `Force` parameter is not supported, and cascading unbinding is not performed. If the namespace does not exist, an error is returned instead of treating the deletion as successful. No business fields are returned upon success.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEINUSE_KVNAMESPACEBOUND = "ResourceInUse.KVNamespaceBound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DeleteKVNamespaceWithContext(ctx context.Context, request *DeleteKVNamespaceRequest) (response *DeleteKVNamespaceResponse, err error) {
    if request == nil {
        request = NewDeleteKVNamespaceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteKVNamespace")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteKVNamespace require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteKVNamespaceResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteKVRecordRequest() (request *DeleteKVRecordRequest) {
    request = &DeleteKVRecordRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteKVRecord")
    
    
    return
}

func NewDeleteKVRecordResponse() (response *DeleteKVRecordResponse) {
    response = &DeleteKVRecordResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteKVRecord
// This API is used to delete a single record by its full key name. No business fields are returned upon success. If the key is confirmed not to exist, the operation is also considered successful. However, if the namespace does not exist, you do not have the required permissions, or a service error occurs, the operation is not considered successful.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_KVOPERATIONQUOTAEXCEEDED = "LimitExceeded.KVOperationQuotaExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DeleteKVRecord(request *DeleteKVRecordRequest) (response *DeleteKVRecordResponse, err error) {
    return c.DeleteKVRecordWithContext(context.Background(), request)
}

// DeleteKVRecord
// This API is used to delete a single record by its full key name. No business fields are returned upon success. If the key is confirmed not to exist, the operation is also considered successful. However, if the namespace does not exist, you do not have the required permissions, or a service error occurs, the operation is not considered successful.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_KVOPERATIONQUOTAEXCEEDED = "LimitExceeded.KVOperationQuotaExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DeleteKVRecordWithContext(ctx context.Context, request *DeleteKVRecordRequest) (response *DeleteKVRecordResponse, err error) {
    if request == nil {
        request = NewDeleteKVRecordRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteKVRecord")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteKVRecord require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteKVRecordResponse()
    err = c.Send(request, response)
    return
}

func NewDeletePlatformMiddlewareRequest() (request *DeletePlatformMiddlewareRequest) {
    request = &DeletePlatformMiddlewareRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeletePlatformMiddleware")
    
    
    return
}

func NewDeletePlatformMiddlewareResponse() (response *DeletePlatformMiddlewareResponse) {
    response = &DeletePlatformMiddlewareResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeletePlatformMiddleware
// This API is used to delete platform request middleware.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeletePlatformMiddleware(request *DeletePlatformMiddlewareRequest) (response *DeletePlatformMiddlewareResponse, err error) {
    return c.DeletePlatformMiddlewareWithContext(context.Background(), request)
}

// DeletePlatformMiddleware
// This API is used to delete platform request middleware.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeletePlatformMiddlewareWithContext(ctx context.Context, request *DeletePlatformMiddlewareRequest) (response *DeletePlatformMiddlewareResponse, err error) {
    if request == nil {
        request = NewDeletePlatformMiddlewareRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeletePlatformMiddleware")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeletePlatformMiddleware require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeletePlatformMiddlewareResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteProjectRequest() (request *DeleteProjectRequest) {
    request = &DeleteProjectRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteProject")
    
    
    return
}

func NewDeleteProjectResponse() (response *DeleteProjectResponse) {
    response = &DeleteProjectResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteProject
// This API is used to delete a project. In-progress builds prevent the deletion.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteProject(request *DeleteProjectRequest) (response *DeleteProjectResponse, err error) {
    return c.DeleteProjectWithContext(context.Background(), request)
}

// DeleteProject
// This API is used to delete a project. In-progress builds prevent the deletion.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteProjectWithContext(ctx context.Context, request *DeleteProjectRequest) (response *DeleteProjectResponse, err error) {
    if request == nil {
        request = NewDeleteProjectRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteProject")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteProject require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteProjectResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteProjectCustomDomainsRequest() (request *DeleteProjectCustomDomainsRequest) {
    request = &DeleteProjectCustomDomainsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteProjectCustomDomains")
    
    
    return
}

func NewDeleteProjectCustomDomainsResponse() (response *DeleteProjectCustomDomainsResponse) {
    response = &DeleteProjectCustomDomainsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteProjectCustomDomains
// This API is used to unbind a custom domain from a project by domain.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteProjectCustomDomains(request *DeleteProjectCustomDomainsRequest) (response *DeleteProjectCustomDomainsResponse, err error) {
    return c.DeleteProjectCustomDomainsWithContext(context.Background(), request)
}

// DeleteProjectCustomDomains
// This API is used to unbind a custom domain from a project by domain.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteProjectCustomDomainsWithContext(ctx context.Context, request *DeleteProjectCustomDomainsRequest) (response *DeleteProjectCustomDomainsResponse, err error) {
    if request == nil {
        request = NewDeleteProjectCustomDomainsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteProjectCustomDomains")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteProjectCustomDomains require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteProjectCustomDomainsResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteProjectEnvsRequest() (request *DeleteProjectEnvsRequest) {
    request = &DeleteProjectEnvsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteProjectEnvs")
    
    
    return
}

func NewDeleteProjectEnvsResponse() (response *DeleteProjectEnvsResponse) {
    response = &DeleteProjectEnvsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteProjectEnvs
// This API is used to delete environment variables by EnvVars. Matching is performed by Id or Key. Value is required but not used for matching, and any value can be passed.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteProjectEnvs(request *DeleteProjectEnvsRequest) (response *DeleteProjectEnvsResponse, err error) {
    return c.DeleteProjectEnvsWithContext(context.Background(), request)
}

// DeleteProjectEnvs
// This API is used to delete environment variables by EnvVars. Matching is performed by Id or Key. Value is required but not used for matching, and any value can be passed.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteProjectEnvsWithContext(ctx context.Context, request *DeleteProjectEnvsRequest) (response *DeleteProjectEnvsResponse, err error) {
    if request == nil {
        request = NewDeleteProjectEnvsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteProjectEnvs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteProjectEnvs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteProjectEnvsResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteTokensRequest() (request *DeleteTokensRequest) {
    request = &DeleteTokensRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DeleteTokens")
    
    
    return
}

func NewDeleteTokensResponse() (response *DeleteTokensResponse) {
    response = &DeleteTokensResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteTokens
// This API is used to delete an API token by TokenId, or revoke all sub-tokens under a tenant by TenantId. At least one of TokenIds and TenantId must be passed. If no matching token is found, FailedOperation is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteTokens(request *DeleteTokensRequest) (response *DeleteTokensResponse, err error) {
    return c.DeleteTokensWithContext(context.Background(), request)
}

// DeleteTokens
// This API is used to delete an API token by TokenId, or revoke all sub-tokens under a tenant by TenantId. At least one of TokenIds and TenantId must be passed. If no matching token is found, FailedOperation is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DeleteTokensWithContext(ctx context.Context, request *DeleteTokensRequest) (response *DeleteTokensResponse, err error) {
    if request == nil {
        request = NewDeleteTokensRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DeleteTokens")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteTokens require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteTokensResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeAgentMetricsByZoneRequest() (request *DescribeAgentMetricsByZoneRequest) {
    request = &DescribeAgentMetricsByZoneRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeAgentMetricsByZone")
    
    
    return
}

func NewDescribeAgentMetricsByZoneResponse() (response *DescribeAgentMetricsByZoneResponse) {
    response = &DescribeAgentMetricsByZoneResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeAgentMetricsByZone
// This API is used to query site-level KPI overviews, time series charts, and project-based paginated details for Agent calls, model calls, error rates, average latency, and Token consumption.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeAgentMetricsByZone(request *DescribeAgentMetricsByZoneRequest) (response *DescribeAgentMetricsByZoneResponse, err error) {
    return c.DescribeAgentMetricsByZoneWithContext(context.Background(), request)
}

// DescribeAgentMetricsByZone
// This API is used to query site-level KPI overviews, time series charts, and project-based paginated details for Agent calls, model calls, error rates, average latency, and Token consumption.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeAgentMetricsByZoneWithContext(ctx context.Context, request *DescribeAgentMetricsByZoneRequest) (response *DescribeAgentMetricsByZoneResponse, err error) {
    if request == nil {
        request = NewDescribeAgentMetricsByZoneRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeAgentMetricsByZone")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeAgentMetricsByZone require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeAgentMetricsByZoneResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeBlobStatsRequest() (request *DescribeBlobStatsRequest) {
    request = &DescribeBlobStatsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeBlobStats")
    
    
    return
}

func NewDescribeBlobStatsResponse() (response *DescribeBlobStatsResponse) {
    response = &DescribeBlobStatsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeBlobStats
// This API is used to query the read/write request counts, upstream/downstream traffic time series, and storage capacity snapshot curves of blobs under a site or a specified project.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeBlobStats(request *DescribeBlobStatsRequest) (response *DescribeBlobStatsResponse, err error) {
    return c.DescribeBlobStatsWithContext(context.Background(), request)
}

// DescribeBlobStats
// This API is used to query the read/write request counts, upstream/downstream traffic time series, and storage capacity snapshot curves of blobs under a site or a specified project.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeBlobStatsWithContext(ctx context.Context, request *DescribeBlobStatsRequest) (response *DescribeBlobStatsResponse, err error) {
    if request == nil {
        request = NewDescribeBlobStatsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeBlobStats")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeBlobStats require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeBlobStatsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudFunctionMetricsRequest() (request *DescribeCloudFunctionMetricsRequest) {
    request = &DescribeCloudFunctionMetricsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeCloudFunctionMetrics")
    
    
    return
}

func NewDescribeCloudFunctionMetricsResponse() (response *DescribeCloudFunctionMetricsResponse) {
    response = &DescribeCloudFunctionMetricsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudFunctionMetrics
// This API is used to query the time series data of cloud function or Agent invocations, execution duration, memory usage, resource usage, status code distribution, error rate, and Top paths.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeCloudFunctionMetrics(request *DescribeCloudFunctionMetricsRequest) (response *DescribeCloudFunctionMetricsResponse, err error) {
    return c.DescribeCloudFunctionMetricsWithContext(context.Background(), request)
}

// DescribeCloudFunctionMetrics
// This API is used to query the time series data of cloud function or Agent invocations, execution duration, memory usage, resource usage, status code distribution, error rate, and Top paths.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeCloudFunctionMetricsWithContext(ctx context.Context, request *DescribeCloudFunctionMetricsRequest) (response *DescribeCloudFunctionMetricsResponse, err error) {
    if request == nil {
        request = NewDescribeCloudFunctionMetricsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeCloudFunctionMetrics")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudFunctionMetrics require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudFunctionMetricsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCloudFunctionProjectRequestCountRequest() (request *DescribeCloudFunctionProjectRequestCountRequest) {
    request = &DescribeCloudFunctionProjectRequestCountRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeCloudFunctionProjectRequestCount")
    
    
    return
}

func NewDescribeCloudFunctionProjectRequestCountResponse() (response *DescribeCloudFunctionProjectRequestCountResponse) {
    response = &DescribeCloudFunctionProjectRequestCountResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCloudFunctionProjectRequestCount
// This API is used to query the total number of cloud function or Agent requests for each project under a site within a specified time range, and return up to 1,000 projects in descending order by request count.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeCloudFunctionProjectRequestCount(request *DescribeCloudFunctionProjectRequestCountRequest) (response *DescribeCloudFunctionProjectRequestCountResponse, err error) {
    return c.DescribeCloudFunctionProjectRequestCountWithContext(context.Background(), request)
}

// DescribeCloudFunctionProjectRequestCount
// This API is used to query the total number of cloud function or Agent requests for each project under a site within a specified time range, and return up to 1,000 projects in descending order by request count.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeCloudFunctionProjectRequestCountWithContext(ctx context.Context, request *DescribeCloudFunctionProjectRequestCountRequest) (response *DescribeCloudFunctionProjectRequestCountResponse, err error) {
    if request == nil {
        request = NewDescribeCloudFunctionProjectRequestCountRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeCloudFunctionProjectRequestCount")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCloudFunctionProjectRequestCount require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCloudFunctionProjectRequestCountResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeCosTempTokenRequest() (request *DescribeCosTempTokenRequest) {
    request = &DescribeCosTempTokenRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeCosTempToken")
    
    
    return
}

func NewDescribeCosTempTokenResponse() (response *DescribeCosTempTokenResponse) {
    response = &DescribeCosTempTokenResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeCosTempToken
// This API is used to obtain the COS bucket, region, target path, and temporary credentials for uploading artifacts.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeCosTempToken(request *DescribeCosTempTokenRequest) (response *DescribeCosTempTokenResponse, err error) {
    return c.DescribeCosTempTokenWithContext(context.Background(), request)
}

// DescribeCosTempToken
// This API is used to obtain the COS bucket, region, target path, and temporary credentials for uploading artifacts.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeCosTempTokenWithContext(ctx context.Context, request *DescribeCosTempTokenRequest) (response *DescribeCosTempTokenResponse, err error) {
    if request == nil {
        request = NewDescribeCosTempTokenRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeCosTempToken")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeCosTempToken require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeCosTempTokenResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDatabaseBindingsRequest() (request *DescribeDatabaseBindingsRequest) {
    request = &DescribeDatabaseBindingsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeDatabaseBindings")
    
    
    return
}

func NewDescribeDatabaseBindingsResponse() (response *DescribeDatabaseBindingsResponse) {
    response = &DescribeDatabaseBindingsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDatabaseBindings
// This API is used to list the projects bound to a library in descending order by binding time.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabaseBindings(request *DescribeDatabaseBindingsRequest) (response *DescribeDatabaseBindingsResponse, err error) {
    return c.DescribeDatabaseBindingsWithContext(context.Background(), request)
}

// DescribeDatabaseBindings
// This API is used to list the projects bound to a library in descending order by binding time.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabaseBindingsWithContext(ctx context.Context, request *DescribeDatabaseBindingsRequest) (response *DescribeDatabaseBindingsResponse, err error) {
    if request == nil {
        request = NewDescribeDatabaseBindingsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeDatabaseBindings")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDatabaseBindings require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDatabaseBindingsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDatabaseDetailRequest() (request *DescribeDatabaseDetailRequest) {
    request = &DescribeDatabaseDetailRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeDatabaseDetail")
    
    
    return
}

func NewDescribeDatabaseDetailResponse() (response *DescribeDatabaseDetailResponse) {
    response = &DescribeDatabaseDetailResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDatabaseDetail
// This API is used to query a single platform-managed PostgreSQL. If it does not exist or does not belong to the current account, InvalidParameter is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabaseDetail(request *DescribeDatabaseDetailRequest) (response *DescribeDatabaseDetailResponse, err error) {
    return c.DescribeDatabaseDetailWithContext(context.Background(), request)
}

// DescribeDatabaseDetail
// This API is used to query a single platform-managed PostgreSQL. If it does not exist or does not belong to the current account, InvalidParameter is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabaseDetailWithContext(ctx context.Context, request *DescribeDatabaseDetailRequest) (response *DescribeDatabaseDetailResponse, err error) {
    if request == nil {
        request = NewDescribeDatabaseDetailRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeDatabaseDetail")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDatabaseDetail require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDatabaseDetailResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDatabaseObjectsRequest() (request *DescribeDatabaseObjectsRequest) {
    request = &DescribeDatabaseObjectsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeDatabaseObjects")
    
    
    return
}

func NewDescribeDatabaseObjectsResponse() (response *DescribeDatabaseObjectsResponse) {
    response = &DescribeDatabaseObjectsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDatabaseObjects
// This API is used to list tables and views under `public`. The database must be `READY`.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabaseObjects(request *DescribeDatabaseObjectsRequest) (response *DescribeDatabaseObjectsResponse, err error) {
    return c.DescribeDatabaseObjectsWithContext(context.Background(), request)
}

// DescribeDatabaseObjects
// This API is used to list tables and views under `public`. The database must be `READY`.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabaseObjectsWithContext(ctx context.Context, request *DescribeDatabaseObjectsRequest) (response *DescribeDatabaseObjectsResponse, err error) {
    if request == nil {
        request = NewDescribeDatabaseObjectsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeDatabaseObjects")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDatabaseObjects require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDatabaseObjectsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDatabaseQuotaRequest() (request *DescribeDatabaseQuotaRequest) {
    request = &DescribeDatabaseQuotaRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeDatabaseQuota")
    
    
    return
}

func NewDescribeDatabaseQuotaResponse() (response *DescribeDatabaseQuotaResponse) {
    response = &DescribeDatabaseQuotaResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDatabaseQuota
// This API is used to query the account database quota. Used counts undeleted databases by AppId. Limit is determined by the input parameter Plan, and defaults to plan-free.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabaseQuota(request *DescribeDatabaseQuotaRequest) (response *DescribeDatabaseQuotaResponse, err error) {
    return c.DescribeDatabaseQuotaWithContext(context.Background(), request)
}

// DescribeDatabaseQuota
// This API is used to query the account database quota. Used counts undeleted databases by AppId. Limit is determined by the input parameter Plan, and defaults to plan-free.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabaseQuotaWithContext(ctx context.Context, request *DescribeDatabaseQuotaRequest) (response *DescribeDatabaseQuotaResponse, err error) {
    if request == nil {
        request = NewDescribeDatabaseQuotaRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeDatabaseQuota")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDatabaseQuota require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDatabaseQuotaResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDatabasesRequest() (request *DescribeDatabasesRequest) {
    request = &DescribeDatabasesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeDatabases")
    
    
    return
}

func NewDescribeDatabasesResponse() (response *DescribeDatabasesResponse) {
    response = &DescribeDatabasesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDatabases
// This API is used to list the databases that are not deleted under the specified AppId, in descending order by creation time. If PageSize is not specified, all databases are returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabases(request *DescribeDatabasesRequest) (response *DescribeDatabasesResponse, err error) {
    return c.DescribeDatabasesWithContext(context.Background(), request)
}

// DescribeDatabases
// This API is used to list the databases that are not deleted under the specified AppId, in descending order by creation time. If PageSize is not specified, all databases are returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDatabasesWithContext(ctx context.Context, request *DescribeDatabasesRequest) (response *DescribeDatabasesResponse, err error) {
    if request == nil {
        request = NewDescribeDatabasesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeDatabases")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDatabases require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDatabasesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDeploymentLogRequest() (request *DescribeDeploymentLogRequest) {
    request = &DescribeDeploymentLogRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeDeploymentLog")
    
    
    return
}

func NewDescribeDeploymentLogResponse() (response *DescribeDeploymentLogResponse) {
    response = &DescribeDeploymentLogResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDeploymentLog
// This API is used to return the access URL of build logs.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDeploymentLog(request *DescribeDeploymentLogRequest) (response *DescribeDeploymentLogResponse, err error) {
    return c.DescribeDeploymentLogWithContext(context.Background(), request)
}

// DescribeDeploymentLog
// This API is used to return the access URL of build logs.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDeploymentLogWithContext(ctx context.Context, request *DescribeDeploymentLogRequest) (response *DescribeDeploymentLogResponse, err error) {
    if request == nil {
        request = NewDescribeDeploymentLogRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeDeploymentLog")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDeploymentLog require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDeploymentLogResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeDeploymentsRequest() (request *DescribeDeploymentsRequest) {
    request = &DescribeDeploymentsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeDeployments")
    
    
    return
}

func NewDescribeDeploymentsResponse() (response *DescribeDeploymentsResponse) {
    response = &DescribeDeploymentsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeDeployments
// This API is used to query the deployment records of a project.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDeployments(request *DescribeDeploymentsRequest) (response *DescribeDeploymentsResponse, err error) {
    return c.DescribeDeploymentsWithContext(context.Background(), request)
}

// DescribeDeployments
// This API is used to query the deployment records of a project.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeDeploymentsWithContext(ctx context.Context, request *DescribeDeploymentsRequest) (response *DescribeDeploymentsResponse, err error) {
    if request == nil {
        request = NewDescribeDeploymentsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeDeployments")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeDeployments require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeDeploymentsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEnvironmentsRequest() (request *DescribeEnvironmentsRequest) {
    request = &DescribeEnvironmentsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeEnvironments")
    
    
    return
}

func NewDescribeEnvironmentsResponse() (response *DescribeEnvironmentsResponse) {
    response = &DescribeEnvironmentsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEnvironments
// This API is used to query environments in a project, including the built-in Production and Preview environments and custom environments.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeEnvironments(request *DescribeEnvironmentsRequest) (response *DescribeEnvironmentsResponse, err error) {
    return c.DescribeEnvironmentsWithContext(context.Background(), request)
}

// DescribeEnvironments
// This API is used to query environments in a project, including the built-in Production and Preview environments and custom environments.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeEnvironmentsWithContext(ctx context.Context, request *DescribeEnvironmentsRequest) (response *DescribeEnvironmentsResponse, err error) {
    if request == nil {
        request = NewDescribeEnvironmentsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeEnvironments")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEnvironments require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEnvironmentsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeEventSubscriptionsRequest() (request *DescribeEventSubscriptionsRequest) {
    request = &DescribeEventSubscriptionsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeEventSubscriptions")
    
    
    return
}

func NewDescribeEventSubscriptionsResponse() (response *DescribeEventSubscriptionsResponse) {
    response = &DescribeEventSubscriptionsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeEventSubscriptions
// This API is used to paginate event subscriptions under a site. It supports filtering by project, event type, notification method, and enablement status, and returns results in ascending order by subscription ID.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
func (c *Client) DescribeEventSubscriptions(request *DescribeEventSubscriptionsRequest) (response *DescribeEventSubscriptionsResponse, err error) {
    return c.DescribeEventSubscriptionsWithContext(context.Background(), request)
}

// DescribeEventSubscriptions
// This API is used to paginate event subscriptions under a site. It supports filtering by project, event type, notification method, and enablement status, and returns results in ascending order by subscription ID.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
func (c *Client) DescribeEventSubscriptionsWithContext(ctx context.Context, request *DescribeEventSubscriptionsRequest) (response *DescribeEventSubscriptionsResponse, err error) {
    if request == nil {
        request = NewDescribeEventSubscriptionsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeEventSubscriptions")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeEventSubscriptions require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeEventSubscriptionsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeKVBindingsRequest() (request *DescribeKVBindingsRequest) {
    request = &DescribeKVBindingsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeKVBindings")
    
    
    return
}

func NewDescribeKVBindingsResponse() (response *DescribeKVBindingsResponse) {
    response = &DescribeKVBindingsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeKVBindings
// This API is used to query the new KV project bindings of the current account in a specified site. If all filter conditions are omitted, all new KV bindings of the site are listed. If both NamespaceId and ProjectId are passed in, the intersection is returned. When querying by ProjectId, project validation may return ResourceNotFound.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeKVBindings(request *DescribeKVBindingsRequest) (response *DescribeKVBindingsResponse, err error) {
    return c.DescribeKVBindingsWithContext(context.Background(), request)
}

// DescribeKVBindings
// This API is used to query the new KV project bindings of the current account in a specified site. If all filter conditions are omitted, all new KV bindings of the site are listed. If both NamespaceId and ProjectId are passed in, the intersection is returned. When querying by ProjectId, project validation may return ResourceNotFound.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeKVBindingsWithContext(ctx context.Context, request *DescribeKVBindingsRequest) (response *DescribeKVBindingsResponse, err error) {
    if request == nil {
        request = NewDescribeKVBindingsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeKVBindings")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeKVBindings require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeKVBindingsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeKVKeysRequest() (request *DescribeKVKeysRequest) {
    request = &DescribeKVKeysRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeKVKeys")
    
    
    return
}

func NewDescribeKVKeysResponse() (response *DescribeKVKeysResponse) {
    response = &DescribeKVKeysResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeKVKeys
// This API is used to list key names by page in a specified namespace, with optional prefix filtering. It does not return values. Stop paging when NextCursor is an empty string.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_KVOPERATIONQUOTAEXCEEDED = "LimitExceeded.KVOperationQuotaExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeKVKeys(request *DescribeKVKeysRequest) (response *DescribeKVKeysResponse, err error) {
    return c.DescribeKVKeysWithContext(context.Background(), request)
}

// DescribeKVKeys
// This API is used to list key names by page in a specified namespace, with optional prefix filtering. It does not return values. Stop paging when NextCursor is an empty string.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_KVOPERATIONQUOTAEXCEEDED = "LimitExceeded.KVOperationQuotaExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeKVKeysWithContext(ctx context.Context, request *DescribeKVKeysRequest) (response *DescribeKVKeysResponse, err error) {
    if request == nil {
        request = NewDescribeKVKeysRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeKVKeys")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeKVKeys require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeKVKeysResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeKVNamespacesRequest() (request *DescribeKVNamespacesRequest) {
    request = &DescribeKVNamespacesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeKVNamespaces")
    
    
    return
}

func NewDescribeKVNamespacesResponse() (response *DescribeKVNamespacesResponse) {
    response = &DescribeKVNamespacesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeKVNamespaces
// This API is used to query the new KV namespaces of the current account under a specified site. If all filters are omitted, all new KV namespaces under the site are listed. If both NamespaceId and Name are specified, the intersection is returned. Name must be an exact match, and LIKE fuzzy matching is not supported.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeKVNamespaces(request *DescribeKVNamespacesRequest) (response *DescribeKVNamespacesResponse, err error) {
    return c.DescribeKVNamespacesWithContext(context.Background(), request)
}

// DescribeKVNamespaces
// This API is used to query the new KV namespaces of the current account under a specified site. If all filters are omitted, all new KV namespaces under the site are listed. If both NamespaceId and Name are specified, the intersection is returned. Name must be an exact match, and LIKE fuzzy matching is not supported.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeKVNamespacesWithContext(ctx context.Context, request *DescribeKVNamespacesRequest) (response *DescribeKVNamespacesResponse, err error) {
    if request == nil {
        request = NewDescribeKVNamespacesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeKVNamespaces")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeKVNamespaces require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeKVNamespacesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeKVRecordRequest() (request *DescribeKVRecordRequest) {
    request = &DescribeKVRecordRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeKVRecord")
    
    
    return
}

func NewDescribeKVRecordResponse() (response *DescribeKVRecordResponse) {
    response = &DescribeKVRecordResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeKVRecord
// This API is used to read a single record by its full key name. Found=false and Value=null are returned only when the key is confirmed not to exist. A lack of permissions, a nonexistent namespace, or a service error is not considered a missing key.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_KVOPERATIONQUOTAEXCEEDED = "LimitExceeded.KVOperationQuotaExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeKVRecord(request *DescribeKVRecordRequest) (response *DescribeKVRecordResponse, err error) {
    return c.DescribeKVRecordWithContext(context.Background(), request)
}

// DescribeKVRecord
// This API is used to read a single record by its full key name. Found=false and Value=null are returned only when the key is confirmed not to exist. A lack of permissions, a nonexistent namespace, or a service error is not considered a missing key.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_KVOPERATIONQUOTAEXCEEDED = "LimitExceeded.KVOperationQuotaExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribeKVRecordWithContext(ctx context.Context, request *DescribeKVRecordRequest) (response *DescribeKVRecordResponse, err error) {
    if request == nil {
        request = NewDescribeKVRecordRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeKVRecord")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeKVRecord require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeKVRecordResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePlatformMiddlewareRequest() (request *DescribePlatformMiddlewareRequest) {
    request = &DescribePlatformMiddlewareRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribePlatformMiddleware")
    
    
    return
}

func NewDescribePlatformMiddlewareResponse() (response *DescribePlatformMiddlewareResponse) {
    response = &DescribePlatformMiddlewareResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePlatformMiddleware
// This API is used to query platform request middleware.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribePlatformMiddleware(request *DescribePlatformMiddlewareRequest) (response *DescribePlatformMiddlewareResponse, err error) {
    return c.DescribePlatformMiddlewareWithContext(context.Background(), request)
}

// DescribePlatformMiddleware
// This API is used to query platform request middleware.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribePlatformMiddlewareWithContext(ctx context.Context, request *DescribePlatformMiddlewareRequest) (response *DescribePlatformMiddlewareResponse, err error) {
    if request == nil {
        request = NewDescribePlatformMiddlewareRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribePlatformMiddleware")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePlatformMiddleware require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePlatformMiddlewareResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePlatformMiddlewareEnvsRequest() (request *DescribePlatformMiddlewareEnvsRequest) {
    request = &DescribePlatformMiddlewareEnvsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribePlatformMiddlewareEnvs")
    
    
    return
}

func NewDescribePlatformMiddlewareEnvsResponse() (response *DescribePlatformMiddlewareEnvsResponse) {
    response = &DescribePlatformMiddlewareEnvsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePlatformMiddlewareEnvs
// This API is used to query the list of environment variables of the platform request middleware in a specified workspace (site), in reverse chronological order by creation time. For encrypted variables, the Value is always returned as an empty string. Environment variables are injected into the env of fetch(request, env, ctx), with a maximum of 64 variables.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribePlatformMiddlewareEnvs(request *DescribePlatformMiddlewareEnvsRequest) (response *DescribePlatformMiddlewareEnvsResponse, err error) {
    return c.DescribePlatformMiddlewareEnvsWithContext(context.Background(), request)
}

// DescribePlatformMiddlewareEnvs
// This API is used to query the list of environment variables of the platform request middleware in a specified workspace (site), in reverse chronological order by creation time. For encrypted variables, the Value is always returned as an empty string. Environment variables are injected into the env of fetch(request, env, ctx), with a maximum of 64 variables.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribePlatformMiddlewareEnvsWithContext(ctx context.Context, request *DescribePlatformMiddlewareEnvsRequest) (response *DescribePlatformMiddlewareEnvsResponse, err error) {
    if request == nil {
        request = NewDescribePlatformMiddlewareEnvsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribePlatformMiddlewareEnvs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePlatformMiddlewareEnvs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePlatformMiddlewareEnvsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePlatformMiddlewareKvBindsRequest() (request *DescribePlatformMiddlewareKvBindsRequest) {
    request = &DescribePlatformMiddlewareKvBindsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribePlatformMiddlewareKvBinds")
    
    
    return
}

func NewDescribePlatformMiddlewareKvBindsResponse() (response *DescribePlatformMiddlewareKvBindsResponse) {
    response = &DescribePlatformMiddlewareKvBindsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePlatformMiddlewareKvBinds
// This API is used to query the KV namespace binding list of the platform request middleware in a specified workspace (site). The bound variable names are injected into the runtime as global variables with the js_binding prefix for middleware scripts to call KV methods. The NamespaceId is the OeKvNsId used in other KV APIs.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribePlatformMiddlewareKvBinds(request *DescribePlatformMiddlewareKvBindsRequest) (response *DescribePlatformMiddlewareKvBindsResponse, err error) {
    return c.DescribePlatformMiddlewareKvBindsWithContext(context.Background(), request)
}

// DescribePlatformMiddlewareKvBinds
// This API is used to query the KV namespace binding list of the platform request middleware in a specified workspace (site). The bound variable names are injected into the runtime as global variables with the js_binding prefix for middleware scripts to call KV methods. The NamespaceId is the OeKvNsId used in other KV APIs.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) DescribePlatformMiddlewareKvBindsWithContext(ctx context.Context, request *DescribePlatformMiddlewareKvBindsRequest) (response *DescribePlatformMiddlewareKvBindsResponse, err error) {
    if request == nil {
        request = NewDescribePlatformMiddlewareKvBindsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribePlatformMiddlewareKvBinds")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePlatformMiddlewareKvBinds require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePlatformMiddlewareKvBindsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribePlatformMiddlewareTokenRequest() (request *DescribePlatformMiddlewareTokenRequest) {
    request = &DescribePlatformMiddlewareTokenRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribePlatformMiddlewareToken")
    
    
    return
}

func NewDescribePlatformMiddlewareTokenResponse() (response *DescribePlatformMiddlewareTokenResponse) {
    response = &DescribePlatformMiddlewareTokenResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribePlatformMiddlewareToken
// This API is used to query the upload Token for platform middleware.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribePlatformMiddlewareToken(request *DescribePlatformMiddlewareTokenRequest) (response *DescribePlatformMiddlewareTokenResponse, err error) {
    return c.DescribePlatformMiddlewareTokenWithContext(context.Background(), request)
}

// DescribePlatformMiddlewareToken
// This API is used to query the upload Token for platform middleware.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
//  UNKNOWNPARAMETER = "UnknownParameter"
func (c *Client) DescribePlatformMiddlewareTokenWithContext(ctx context.Context, request *DescribePlatformMiddlewareTokenRequest) (response *DescribePlatformMiddlewareTokenResponse, err error) {
    if request == nil {
        request = NewDescribePlatformMiddlewareTokenRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribePlatformMiddlewareToken")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribePlatformMiddlewareToken require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribePlatformMiddlewareTokenResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeProjectDatabasesRequest() (request *DescribeProjectDatabasesRequest) {
    request = &DescribeProjectDatabasesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeProjectDatabases")
    
    
    return
}

func NewDescribeProjectDatabasesResponse() (response *DescribeProjectDatabasesResponse) {
    response = &DescribeProjectDatabasesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeProjectDatabases
// This API is used to list the libraries bound to a project in descending order by binding time. Deleted libraries are not displayed.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeProjectDatabases(request *DescribeProjectDatabasesRequest) (response *DescribeProjectDatabasesResponse, err error) {
    return c.DescribeProjectDatabasesWithContext(context.Background(), request)
}

// DescribeProjectDatabases
// This API is used to list the libraries bound to a project in descending order by binding time. Deleted libraries are not displayed.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeProjectDatabasesWithContext(ctx context.Context, request *DescribeProjectDatabasesRequest) (response *DescribeProjectDatabasesResponse, err error) {
    if request == nil {
        request = NewDescribeProjectDatabasesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeProjectDatabases")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeProjectDatabases require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeProjectDatabasesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeProjectEnvsRequest() (request *DescribeProjectEnvsRequest) {
    request = &DescribeProjectEnvsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeProjectEnvs")
    
    
    return
}

func NewDescribeProjectEnvsResponse() (response *DescribeProjectEnvsResponse) {
    response = &DescribeProjectEnvsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeProjectEnvs
// This API is used to query project environment variables. If `Env` is not passed in, variables in all scopes are returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeProjectEnvs(request *DescribeProjectEnvsRequest) (response *DescribeProjectEnvsResponse, err error) {
    return c.DescribeProjectEnvsWithContext(context.Background(), request)
}

// DescribeProjectEnvs
// This API is used to query project environment variables. If `Env` is not passed in, variables in all scopes are returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeProjectEnvsWithContext(ctx context.Context, request *DescribeProjectEnvsRequest) (response *DescribeProjectEnvsResponse, err error) {
    if request == nil {
        request = NewDescribeProjectEnvsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeProjectEnvs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeProjectEnvs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeProjectEnvsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeProjectsRequest() (request *DescribeProjectsRequest) {
    request = &DescribeProjectsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeProjects")
    
    
    return
}

func NewDescribeProjectsResponse() (response *DescribeProjectsResponse) {
    response = &DescribeProjectsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeProjects
// This API is used to query projects under a site by page. Offset is the page offset, and the backend skips Offset * Limit items.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeProjects(request *DescribeProjectsRequest) (response *DescribeProjectsResponse, err error) {
    return c.DescribeProjectsWithContext(context.Background(), request)
}

// DescribeProjects
// This API is used to query projects under a site by page. Offset is the page offset, and the backend skips Offset * Limit items.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeProjectsWithContext(ctx context.Context, request *DescribeProjectsRequest) (response *DescribeProjectsResponse, err error) {
    if request == nil {
        request = NewDescribeProjectsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeProjects")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeProjects require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeProjectsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTimingFunctionAnalysisDataRequest() (request *DescribeTimingFunctionAnalysisDataRequest) {
    request = &DescribeTimingFunctionAnalysisDataRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeTimingFunctionAnalysisData")
    
    
    return
}

func NewDescribeTimingFunctionAnalysisDataResponse() (response *DescribeTimingFunctionAnalysisDataResponse) {
    response = &DescribeTimingFunctionAnalysisDataResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTimingFunctionAnalysisData
// This API is used to query the execution count, CPU time, wall-clock time, and percentile time series data of edge functions under a site or project.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeTimingFunctionAnalysisData(request *DescribeTimingFunctionAnalysisDataRequest) (response *DescribeTimingFunctionAnalysisDataResponse, err error) {
    return c.DescribeTimingFunctionAnalysisDataWithContext(context.Background(), request)
}

// DescribeTimingFunctionAnalysisData
// This API is used to query the execution count, CPU time, wall-clock time, and percentile time series data of edge functions under a site or project.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeTimingFunctionAnalysisDataWithContext(ctx context.Context, request *DescribeTimingFunctionAnalysisDataRequest) (response *DescribeTimingFunctionAnalysisDataResponse, err error) {
    if request == nil {
        request = NewDescribeTimingFunctionAnalysisDataRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeTimingFunctionAnalysisData")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTimingFunctionAnalysisData require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTimingFunctionAnalysisDataResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTimingFunctionRequestCountDataRequest() (request *DescribeTimingFunctionRequestCountDataRequest) {
    request = &DescribeTimingFunctionRequestCountDataRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeTimingFunctionRequestCountData")
    
    
    return
}

func NewDescribeTimingFunctionRequestCountDataResponse() (response *DescribeTimingFunctionRequestCountDataResponse) {
    response = &DescribeTimingFunctionRequestCountDataResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTimingFunctionRequestCountData
// This API is used to query the three time series curves of total requests, successful executions, and abnormal executions of edge functions under a site or project.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeTimingFunctionRequestCountData(request *DescribeTimingFunctionRequestCountDataRequest) (response *DescribeTimingFunctionRequestCountDataResponse, err error) {
    return c.DescribeTimingFunctionRequestCountDataWithContext(context.Background(), request)
}

// DescribeTimingFunctionRequestCountData
// This API is used to query the three time series curves of total requests, successful executions, and abnormal executions of edge functions under a site or project.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeTimingFunctionRequestCountDataWithContext(ctx context.Context, request *DescribeTimingFunctionRequestCountDataRequest) (response *DescribeTimingFunctionRequestCountDataResponse, err error) {
    if request == nil {
        request = NewDescribeTimingFunctionRequestCountDataRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeTimingFunctionRequestCountData")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTimingFunctionRequestCountData require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTimingFunctionRequestCountDataResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTimingL7StatusCategoryDataRequest() (request *DescribeTimingL7StatusCategoryDataRequest) {
    request = &DescribeTimingL7StatusCategoryDataRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeTimingL7StatusCategoryData")
    
    
    return
}

func NewDescribeTimingL7StatusCategoryDataResponse() (response *DescribeTimingL7StatusCategoryDataResponse) {
    response = &DescribeTimingL7StatusCategoryDataResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTimingL7StatusCategoryData
// This API is used to query the time series curves of L7 status code request counts for the five categories 1XX, 2XX, 3XX, 4XX, and 5XX under a site or a specified project.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeTimingL7StatusCategoryData(request *DescribeTimingL7StatusCategoryDataRequest) (response *DescribeTimingL7StatusCategoryDataResponse, err error) {
    return c.DescribeTimingL7StatusCategoryDataWithContext(context.Background(), request)
}

// DescribeTimingL7StatusCategoryData
// This API is used to query the time series curves of L7 status code request counts for the five categories 1XX, 2XX, 3XX, 4XX, and 5XX under a site or a specified project.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeTimingL7StatusCategoryDataWithContext(ctx context.Context, request *DescribeTimingL7StatusCategoryDataRequest) (response *DescribeTimingL7StatusCategoryDataResponse, err error) {
    if request == nil {
        request = NewDescribeTimingL7StatusCategoryDataRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeTimingL7StatusCategoryData")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTimingL7StatusCategoryData require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTimingL7StatusCategoryDataResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeZoneCustomDomainsRequest() (request *DescribeZoneCustomDomainsRequest) {
    request = &DescribeZoneCustomDomainsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeZoneCustomDomains")
    
    
    return
}

func NewDescribeZoneCustomDomainsResponse() (response *DescribeZoneCustomDomainsResponse) {
    response = &DescribeZoneCustomDomainsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeZoneCustomDomains
// This API is used to query the custom domain names and preset domain names of a project under a site.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeZoneCustomDomains(request *DescribeZoneCustomDomainsRequest) (response *DescribeZoneCustomDomainsResponse, err error) {
    return c.DescribeZoneCustomDomainsWithContext(context.Background(), request)
}

// DescribeZoneCustomDomains
// This API is used to query the custom domain names and preset domain names of a project under a site.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeZoneCustomDomainsWithContext(ctx context.Context, request *DescribeZoneCustomDomainsRequest) (response *DescribeZoneCustomDomainsResponse, err error) {
    if request == nil {
        request = NewDescribeZoneCustomDomainsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeZoneCustomDomains")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeZoneCustomDomains require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeZoneCustomDomainsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeZoneL7AnalysisDataRequest() (request *DescribeZoneL7AnalysisDataRequest) {
    request = &DescribeZoneL7AnalysisDataRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "DescribeZoneL7AnalysisData")
    
    
    return
}

func NewDescribeZoneL7AnalysisDataResponse() (response *DescribeZoneL7AnalysisDataResponse) {
    response = &DescribeZoneL7AnalysisDataResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeZoneL7AnalysisData
// This API is used to query Makers site-level L7 access time series data (traffic, requests, and bandwidth). The usage of wildcard domains and non-wildcard domains is automatically merged in the backend.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeZoneL7AnalysisData(request *DescribeZoneL7AnalysisDataRequest) (response *DescribeZoneL7AnalysisDataResponse, err error) {
    return c.DescribeZoneL7AnalysisDataWithContext(context.Background(), request)
}

// DescribeZoneL7AnalysisData
// This API is used to query Makers site-level L7 access time series data (traffic, requests, and bandwidth). The usage of wildcard domains and non-wildcard domains is automatically merged in the backend.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeZoneL7AnalysisDataWithContext(ctx context.Context, request *DescribeZoneL7AnalysisDataRequest) (response *DescribeZoneL7AnalysisDataResponse, err error) {
    if request == nil {
        request = NewDescribeZoneL7AnalysisDataRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "DescribeZoneL7AnalysisData")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeZoneL7AnalysisData require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeZoneL7AnalysisDataResponse()
    err = c.Send(request, response)
    return
}

func NewExecuteDatabaseStatementRequest() (request *ExecuteDatabaseStatementRequest) {
    request = &ExecuteDatabaseStatementRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ExecuteDatabaseStatement")
    
    
    return
}

func NewExecuteDatabaseStatementResponse() (response *ExecuteDatabaseStatementResponse) {
    response = &ExecuteDatabaseStatementResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ExecuteDatabaseStatement
// This API is used to perform PostgreSQL database management operations through the customer's own admin account.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ExecuteDatabaseStatement(request *ExecuteDatabaseStatementRequest) (response *ExecuteDatabaseStatementResponse, err error) {
    return c.ExecuteDatabaseStatementWithContext(context.Background(), request)
}

// ExecuteDatabaseStatement
// This API is used to perform PostgreSQL database management operations through the customer's own admin account.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ExecuteDatabaseStatementWithContext(ctx context.Context, request *ExecuteDatabaseStatementRequest) (response *ExecuteDatabaseStatementResponse, err error) {
    if request == nil {
        request = NewExecuteDatabaseStatementRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ExecuteDatabaseStatement")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ExecuteDatabaseStatement require credential")
    }

    request.SetContext(ctx)
    
    response = NewExecuteDatabaseStatementResponse()
    err = c.Send(request, response)
    return
}

func NewModifyDatabaseBindingRequest() (request *ModifyDatabaseBindingRequest) {
    request = &ModifyDatabaseBindingRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyDatabaseBinding")
    
    
    return
}

func NewModifyDatabaseBindingResponse() (response *ModifyDatabaseBindingResponse) {
    response = &ModifyDatabaseBindingResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyDatabaseBinding
// This API is used to modify the alias of an existing binding. If the alias remains unchanged, the operation succeeds directly. If the binding does not exist, `ResourceNotFound` is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCEINUSE_ALIAS = "ResourceInUse.Alias"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyDatabaseBinding(request *ModifyDatabaseBindingRequest) (response *ModifyDatabaseBindingResponse, err error) {
    return c.ModifyDatabaseBindingWithContext(context.Background(), request)
}

// ModifyDatabaseBinding
// This API is used to modify the alias of an existing binding. If the alias remains unchanged, the operation succeeds directly. If the binding does not exist, `ResourceNotFound` is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCEINUSE_ALIAS = "ResourceInUse.Alias"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyDatabaseBindingWithContext(ctx context.Context, request *ModifyDatabaseBindingRequest) (response *ModifyDatabaseBindingResponse, err error) {
    if request == nil {
        request = NewModifyDatabaseBindingRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyDatabaseBinding")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyDatabaseBinding require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyDatabaseBindingResponse()
    err = c.Send(request, response)
    return
}

func NewModifyDomainHttpConfigRequest() (request *ModifyDomainHttpConfigRequest) {
    request = &ModifyDomainHttpConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyDomainHttpConfig")
    
    
    return
}

func NewModifyDomainHttpConfigResponse() (response *ModifyDomainHttpConfigResponse) {
    response = &ModifyDomainHttpConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyDomainHttpConfig
// This API is used to modify the HTTP configuration of a domain name, including IPv6, HTTP/2, OCSP stapling, forced HTTPS redirect, and HSTS. Configuration items that are not passed in remain unchanged.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyDomainHttpConfig(request *ModifyDomainHttpConfigRequest) (response *ModifyDomainHttpConfigResponse, err error) {
    return c.ModifyDomainHttpConfigWithContext(context.Background(), request)
}

// ModifyDomainHttpConfig
// This API is used to modify the HTTP configuration of a domain name, including IPv6, HTTP/2, OCSP stapling, forced HTTPS redirect, and HSTS. Configuration items that are not passed in remain unchanged.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyDomainHttpConfigWithContext(ctx context.Context, request *ModifyDomainHttpConfigRequest) (response *ModifyDomainHttpConfigResponse, err error) {
    if request == nil {
        request = NewModifyDomainHttpConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyDomainHttpConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyDomainHttpConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyDomainHttpConfigResponse()
    err = c.Send(request, response)
    return
}

func NewModifyEnvironmentRequest() (request *ModifyEnvironmentRequest) {
    request = &ModifyEnvironmentRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyEnvironment")
    
    
    return
}

func NewModifyEnvironmentResponse() (response *ModifyEnvironmentResponse) {
    response = &ModifyEnvironmentResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyEnvironment
// This API is used to modify the name, associated branch, auto-deployment switch, or environment-specific environment variables of a project environment. The environment is located by `ProjectId` + `Slug`, and `Slug` cannot be modified. The names of built-in environments (`Production` and `Preview`) cannot be modified. `Production` is always automatically deployed, and `AutoDeploy` does not take effect for it. When `EnvVars` is passed in, all environment variables visible in this environment are replaced.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyEnvironment(request *ModifyEnvironmentRequest) (response *ModifyEnvironmentResponse, err error) {
    return c.ModifyEnvironmentWithContext(context.Background(), request)
}

// ModifyEnvironment
// This API is used to modify the name, associated branch, auto-deployment switch, or environment-specific environment variables of a project environment. The environment is located by `ProjectId` + `Slug`, and `Slug` cannot be modified. The names of built-in environments (`Production` and `Preview`) cannot be modified. `Production` is always automatically deployed, and `AutoDeploy` does not take effect for it. When `EnvVars` is passed in, all environment variables visible in this environment are replaced.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyEnvironmentWithContext(ctx context.Context, request *ModifyEnvironmentRequest) (response *ModifyEnvironmentResponse, err error) {
    if request == nil {
        request = NewModifyEnvironmentRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyEnvironment")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyEnvironment require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyEnvironmentResponse()
    err = c.Send(request, response)
    return
}

func NewModifyEventSubscriptionsRequest() (request *ModifyEventSubscriptionsRequest) {
    request = &ModifyEventSubscriptionsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyEventSubscriptions")
    
    
    return
}

func NewModifyEventSubscriptionsResponse() (response *ModifyEventSubscriptionsResponse) {
    response = &ModifyEventSubscriptionsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyEventSubscriptions
// This API is used to modify the project scope, event types, push URL, authentication Token, or enablement status of an existing event subscription under a site. The subscription is located by SubscriptionId, and the notification method cannot be modified. Fields that are not passed in remain unchanged. If ProjectIds or EventTypes are passed in, they are replaced as a whole. At least one modifiable field must be passed in.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyEventSubscriptions(request *ModifyEventSubscriptionsRequest) (response *ModifyEventSubscriptionsResponse, err error) {
    return c.ModifyEventSubscriptionsWithContext(context.Background(), request)
}

// ModifyEventSubscriptions
// This API is used to modify the project scope, event types, push URL, authentication Token, or enablement status of an existing event subscription under a site. The subscription is located by SubscriptionId, and the notification method cannot be modified. Fields that are not passed in remain unchanged. If ProjectIds or EventTypes are passed in, they are replaced as a whole. At least one modifiable field must be passed in.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ModifyEventSubscriptionsWithContext(ctx context.Context, request *ModifyEventSubscriptionsRequest) (response *ModifyEventSubscriptionsResponse, err error) {
    if request == nil {
        request = NewModifyEventSubscriptionsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyEventSubscriptions")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyEventSubscriptions require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyEventSubscriptionsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyPlatformMiddlewareRequest() (request *ModifyPlatformMiddlewareRequest) {
    request = &ModifyPlatformMiddlewareRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyPlatformMiddleware")
    
    
    return
}

func NewModifyPlatformMiddlewareResponse() (response *ModifyPlatformMiddlewareResponse) {
    response = &ModifyPlatformMiddlewareResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyPlatformMiddleware
// This API is used to modify platform request middleware.
//
// This API cannot be used to directly upload files or code content. The correct steps are as follows:
//
// 
//
// 1. Use DescribePlatformMiddlewareToken to query the Tencent Cloud COS temporary key.
//
// 2. Use the temporary key obtained in step 1 to upload the middleware content to the platform COS bucket.
//
// 3. Call this API and pass in the SourceKey and FileName returned by DescribePlatformMiddlewareToken.
//
// 
//
// Otherwise, this API reports an error.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) ModifyPlatformMiddleware(request *ModifyPlatformMiddlewareRequest) (response *ModifyPlatformMiddlewareResponse, err error) {
    return c.ModifyPlatformMiddlewareWithContext(context.Background(), request)
}

// ModifyPlatformMiddleware
// This API is used to modify platform request middleware.
//
// This API cannot be used to directly upload files or code content. The correct steps are as follows:
//
// 
//
// 1. Use DescribePlatformMiddlewareToken to query the Tencent Cloud COS temporary key.
//
// 2. Use the temporary key obtained in step 1 to upload the middleware content to the platform COS bucket.
//
// 3. Call this API and pass in the SourceKey and FileName returned by DescribePlatformMiddlewareToken.
//
// 
//
// Otherwise, this API reports an error.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) ModifyPlatformMiddlewareWithContext(ctx context.Context, request *ModifyPlatformMiddlewareRequest) (response *ModifyPlatformMiddlewareResponse, err error) {
    if request == nil {
        request = NewModifyPlatformMiddlewareRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyPlatformMiddleware")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyPlatformMiddleware require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyPlatformMiddlewareResponse()
    err = c.Send(request, response)
    return
}

func NewModifyPlatformMiddlewareEnvsRequest() (request *ModifyPlatformMiddlewareEnvsRequest) {
    request = &ModifyPlatformMiddlewareEnvsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyPlatformMiddlewareEnvs")
    
    
    return
}

func NewModifyPlatformMiddlewareEnvsResponse() (response *ModifyPlatformMiddlewareEnvsResponse) {
    response = &ModifyPlatformMiddlewareEnvsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyPlatformMiddlewareEnvs
// This API is used to fully overwrite the environment variables of the platform request middleware for the site based on the complete target list, with a maximum of 64 items. Variables that are not passed in will be deleted. After a successful save, if the middleware has been published, the original text will be re-read from COS and the js_mod will be recompiled and delivered, without refreshing the wildcard domain. On success, the same Envs structure as the query API is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) ModifyPlatformMiddlewareEnvs(request *ModifyPlatformMiddlewareEnvsRequest) (response *ModifyPlatformMiddlewareEnvsResponse, err error) {
    return c.ModifyPlatformMiddlewareEnvsWithContext(context.Background(), request)
}

// ModifyPlatformMiddlewareEnvs
// This API is used to fully overwrite the environment variables of the platform request middleware for the site based on the complete target list, with a maximum of 64 items. Variables that are not passed in will be deleted. After a successful save, if the middleware has been published, the original text will be re-read from COS and the js_mod will be recompiled and delivered, without refreshing the wildcard domain. On success, the same Envs structure as the query API is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) ModifyPlatformMiddlewareEnvsWithContext(ctx context.Context, request *ModifyPlatformMiddlewareEnvsRequest) (response *ModifyPlatformMiddlewareEnvsResponse, err error) {
    if request == nil {
        request = NewModifyPlatformMiddlewareEnvsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyPlatformMiddlewareEnvs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyPlatformMiddlewareEnvs require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyPlatformMiddlewareEnvsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyPlatformMiddlewareKvBindsRequest() (request *ModifyPlatformMiddlewareKvBindsRequest) {
    request = &ModifyPlatformMiddlewareKvBindsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyPlatformMiddlewareKvBinds")
    
    
    return
}

func NewModifyPlatformMiddlewareKvBindsResponse() (response *ModifyPlatformMiddlewareKvBindsResponse) {
    response = &ModifyPlatformMiddlewareKvBindsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyPlatformMiddlewareKvBinds
// This API is used to fully overwrite the KV bindings of the platform request middleware for the site based on the complete target list, and refresh all platform wildcard domains of the site. Pass an empty array to clear all bindings. A namespace can be bound only once in the same site, and variable names cannot be duplicated.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) ModifyPlatformMiddlewareKvBinds(request *ModifyPlatformMiddlewareKvBindsRequest) (response *ModifyPlatformMiddlewareKvBindsResponse, err error) {
    return c.ModifyPlatformMiddlewareKvBindsWithContext(context.Background(), request)
}

// ModifyPlatformMiddlewareKvBinds
// This API is used to fully overwrite the KV bindings of the platform request middleware for the site based on the complete target list, and refresh all platform wildcard domains of the site. Pass an empty array to clear all bindings. A namespace can be bound only once in the same site, and variable names cannot be duplicated.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) ModifyPlatformMiddlewareKvBindsWithContext(ctx context.Context, request *ModifyPlatformMiddlewareKvBindsRequest) (response *ModifyPlatformMiddlewareKvBindsResponse, err error) {
    if request == nil {
        request = NewModifyPlatformMiddlewareKvBindsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyPlatformMiddlewareKvBinds")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyPlatformMiddlewareKvBinds require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyPlatformMiddlewareKvBindsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyProjectRequest() (request *ModifyProjectRequest) {
    request = &ModifyProjectRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyProject")
    
    
    return
}

func NewModifyProjectResponse() (response *ModifyProjectResponse) {
    response = &ModifyProjectResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyProject
// This API is used to modify the project name and build configuration. Fields that are not passed retain their original values.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyProject(request *ModifyProjectRequest) (response *ModifyProjectResponse, err error) {
    return c.ModifyProjectWithContext(context.Background(), request)
}

// ModifyProject
// This API is used to modify the project name and build configuration. Fields that are not passed retain their original values.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyProjectWithContext(ctx context.Context, request *ModifyProjectRequest) (response *ModifyProjectResponse, err error) {
    if request == nil {
        request = NewModifyProjectRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyProject")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyProject require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyProjectResponse()
    err = c.Send(request, response)
    return
}

func NewModifyProjectEnvsRequest() (request *ModifyProjectEnvsRequest) {
    request = &ModifyProjectEnvsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyProjectEnvs")
    
    
    return
}

func NewModifyProjectEnvsResponse() (response *ModifyProjectEnvsResponse) {
    response = &ModifyProjectEnvsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyProjectEnvs
// This API is used to write environment variables based on the passed-in `EnvVars`.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyProjectEnvs(request *ModifyProjectEnvsRequest) (response *ModifyProjectEnvsResponse, err error) {
    return c.ModifyProjectEnvsWithContext(context.Background(), request)
}

// ModifyProjectEnvs
// This API is used to write environment variables based on the passed-in `EnvVars`.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyProjectEnvsWithContext(ctx context.Context, request *ModifyProjectEnvsRequest) (response *ModifyProjectEnvsResponse, err error) {
    if request == nil {
        request = NewModifyProjectEnvsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyProjectEnvs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyProjectEnvs require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyProjectEnvsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyZoneCustomDomainEnvRequest() (request *ModifyZoneCustomDomainEnvRequest) {
    request = &ModifyZoneCustomDomainEnvRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "ModifyZoneCustomDomainEnv")
    
    
    return
}

func NewModifyZoneCustomDomainEnvResponse() (response *ModifyZoneCustomDomainEnvResponse) {
    response = &ModifyZoneCustomDomainEnvResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyZoneCustomDomainEnv
// This API is used to switch a bound custom domain to another environment.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyZoneCustomDomainEnv(request *ModifyZoneCustomDomainEnvRequest) (response *ModifyZoneCustomDomainEnvResponse, err error) {
    return c.ModifyZoneCustomDomainEnvWithContext(context.Background(), request)
}

// ModifyZoneCustomDomainEnv
// This API is used to switch a bound custom domain to another environment.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_QUOTA = "LimitExceeded.Quota"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) ModifyZoneCustomDomainEnvWithContext(ctx context.Context, request *ModifyZoneCustomDomainEnvRequest) (response *ModifyZoneCustomDomainEnvResponse, err error) {
    if request == nil {
        request = NewModifyZoneCustomDomainEnvRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "ModifyZoneCustomDomainEnv")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyZoneCustomDomainEnv require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyZoneCustomDomainEnvResponse()
    err = c.Send(request, response)
    return
}

func NewPutKVRecordRequest() (request *PutKVRecordRequest) {
    request = &PutKVRecordRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "PutKVRecord")
    
    
    return
}

func NewPutKVRecordResponse() (response *PutKVRecordResponse) {
    response = &PutKVRecordResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// PutKVRecord
// This API is used to write a single text record. If the key already exists, its value is overwritten. Setting an expiration time is not supported. Storage capacity limits only block writes. If the write operation quota is also reached, LimitExceeded.CreateKvStorageQuotaExceeded is returned first. No business fields are returned on success.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_CREATEKVSTORAGEQUOTAEXCEEDED = "LimitExceeded.CreateKvStorageQuotaExceeded"
//  LIMITEXCEEDED_KVOPERATIONQUOTAEXCEEDED = "LimitExceeded.KVOperationQuotaExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) PutKVRecord(request *PutKVRecordRequest) (response *PutKVRecordResponse, err error) {
    return c.PutKVRecordWithContext(context.Background(), request)
}

// PutKVRecord
// This API is used to write a single text record. If the key already exists, its value is overwritten. Setting an expiration time is not supported. Storage capacity limits only block writes. If the write operation quota is also reached, LimitExceeded.CreateKvStorageQuotaExceeded is returned first. No business fields are returned on success.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  LIMITEXCEEDED_CREATEKVSTORAGEQUOTAEXCEEDED = "LimitExceeded.CreateKvStorageQuotaExceeded"
//  LIMITEXCEEDED_KVOPERATIONQUOTAEXCEEDED = "LimitExceeded.KVOperationQuotaExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) PutKVRecordWithContext(ctx context.Context, request *PutKVRecordRequest) (response *PutKVRecordResponse, err error) {
    if request == nil {
        request = NewPutKVRecordRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "PutKVRecord")
    
    if c.GetCredential() == nil {
        return nil, errors.New("PutKVRecord require credential")
    }

    request.SetContext(ctx)
    
    response = NewPutKVRecordResponse()
    err = c.Send(request, response)
    return
}

func NewRevealDatabaseCredentialRequest() (request *RevealDatabaseCredentialRequest) {
    request = &RevealDatabaseCredentialRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "RevealDatabaseCredential")
    
    
    return
}

func NewRevealDatabaseCredentialResponse() (response *RevealDatabaseCredentialResponse) {
    response = &RevealDatabaseCredentialResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RevealDatabaseCredential
// This API is used to deliver the pk_, sk_, and URL of the Data API. The database must be READY. Scope only accepts authenticator. The database password is not returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) RevealDatabaseCredential(request *RevealDatabaseCredentialRequest) (response *RevealDatabaseCredentialResponse, err error) {
    return c.RevealDatabaseCredentialWithContext(context.Background(), request)
}

// RevealDatabaseCredential
// This API is used to deliver the pk_, sk_, and URL of the Data API. The database must be READY. Scope only accepts authenticator. The database password is not returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) RevealDatabaseCredentialWithContext(ctx context.Context, request *RevealDatabaseCredentialRequest) (response *RevealDatabaseCredentialResponse, err error) {
    if request == nil {
        request = NewRevealDatabaseCredentialRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "RevealDatabaseCredential")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RevealDatabaseCredential require credential")
    }

    request.SetContext(ctx)
    
    response = NewRevealDatabaseCredentialResponse()
    err = c.Send(request, response)
    return
}

func NewRevertDeploymentRequest() (request *RevertDeploymentRequest) {
    request = &RevertDeploymentRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "RevertDeployment")
    
    
    return
}

func NewRevertDeploymentResponse() (response *RevertDeploymentResponse) {
    response = &RevertDeploymentResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RevertDeployment
// This API is used to switch the production environment to a specified historical deployment. The preset domain and the Production custom domain point to it, and it is set as the current production version. You can only switch to a deployment whose Env is Production and Status is Success. Otherwise, ResourceNotFound is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) RevertDeployment(request *RevertDeploymentRequest) (response *RevertDeploymentResponse, err error) {
    return c.RevertDeploymentWithContext(context.Background(), request)
}

// RevertDeployment
// This API is used to switch the production environment to a specified historical deployment. The preset domain and the Production custom domain point to it, and it is set as the current production version. You can only switch to a deployment whose Env is Production and Status is Success. Otherwise, ResourceNotFound is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) RevertDeploymentWithContext(ctx context.Context, request *RevertDeploymentRequest) (response *RevertDeploymentResponse, err error) {
    if request == nil {
        request = NewRevertDeploymentRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "RevertDeployment")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RevertDeployment require credential")
    }

    request.SetContext(ctx)
    
    response = NewRevertDeploymentResponse()
    err = c.Send(request, response)
    return
}

func NewRotateDatabaseCredentialRequest() (request *RotateDatabaseCredentialRequest) {
    request = &RotateDatabaseCredentialRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "RotateDatabaseCredential")
    
    
    return
}

func NewRotateDatabaseCredentialResponse() (response *RotateDatabaseCredentialResponse) {
    response = &RotateDatabaseCredentialResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RotateDatabaseCredential
// This API is used to update the key information `PUBLISHABLE_KEY` and `SECRET_KEY`. The old keys become invalid immediately after the update. The project needs to be redeployed to use the new keys, and access will be interrupted during the process.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) RotateDatabaseCredential(request *RotateDatabaseCredentialRequest) (response *RotateDatabaseCredentialResponse, err error) {
    return c.RotateDatabaseCredentialWithContext(context.Background(), request)
}

// RotateDatabaseCredential
// This API is used to update the key information `PUBLISHABLE_KEY` and `SECRET_KEY`. The old keys become invalid immediately after the update. The project needs to be redeployed to use the new keys, and access will be interrupted during the process.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) RotateDatabaseCredentialWithContext(ctx context.Context, request *RotateDatabaseCredentialRequest) (response *RotateDatabaseCredentialResponse, err error) {
    if request == nil {
        request = NewRotateDatabaseCredentialRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "RotateDatabaseCredential")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RotateDatabaseCredential require credential")
    }

    request.SetContext(ctx)
    
    response = NewRotateDatabaseCredentialResponse()
    err = c.Send(request, response)
    return
}

func NewUnbindDatabaseRequest() (request *UnbindDatabaseRequest) {
    request = &UnbindDatabaseRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "UnbindDatabase")
    
    
    return
}

func NewUnbindDatabaseResponse() (response *UnbindDatabaseResponse) {
    response = &UnbindDatabaseResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UnbindDatabase
// This API is used to delete a binding between a database and a project. It does not delete the database or the project. If the binding does not exist, ResourceNotFound is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) UnbindDatabase(request *UnbindDatabaseRequest) (response *UnbindDatabaseResponse, err error) {
    return c.UnbindDatabaseWithContext(context.Background(), request)
}

// UnbindDatabase
// This API is used to delete a binding between a database and a project. It does not delete the database or the project. If the binding does not exist, ResourceNotFound is returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) UnbindDatabaseWithContext(ctx context.Context, request *UnbindDatabaseRequest) (response *UnbindDatabaseResponse, err error) {
    if request == nil {
        request = NewUnbindDatabaseRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "UnbindDatabase")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UnbindDatabase require credential")
    }

    request.SetContext(ctx)
    
    response = NewUnbindDatabaseResponse()
    err = c.Send(request, response)
    return
}

func NewUnbindKVNamespaceFromProjectRequest() (request *UnbindKVNamespaceFromProjectRequest) {
    request = &UnbindKVNamespaceFromProjectRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("makers", APIVersion, "UnbindKVNamespaceFromProject")
    
    
    return
}

func NewUnbindKVNamespaceFromProjectResponse() (response *UnbindKVNamespaceFromProjectResponse) {
    response = &UnbindKVNamespaceFromProjectResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UnbindKVNamespaceFromProject
// This API is used to unbind a new KV namespace from a project under a specified site. If both are still valid, repeated unbinding succeeds even if the binding no longer exists. Project validation may return ResourceNotFound. Unbinding only modifies the management plane configuration and does not revoke access rights of deployed versions in real time. The change takes effect only after the original deployment is redeployed or the related configuration is refreshed. No business fields are returned on success.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) UnbindKVNamespaceFromProject(request *UnbindKVNamespaceFromProjectRequest) (response *UnbindKVNamespaceFromProjectResponse, err error) {
    return c.UnbindKVNamespaceFromProjectWithContext(context.Background(), request)
}

// UnbindKVNamespaceFromProject
// This API is used to unbind a new KV namespace from a project under a specified site. If both are still valid, repeated unbinding succeeds even if the binding no longer exists. Project validation may return ResourceNotFound. Unbinding only modifies the management plane configuration and does not revoke access rights of deployed versions in real time. The change takes effect only after the original deployment is redeployed or the related configuration is refreshed. No business fields are returned on success.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_SECURITY = "InvalidParameter.Security"
//  LIMITEXCEEDED = "LimitExceeded"
//  REQUESTLIMITEXCEEDED = "RequestLimitExceeded"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNAUTHORIZEDOPERATION = "UnauthorizedOperation"
func (c *Client) UnbindKVNamespaceFromProjectWithContext(ctx context.Context, request *UnbindKVNamespaceFromProjectRequest) (response *UnbindKVNamespaceFromProjectResponse, err error) {
    if request == nil {
        request = NewUnbindKVNamespaceFromProjectRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "makers", APIVersion, "UnbindKVNamespaceFromProject")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UnbindKVNamespaceFromProject require credential")
    }

    request.SetContext(ctx)
    
    response = NewUnbindKVNamespaceFromProjectResponse()
    err = c.Send(request, response)
    return
}
