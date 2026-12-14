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

package v20260715

import (
    "context"
    "errors"
    "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/profile"
)

const APIVersion = "2026-07-15"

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


func NewAddConsoleUsersRequest() (request *AddConsoleUsersRequest) {
    request = &AddConsoleUsersRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "AddConsoleUsers")
    
    
    return
}

func NewAddConsoleUsersResponse() (response *AddConsoleUsersResponse) {
    response = &AddConsoleUsersResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// AddConsoleUsers
// This API is used to add a console user. This is a console-level API and can only be called in the central region: for the China site, pass in `ap-guangzhou`; for the international site, pass in `ap-singapore`. Calling this API in other regions will return `UnsupportedRegion`.
func (c *Client) AddConsoleUsers(request *AddConsoleUsersRequest) (response *AddConsoleUsersResponse, err error) {
    return c.AddConsoleUsersWithContext(context.Background(), request)
}

// AddConsoleUsers
// This API is used to add a console user. This is a console-level API and can only be called in the central region: for the China site, pass in `ap-guangzhou`; for the international site, pass in `ap-singapore`. Calling this API in other regions will return `UnsupportedRegion`.
func (c *Client) AddConsoleUsersWithContext(ctx context.Context, request *AddConsoleUsersRequest) (response *AddConsoleUsersResponse, err error) {
    if request == nil {
        request = NewAddConsoleUsersRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "AddConsoleUsers")
    
    if c.GetCredential() == nil {
        return nil, errors.New("AddConsoleUsers require credential")
    }

    request.SetContext(ctx)
    
    response = NewAddConsoleUsersResponse()
    err = c.Send(request, response)
    return
}

func NewAddWorkspaceGroupsRequest() (request *AddWorkspaceGroupsRequest) {
    request = &AddWorkspaceGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "AddWorkspaceGroups")
    
    
    return
}

func NewAddWorkspaceGroupsResponse() (response *AddWorkspaceGroupsResponse) {
    response = &AddWorkspaceGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// AddWorkspaceGroups
// This API is used to add a workspace user group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_SERVICEERROR = "FailedOperation.ServiceError"
//  FAILEDOPERATION_TENCENTCLOUDSDKERROR = "FailedOperation.TencentCloudSDKError"
//  INTERNALERROR_INTERFACECALLERROR = "InternalError.InterfaceCallError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_JWTAUTHFAILURE = "InvalidParameter.JWTAuthFailure"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED_WORKSPACEGROUPMEMBERQUOTA = "LimitExceeded.WorkspaceGroupMemberQuota"
//  LIMITEXCEEDED_WORKSPACEGROUPQUOTA = "LimitExceeded.WorkspaceGroupQuota"
//  LIMITEXCEEDED_WORKSPACEUSERQUOTA = "LimitExceeded.WorkspaceUserQuota"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) AddWorkspaceGroups(request *AddWorkspaceGroupsRequest) (response *AddWorkspaceGroupsResponse, err error) {
    return c.AddWorkspaceGroupsWithContext(context.Background(), request)
}

// AddWorkspaceGroups
// This API is used to add a workspace user group.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_SERVICEERROR = "FailedOperation.ServiceError"
//  FAILEDOPERATION_TENCENTCLOUDSDKERROR = "FailedOperation.TencentCloudSDKError"
//  INTERNALERROR_INTERFACECALLERROR = "InternalError.InterfaceCallError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_JWTAUTHFAILURE = "InvalidParameter.JWTAuthFailure"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED_WORKSPACEGROUPMEMBERQUOTA = "LimitExceeded.WorkspaceGroupMemberQuota"
//  LIMITEXCEEDED_WORKSPACEGROUPQUOTA = "LimitExceeded.WorkspaceGroupQuota"
//  LIMITEXCEEDED_WORKSPACEUSERQUOTA = "LimitExceeded.WorkspaceUserQuota"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) AddWorkspaceGroupsWithContext(ctx context.Context, request *AddWorkspaceGroupsRequest) (response *AddWorkspaceGroupsResponse, err error) {
    if request == nil {
        request = NewAddWorkspaceGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "AddWorkspaceGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("AddWorkspaceGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewAddWorkspaceGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewAddWorkspaceUsersRequest() (request *AddWorkspaceUsersRequest) {
    request = &AddWorkspaceUsersRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "AddWorkspaceUsers")
    
    
    return
}

func NewAddWorkspaceUsersResponse() (response *AddWorkspaceUsersResponse) {
    response = &AddWorkspaceUsersResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// AddWorkspaceUsers
// This API is used to create user groups.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_SERVICEERROR = "FailedOperation.ServiceError"
//  FAILEDOPERATION_TENCENTCLOUDSDKERROR = "FailedOperation.TencentCloudSDKError"
//  INTERNALERROR_INTERFACECALLERROR = "InternalError.InterfaceCallError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_JWTAUTHFAILURE = "InvalidParameter.JWTAuthFailure"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED_WORKSPACEUSERQUOTA = "LimitExceeded.WorkspaceUserQuota"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) AddWorkspaceUsers(request *AddWorkspaceUsersRequest) (response *AddWorkspaceUsersResponse, err error) {
    return c.AddWorkspaceUsersWithContext(context.Background(), request)
}

// AddWorkspaceUsers
// This API is used to create user groups.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_SERVICEERROR = "FailedOperation.ServiceError"
//  FAILEDOPERATION_TENCENTCLOUDSDKERROR = "FailedOperation.TencentCloudSDKError"
//  INTERNALERROR_INTERFACECALLERROR = "InternalError.InterfaceCallError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETER_JWTAUTHFAILURE = "InvalidParameter.JWTAuthFailure"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  LIMITEXCEEDED_WORKSPACEUSERQUOTA = "LimitExceeded.WorkspaceUserQuota"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) AddWorkspaceUsersWithContext(ctx context.Context, request *AddWorkspaceUsersRequest) (response *AddWorkspaceUsersResponse, err error) {
    if request == nil {
        request = NewAddWorkspaceUsersRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "AddWorkspaceUsers")
    
    if c.GetCredential() == nil {
        return nil, errors.New("AddWorkspaceUsers require credential")
    }

    request.SetContext(ctx)
    
    response = NewAddWorkspaceUsersResponse()
    err = c.Send(request, response)
    return
}

func NewBatchAttachAssetTagRequest() (request *BatchAttachAssetTagRequest) {
    request = &BatchAttachAssetTagRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "BatchAttachAssetTag")
    
    
    return
}

func NewBatchAttachAssetTagResponse() (response *BatchAttachAssetTagResponse) {
    response = &BatchAttachAssetTagResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// BatchAttachAssetTag
// This API is used to tag multiple assets in batches, process them independently by asset dimension, and support simultaneous updates of asset-level tags and field-level tags.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) BatchAttachAssetTag(request *BatchAttachAssetTagRequest) (response *BatchAttachAssetTagResponse, err error) {
    return c.BatchAttachAssetTagWithContext(context.Background(), request)
}

// BatchAttachAssetTag
// This API is used to tag multiple assets in batches, process them independently by asset dimension, and support simultaneous updates of asset-level tags and field-level tags.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) BatchAttachAssetTagWithContext(ctx context.Context, request *BatchAttachAssetTagRequest) (response *BatchAttachAssetTagResponse, err error) {
    if request == nil {
        request = NewBatchAttachAssetTagRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "BatchAttachAssetTag")
    
    if c.GetCredential() == nil {
        return nil, errors.New("BatchAttachAssetTag require credential")
    }

    request.SetContext(ctx)
    
    response = NewBatchAttachAssetTagResponse()
    err = c.Send(request, response)
    return
}

func NewCreateAnalysisSpaceRequest() (request *CreateAnalysisSpaceRequest) {
    request = &CreateAnalysisSpaceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "CreateAnalysisSpace")
    
    
    return
}

func NewCreateAnalysisSpaceResponse() (response *CreateAnalysisSpaceResponse) {
    response = &CreateAnalysisSpaceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateAnalysisSpace
// This API is used to create an analysis space and bind four types of resources: TABLE, SEMANTIC_MODEL, ENTITY, and LOGICAL_VIEW. The backend validates the format of ResourceId and the validity of upstream resources by resource type. If the creation succeeds, AnalysisSpaceId is returned.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) CreateAnalysisSpace(request *CreateAnalysisSpaceRequest) (response *CreateAnalysisSpaceResponse, err error) {
    return c.CreateAnalysisSpaceWithContext(context.Background(), request)
}

// CreateAnalysisSpace
// This API is used to create an analysis space and bind four types of resources: TABLE, SEMANTIC_MODEL, ENTITY, and LOGICAL_VIEW. The backend validates the format of ResourceId and the validity of upstream resources by resource type. If the creation succeeds, AnalysisSpaceId is returned.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) CreateAnalysisSpaceWithContext(ctx context.Context, request *CreateAnalysisSpaceRequest) (response *CreateAnalysisSpaceResponse, err error) {
    if request == nil {
        request = NewCreateAnalysisSpaceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "CreateAnalysisSpace")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateAnalysisSpace require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateAnalysisSpaceResponse()
    err = c.Send(request, response)
    return
}

func NewCreateCatalogRequest() (request *CreateCatalogRequest) {
    request = &CreateCatalogRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "CreateCatalog")
    
    
    return
}

func NewCreateCatalogResponse() (response *CreateCatalogResponse) {
    response = &CreateCatalogResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateCatalog
// This API is used to create a data catalog.
//
// error code that may be returned:
//  FAILEDOPERATION_DUPLICATEANACATALOG = "FailedOperation.DuplicateAnaCatalog"
//  FAILEDOPERATION_DUPLICATEDEFAULTANACATALOG = "FailedOperation.DuplicateDefaultAnaCatalog"
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  LIMITEXCEEDED_SETATSCATALOGLIMITEXCEEDED = "LimitExceeded.SetatsCatalogLimitExceeded"
//  RESOURCEINUSE_CATALOGALREADYEXISTS = "ResourceInUse.CatalogAlreadyExists"
func (c *Client) CreateCatalog(request *CreateCatalogRequest) (response *CreateCatalogResponse, err error) {
    return c.CreateCatalogWithContext(context.Background(), request)
}

// CreateCatalog
// This API is used to create a data catalog.
//
// error code that may be returned:
//  FAILEDOPERATION_DUPLICATEANACATALOG = "FailedOperation.DuplicateAnaCatalog"
//  FAILEDOPERATION_DUPLICATEDEFAULTANACATALOG = "FailedOperation.DuplicateDefaultAnaCatalog"
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  LIMITEXCEEDED_SETATSCATALOGLIMITEXCEEDED = "LimitExceeded.SetatsCatalogLimitExceeded"
//  RESOURCEINUSE_CATALOGALREADYEXISTS = "ResourceInUse.CatalogAlreadyExists"
func (c *Client) CreateCatalogWithContext(ctx context.Context, request *CreateCatalogRequest) (response *CreateCatalogResponse, err error) {
    if request == nil {
        request = NewCreateCatalogRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "CreateCatalog")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateCatalog require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateCatalogResponse()
    err = c.Send(request, response)
    return
}

func NewCreateConsoleGroupRequest() (request *CreateConsoleGroupRequest) {
    request = &CreateConsoleGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "CreateConsoleGroup")
    
    
    return
}

func NewCreateConsoleGroupResponse() (response *CreateConsoleGroupResponse) {
    response = &CreateConsoleGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateConsoleGroup
// This API is used to create a console user group. This is a console-level API and can only be called in central regions: for the China site, pass in ap-guangzhou; for the international site, pass in ap-singapore. If it is called in other regions, UnsupportedRegion will be returned.
//
// error code that may be returned:
//  FAILEDOPERATION_DUPLICATEANACATALOG = "FailedOperation.DuplicateAnaCatalog"
//  FAILEDOPERATION_DUPLICATEDEFAULTANACATALOG = "FailedOperation.DuplicateDefaultAnaCatalog"
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  LIMITEXCEEDED_SETATSCATALOGLIMITEXCEEDED = "LimitExceeded.SetatsCatalogLimitExceeded"
//  RESOURCEINUSE_CATALOGALREADYEXISTS = "ResourceInUse.CatalogAlreadyExists"
func (c *Client) CreateConsoleGroup(request *CreateConsoleGroupRequest) (response *CreateConsoleGroupResponse, err error) {
    return c.CreateConsoleGroupWithContext(context.Background(), request)
}

// CreateConsoleGroup
// This API is used to create a console user group. This is a console-level API and can only be called in central regions: for the China site, pass in ap-guangzhou; for the international site, pass in ap-singapore. If it is called in other regions, UnsupportedRegion will be returned.
//
// error code that may be returned:
//  FAILEDOPERATION_DUPLICATEANACATALOG = "FailedOperation.DuplicateAnaCatalog"
//  FAILEDOPERATION_DUPLICATEDEFAULTANACATALOG = "FailedOperation.DuplicateDefaultAnaCatalog"
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  LIMITEXCEEDED_SETATSCATALOGLIMITEXCEEDED = "LimitExceeded.SetatsCatalogLimitExceeded"
//  RESOURCEINUSE_CATALOGALREADYEXISTS = "ResourceInUse.CatalogAlreadyExists"
func (c *Client) CreateConsoleGroupWithContext(ctx context.Context, request *CreateConsoleGroupRequest) (response *CreateConsoleGroupResponse, err error) {
    if request == nil {
        request = NewCreateConsoleGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "CreateConsoleGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateConsoleGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateConsoleGroupResponse()
    err = c.Send(request, response)
    return
}

func NewCreateExperimentRequest() (request *CreateExperimentRequest) {
    request = &CreateExperimentRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "CreateExperiment")
    
    
    return
}

func NewCreateExperimentResponse() (response *CreateExperimentResponse) {
    response = &CreateExperimentResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateExperiment
// This API is used to create an experiment. An experiment is a container for MLflow training tracking, used to hold training run records and logged models. It supports five types: MACHINE_LEARNING/CLASSIFICATION/REGRESSION/FORECASTING/AGENT. For AutoML types (classification/regression/time-series forecasting), AutoMlConf and TrainingData must also be passed in.
//
// error code that may be returned:
//  AUTHFAILURE_HEADERINVALID = "AuthFailure.HeaderInvalid"
//  AUTHFAILURE_JWTTOKENINVALID = "AuthFailure.JwtTokenInvalid"
//  FAILEDOPERATION_MLFLOWFAILEDOPERATION = "FailedOperation.MlflowFailedOperation"
//  INTERNALERROR_MLFLOWINTERNALERROR = "InternalError.MlflowInternalError"
//  INTERNALERROR_MLFLOWSERVERNOTFOUND = "InternalError.MlflowServerNotFound"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER_EXPERIMENTTYPEINVALID = "InvalidParameter.ExperimentTypeInvalid"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) CreateExperiment(request *CreateExperimentRequest) (response *CreateExperimentResponse, err error) {
    return c.CreateExperimentWithContext(context.Background(), request)
}

// CreateExperiment
// This API is used to create an experiment. An experiment is a container for MLflow training tracking, used to hold training run records and logged models. It supports five types: MACHINE_LEARNING/CLASSIFICATION/REGRESSION/FORECASTING/AGENT. For AutoML types (classification/regression/time-series forecasting), AutoMlConf and TrainingData must also be passed in.
//
// error code that may be returned:
//  AUTHFAILURE_HEADERINVALID = "AuthFailure.HeaderInvalid"
//  AUTHFAILURE_JWTTOKENINVALID = "AuthFailure.JwtTokenInvalid"
//  FAILEDOPERATION_MLFLOWFAILEDOPERATION = "FailedOperation.MlflowFailedOperation"
//  INTERNALERROR_MLFLOWINTERNALERROR = "InternalError.MlflowInternalError"
//  INTERNALERROR_MLFLOWSERVERNOTFOUND = "InternalError.MlflowServerNotFound"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER_EXPERIMENTTYPEINVALID = "InvalidParameter.ExperimentTypeInvalid"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) CreateExperimentWithContext(ctx context.Context, request *CreateExperimentRequest) (response *CreateExperimentResponse, err error) {
    if request == nil {
        request = NewCreateExperimentRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "CreateExperiment")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateExperiment require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateExperimentResponse()
    err = c.Send(request, response)
    return
}

func NewCreateFileRequest() (request *CreateFileRequest) {
    request = &CreateFileRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "CreateFile")
    
    
    return
}

func NewCreateFileResponse() (response *CreateFileResponse) {
    response = &CreateFileResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateFile
// This API is used to create a file (Notebook, SQL, Python, etc.) in the workspace file tree of Studio (unified development IDE). After successful creation, the complete metadata of the file is returned.
//
// 
//
// **Prerequisites**
//
// 1. The workspace corresponding to `WorkspaceId` exists, and the caller is a member of the workspace;
//
// 2. The parent folder corresponding to `ParentFolderPath` must exist, and the caller must have write permission on it (pass `/` for the root directory);
//
// 3. `FileName` must be unique within the same parent folder (including the file extension);
//
// 4. The extension of `FileName` must match `FileType` (`.ipynb` ↔ `NOTEBOOK_FILE`, `.sql` ↔ `SQL_FILE`);
//
// 5. To create a file with content, pass the content through `Storage` (for large files, use COS transfer; for small files, put the content in `Storage.Content`).
//
// error code that may be returned:
//  AUTHFAILURE_HEADERINVALID = "AuthFailure.HeaderInvalid"
//  AUTHFAILURE_JWTTOKENINVALID = "AuthFailure.JwtTokenInvalid"
//  FAILEDOPERATION_MLFLOWFAILEDOPERATION = "FailedOperation.MlflowFailedOperation"
//  INTERNALERROR_MLFLOWINTERNALERROR = "InternalError.MlflowInternalError"
//  INTERNALERROR_MLFLOWSERVERNOTFOUND = "InternalError.MlflowServerNotFound"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER_EXPERIMENTTYPEINVALID = "InvalidParameter.ExperimentTypeInvalid"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) CreateFile(request *CreateFileRequest) (response *CreateFileResponse, err error) {
    return c.CreateFileWithContext(context.Background(), request)
}

// CreateFile
// This API is used to create a file (Notebook, SQL, Python, etc.) in the workspace file tree of Studio (unified development IDE). After successful creation, the complete metadata of the file is returned.
//
// 
//
// **Prerequisites**
//
// 1. The workspace corresponding to `WorkspaceId` exists, and the caller is a member of the workspace;
//
// 2. The parent folder corresponding to `ParentFolderPath` must exist, and the caller must have write permission on it (pass `/` for the root directory);
//
// 3. `FileName` must be unique within the same parent folder (including the file extension);
//
// 4. The extension of `FileName` must match `FileType` (`.ipynb` ↔ `NOTEBOOK_FILE`, `.sql` ↔ `SQL_FILE`);
//
// 5. To create a file with content, pass the content through `Storage` (for large files, use COS transfer; for small files, put the content in `Storage.Content`).
//
// error code that may be returned:
//  AUTHFAILURE_HEADERINVALID = "AuthFailure.HeaderInvalid"
//  AUTHFAILURE_JWTTOKENINVALID = "AuthFailure.JwtTokenInvalid"
//  FAILEDOPERATION_MLFLOWFAILEDOPERATION = "FailedOperation.MlflowFailedOperation"
//  INTERNALERROR_MLFLOWINTERNALERROR = "InternalError.MlflowInternalError"
//  INTERNALERROR_MLFLOWSERVERNOTFOUND = "InternalError.MlflowServerNotFound"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER_EXPERIMENTTYPEINVALID = "InvalidParameter.ExperimentTypeInvalid"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) CreateFileWithContext(ctx context.Context, request *CreateFileRequest) (response *CreateFileResponse, err error) {
    if request == nil {
        request = NewCreateFileRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "CreateFile")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateFile require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateFileResponse()
    err = c.Send(request, response)
    return
}

func NewCreateFolderRequest() (request *CreateFolderRequest) {
    request = &CreateFolderRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "CreateFolder")
    
    
    return
}

func NewCreateFolderResponse() (response *CreateFolderResponse) {
    response = &CreateFolderResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateFolder
// Create a folder
//
// error code that may be returned:
//  AUTHFAILURE_HEADERINVALID = "AuthFailure.HeaderInvalid"
//  AUTHFAILURE_JWTTOKENINVALID = "AuthFailure.JwtTokenInvalid"
//  FAILEDOPERATION_MLFLOWFAILEDOPERATION = "FailedOperation.MlflowFailedOperation"
//  INTERNALERROR_MLFLOWINTERNALERROR = "InternalError.MlflowInternalError"
//  INTERNALERROR_MLFLOWSERVERNOTFOUND = "InternalError.MlflowServerNotFound"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER_EXPERIMENTTYPEINVALID = "InvalidParameter.ExperimentTypeInvalid"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) CreateFolder(request *CreateFolderRequest) (response *CreateFolderResponse, err error) {
    return c.CreateFolderWithContext(context.Background(), request)
}

// CreateFolder
// Create a folder
//
// error code that may be returned:
//  AUTHFAILURE_HEADERINVALID = "AuthFailure.HeaderInvalid"
//  AUTHFAILURE_JWTTOKENINVALID = "AuthFailure.JwtTokenInvalid"
//  FAILEDOPERATION_MLFLOWFAILEDOPERATION = "FailedOperation.MlflowFailedOperation"
//  INTERNALERROR_MLFLOWINTERNALERROR = "InternalError.MlflowInternalError"
//  INTERNALERROR_MLFLOWSERVERNOTFOUND = "InternalError.MlflowServerNotFound"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER_EXPERIMENTTYPEINVALID = "InvalidParameter.ExperimentTypeInvalid"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) CreateFolderWithContext(ctx context.Context, request *CreateFolderRequest) (response *CreateFolderResponse, err error) {
    if request == nil {
        request = NewCreateFolderRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "CreateFolder")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateFolder require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateFolderResponse()
    err = c.Send(request, response)
    return
}

func NewCreateLocationRequest() (request *CreateLocationRequest) {
    request = &CreateLocationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "CreateLocation")
    
    
    return
}

func NewCreateLocationResponse() (response *CreateLocationResponse) {
    response = &CreateLocationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateLocation
// This API is used to create a storage location.
//
// Use case: This API is used to create a new storage location in a data lake warehouse.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCEINUSE_LOCATIONALREADYEXISTS = "ResourceInUse.LocationAlreadyExists"
func (c *Client) CreateLocation(request *CreateLocationRequest) (response *CreateLocationResponse, err error) {
    return c.CreateLocationWithContext(context.Background(), request)
}

// CreateLocation
// This API is used to create a storage location.
//
// Use case: This API is used to create a new storage location in a data lake warehouse.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCEINUSE_LOCATIONALREADYEXISTS = "ResourceInUse.LocationAlreadyExists"
func (c *Client) CreateLocationWithContext(ctx context.Context, request *CreateLocationRequest) (response *CreateLocationResponse, err error) {
    if request == nil {
        request = NewCreateLocationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "CreateLocation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateLocation require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateLocationResponse()
    err = c.Send(request, response)
    return
}

func NewCreateModelRequest() (request *CreateModelRequest) {
    request = &CreateModelRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "CreateModel")
    
    
    return
}

func NewCreateModelResponse() (response *CreateModelResponse) {
    response = &CreateModelResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateModel
// This API is used to create a model.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCEINUSE_MODELALREADYEXISTS = "ResourceInUse.ModelAlreadyExists"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) CreateModel(request *CreateModelRequest) (response *CreateModelResponse, err error) {
    return c.CreateModelWithContext(context.Background(), request)
}

// CreateModel
// This API is used to create a model.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCEINUSE_MODELALREADYEXISTS = "ResourceInUse.ModelAlreadyExists"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) CreateModelWithContext(ctx context.Context, request *CreateModelRequest) (response *CreateModelResponse, err error) {
    if request == nil {
        request = NewCreateModelRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "CreateModel")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateModel require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateModelResponse()
    err = c.Send(request, response)
    return
}

func NewCreateModelVersionRequest() (request *CreateModelVersionRequest) {
    request = &CreateModelVersionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "CreateModelVersion")
    
    
    return
}

func NewCreateModelVersionResponse() (response *CreateModelVersionResponse) {
    response = &CreateModelVersionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateModelVersion
// This API is used to create a model version.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCEINUSE_MODELVERSIONALREADYEXISTS = "ResourceInUse.ModelVersionAlreadyExists"
//  RESOURCENOTFOUND_MODELNOTFOUND = "ResourceNotFound.ModelNotFound"
func (c *Client) CreateModelVersion(request *CreateModelVersionRequest) (response *CreateModelVersionResponse, err error) {
    return c.CreateModelVersionWithContext(context.Background(), request)
}

// CreateModelVersion
// This API is used to create a model version.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCEINUSE_MODELVERSIONALREADYEXISTS = "ResourceInUse.ModelVersionAlreadyExists"
//  RESOURCENOTFOUND_MODELNOTFOUND = "ResourceNotFound.ModelNotFound"
func (c *Client) CreateModelVersionWithContext(ctx context.Context, request *CreateModelVersionRequest) (response *CreateModelVersionResponse, err error) {
    if request == nil {
        request = NewCreateModelVersionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "CreateModelVersion")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateModelVersion require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateModelVersionResponse()
    err = c.Send(request, response)
    return
}

func NewCreateQueryRequest() (request *CreateQueryRequest) {
    request = &CreateQueryRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "CreateQuery")
    
    
    return
}

func NewCreateQueryResponse() (response *CreateQueryResponse) {
    response = &CreateQueryResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateQuery
// This API is used to create a SQL script.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
func (c *Client) CreateQuery(request *CreateQueryRequest) (response *CreateQueryResponse, err error) {
    return c.CreateQueryWithContext(context.Background(), request)
}

// CreateQuery
// This API is used to create a SQL script.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
func (c *Client) CreateQueryWithContext(ctx context.Context, request *CreateQueryRequest) (response *CreateQueryResponse, err error) {
    if request == nil {
        request = NewCreateQueryRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "CreateQuery")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateQuery require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateQueryResponse()
    err = c.Send(request, response)
    return
}

func NewCreateScheduledTaskRequest() (request *CreateScheduledTaskRequest) {
    request = &CreateScheduledTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "CreateScheduledTask")
    
    
    return
}

func NewCreateScheduledTaskResponse() (response *CreateScheduledTaskResponse) {
    response = &CreateScheduledTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateScheduledTask
// This API is used to create a scheduled task.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
func (c *Client) CreateScheduledTask(request *CreateScheduledTaskRequest) (response *CreateScheduledTaskResponse, err error) {
    return c.CreateScheduledTaskWithContext(context.Background(), request)
}

// CreateScheduledTask
// This API is used to create a scheduled task.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
func (c *Client) CreateScheduledTaskWithContext(ctx context.Context, request *CreateScheduledTaskRequest) (response *CreateScheduledTaskResponse, err error) {
    if request == nil {
        request = NewCreateScheduledTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "CreateScheduledTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateScheduledTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateScheduledTaskResponse()
    err = c.Send(request, response)
    return
}

func NewCreateSchemaRequest() (request *CreateSchemaRequest) {
    request = &CreateSchemaRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "CreateSchema")
    
    
    return
}

func NewCreateSchemaResponse() (response *CreateSchemaResponse) {
    response = &CreateSchemaResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateSchema
// This API is used to create a schema.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCEINUSE_SCHEMAALREADYEXISTS = "ResourceInUse.SchemaAlreadyExists"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
func (c *Client) CreateSchema(request *CreateSchemaRequest) (response *CreateSchemaResponse, err error) {
    return c.CreateSchemaWithContext(context.Background(), request)
}

// CreateSchema
// This API is used to create a schema.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCEINUSE_SCHEMAALREADYEXISTS = "ResourceInUse.SchemaAlreadyExists"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
func (c *Client) CreateSchemaWithContext(ctx context.Context, request *CreateSchemaRequest) (response *CreateSchemaResponse, err error) {
    if request == nil {
        request = NewCreateSchemaRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "CreateSchema")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateSchema require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateSchemaResponse()
    err = c.Send(request, response)
    return
}

func NewCreateTagsRequest() (request *CreateTagsRequest) {
    request = &CreateTagsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "CreateTags")
    
    
    return
}

func NewCreateTagsResponse() (response *CreateTagsResponse) {
    response = &CreateTagsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateTags
// This API is used to create tags and supports creating tags and their tag values in batches.
//
// error code that may be returned:
//  FAILEDOPERATION_LABELNAMEDUPLICATE = "FailedOperation.LabelNameDuplicate"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) CreateTags(request *CreateTagsRequest) (response *CreateTagsResponse, err error) {
    return c.CreateTagsWithContext(context.Background(), request)
}

// CreateTags
// This API is used to create tags and supports creating tags and their tag values in batches.
//
// error code that may be returned:
//  FAILEDOPERATION_LABELNAMEDUPLICATE = "FailedOperation.LabelNameDuplicate"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) CreateTagsWithContext(ctx context.Context, request *CreateTagsRequest) (response *CreateTagsResponse, err error) {
    if request == nil {
        request = NewCreateTagsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "CreateTags")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateTags require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateTagsResponse()
    err = c.Send(request, response)
    return
}

func NewCreateVolumeRequest() (request *CreateVolumeRequest) {
    request = &CreateVolumeRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "CreateVolume")
    
    
    return
}

func NewCreateVolumeResponse() (response *CreateVolumeResponse) {
    response = &CreateVolumeResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateVolume
// This API is used to create a volume.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCEINUSE_VOLUMEALREADYEXISTS = "ResourceInUse.VolumeAlreadyExists"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) CreateVolume(request *CreateVolumeRequest) (response *CreateVolumeResponse, err error) {
    return c.CreateVolumeWithContext(context.Background(), request)
}

// CreateVolume
// This API is used to create a volume.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCEINUSE_VOLUMEALREADYEXISTS = "ResourceInUse.VolumeAlreadyExists"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) CreateVolumeWithContext(ctx context.Context, request *CreateVolumeRequest) (response *CreateVolumeResponse, err error) {
    if request == nil {
        request = NewCreateVolumeRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "CreateVolume")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateVolume require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateVolumeResponse()
    err = c.Send(request, response)
    return
}

func NewCreateWorkflowRequest() (request *CreateWorkflowRequest) {
    request = &CreateWorkflowRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "CreateWorkflow")
    
    
    return
}

func NewCreateWorkflowResponse() (response *CreateWorkflowResponse) {
    response = &CreateWorkflowResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateWorkflow
// This API is used to create a workflow.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_CREATEWORKFLOWFAILED = "FailedOperation.CreateWorkflowFailed"
//  FAILEDOPERATION_LABELCOUNTLIMIT = "FailedOperation.LabelCountLimit"
//  FAILEDOPERATION_WORKFLOWCOUNTLIMIT = "FailedOperation.WorkflowCountLimit"
//  FAILEDOPERATION_WORKFLOWCREATELOCKACQUIREFAILED = "FailedOperation.WorkflowCreateLockAcquireFailed"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DUPLICATETASKNAMEERROR = "InvalidParameterValue.DuplicateTaskNameError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_TASKGPUCOMPUTETYPEREQUIREDERROR = "InvalidParameterValue.TaskGpuComputeTypeRequiredError"
//  INVALIDPARAMETERVALUE_TASKHOOKSOURCEINVALID = "InvalidParameterValue.TaskHookSourceInvalid"
//  INVALIDPARAMETERVALUE_TASKHOOKVALIDATIONFAILED = "InvalidParameterValue.TaskHookValidationFailed"
//  INVALIDPARAMETERVALUE_TASKNAMECONTAINSILLEGALCHARACTERSERROR = "InvalidParameterValue.TaskNameContainsIllegalCharactersError"
//  INVALIDPARAMETERVALUE_TASKNAMEEXCEEDSLIMITERROR = "InvalidParameterValue.TaskNameExceedsLimitError"
//  INVALIDPARAMETERVALUE_TASKTYPENOTSUPPORTRESOURCEGROUP = "InvalidParameterValue.TaskTypeNotSupportResourceGroup"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYERROR = "InvalidParameterValue.TaskTypePropertyKeyError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYVALUEREQUESTREQUIREDERROR = "InvalidParameterValue.TaskTypePropertyKeyValueRequestRequiredError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYMUTUALLYEXCLUSIVEERROR = "InvalidParameterValue.TaskTypePropertyMutuallyExclusiveError"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEEXISTS = "InvalidParameterValue.WorkflowNameExists"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEINVALID = "InvalidParameterValue.WorkflowNameInvalid"
//  INVALIDPARAMETERVALUE_WORKFLOWTRIGGERADVANCEDCONFIGERROR = "InvalidParameterValue.WorkflowTriggerAdvancedConfigError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) CreateWorkflow(request *CreateWorkflowRequest) (response *CreateWorkflowResponse, err error) {
    return c.CreateWorkflowWithContext(context.Background(), request)
}

// CreateWorkflow
// This API is used to create a workflow.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_CREATEWORKFLOWFAILED = "FailedOperation.CreateWorkflowFailed"
//  FAILEDOPERATION_LABELCOUNTLIMIT = "FailedOperation.LabelCountLimit"
//  FAILEDOPERATION_WORKFLOWCOUNTLIMIT = "FailedOperation.WorkflowCountLimit"
//  FAILEDOPERATION_WORKFLOWCREATELOCKACQUIREFAILED = "FailedOperation.WorkflowCreateLockAcquireFailed"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DUPLICATETASKNAMEERROR = "InvalidParameterValue.DuplicateTaskNameError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_TASKGPUCOMPUTETYPEREQUIREDERROR = "InvalidParameterValue.TaskGpuComputeTypeRequiredError"
//  INVALIDPARAMETERVALUE_TASKHOOKSOURCEINVALID = "InvalidParameterValue.TaskHookSourceInvalid"
//  INVALIDPARAMETERVALUE_TASKHOOKVALIDATIONFAILED = "InvalidParameterValue.TaskHookValidationFailed"
//  INVALIDPARAMETERVALUE_TASKNAMECONTAINSILLEGALCHARACTERSERROR = "InvalidParameterValue.TaskNameContainsIllegalCharactersError"
//  INVALIDPARAMETERVALUE_TASKNAMEEXCEEDSLIMITERROR = "InvalidParameterValue.TaskNameExceedsLimitError"
//  INVALIDPARAMETERVALUE_TASKTYPENOTSUPPORTRESOURCEGROUP = "InvalidParameterValue.TaskTypeNotSupportResourceGroup"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYERROR = "InvalidParameterValue.TaskTypePropertyKeyError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYVALUEREQUESTREQUIREDERROR = "InvalidParameterValue.TaskTypePropertyKeyValueRequestRequiredError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYMUTUALLYEXCLUSIVEERROR = "InvalidParameterValue.TaskTypePropertyMutuallyExclusiveError"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEEXISTS = "InvalidParameterValue.WorkflowNameExists"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEINVALID = "InvalidParameterValue.WorkflowNameInvalid"
//  INVALIDPARAMETERVALUE_WORKFLOWTRIGGERADVANCEDCONFIGERROR = "InvalidParameterValue.WorkflowTriggerAdvancedConfigError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) CreateWorkflowWithContext(ctx context.Context, request *CreateWorkflowRequest) (response *CreateWorkflowResponse, err error) {
    if request == nil {
        request = NewCreateWorkflowRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "CreateWorkflow")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateWorkflow require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateWorkflowResponse()
    err = c.Send(request, response)
    return
}

func NewCreateWorkspaceRequest() (request *CreateWorkspaceRequest) {
    request = &CreateWorkspaceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "CreateWorkspace")
    
    
    return
}

func NewCreateWorkspaceResponse() (response *CreateWorkspaceResponse) {
    response = &CreateWorkspaceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateWorkspace
// This API is used to create a workspace. This is a console-level API and can only be called in central regions: for the China site, pass in ap-guangzhou; for the international site, pass in ap-singapore. If it is called in other regions, UnsupportedRegion will be returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_CREATEWORKFLOWFAILED = "FailedOperation.CreateWorkflowFailed"
//  FAILEDOPERATION_LABELCOUNTLIMIT = "FailedOperation.LabelCountLimit"
//  FAILEDOPERATION_WORKFLOWCOUNTLIMIT = "FailedOperation.WorkflowCountLimit"
//  FAILEDOPERATION_WORKFLOWCREATELOCKACQUIREFAILED = "FailedOperation.WorkflowCreateLockAcquireFailed"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DUPLICATETASKNAMEERROR = "InvalidParameterValue.DuplicateTaskNameError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_TASKGPUCOMPUTETYPEREQUIREDERROR = "InvalidParameterValue.TaskGpuComputeTypeRequiredError"
//  INVALIDPARAMETERVALUE_TASKHOOKSOURCEINVALID = "InvalidParameterValue.TaskHookSourceInvalid"
//  INVALIDPARAMETERVALUE_TASKHOOKVALIDATIONFAILED = "InvalidParameterValue.TaskHookValidationFailed"
//  INVALIDPARAMETERVALUE_TASKNAMECONTAINSILLEGALCHARACTERSERROR = "InvalidParameterValue.TaskNameContainsIllegalCharactersError"
//  INVALIDPARAMETERVALUE_TASKNAMEEXCEEDSLIMITERROR = "InvalidParameterValue.TaskNameExceedsLimitError"
//  INVALIDPARAMETERVALUE_TASKTYPENOTSUPPORTRESOURCEGROUP = "InvalidParameterValue.TaskTypeNotSupportResourceGroup"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYERROR = "InvalidParameterValue.TaskTypePropertyKeyError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYVALUEREQUESTREQUIREDERROR = "InvalidParameterValue.TaskTypePropertyKeyValueRequestRequiredError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYMUTUALLYEXCLUSIVEERROR = "InvalidParameterValue.TaskTypePropertyMutuallyExclusiveError"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEEXISTS = "InvalidParameterValue.WorkflowNameExists"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEINVALID = "InvalidParameterValue.WorkflowNameInvalid"
//  INVALIDPARAMETERVALUE_WORKFLOWTRIGGERADVANCEDCONFIGERROR = "InvalidParameterValue.WorkflowTriggerAdvancedConfigError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) CreateWorkspace(request *CreateWorkspaceRequest) (response *CreateWorkspaceResponse, err error) {
    return c.CreateWorkspaceWithContext(context.Background(), request)
}

// CreateWorkspace
// This API is used to create a workspace. This is a console-level API and can only be called in central regions: for the China site, pass in ap-guangzhou; for the international site, pass in ap-singapore. If it is called in other regions, UnsupportedRegion will be returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_CREATEWORKFLOWFAILED = "FailedOperation.CreateWorkflowFailed"
//  FAILEDOPERATION_LABELCOUNTLIMIT = "FailedOperation.LabelCountLimit"
//  FAILEDOPERATION_WORKFLOWCOUNTLIMIT = "FailedOperation.WorkflowCountLimit"
//  FAILEDOPERATION_WORKFLOWCREATELOCKACQUIREFAILED = "FailedOperation.WorkflowCreateLockAcquireFailed"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DUPLICATETASKNAMEERROR = "InvalidParameterValue.DuplicateTaskNameError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_TASKGPUCOMPUTETYPEREQUIREDERROR = "InvalidParameterValue.TaskGpuComputeTypeRequiredError"
//  INVALIDPARAMETERVALUE_TASKHOOKSOURCEINVALID = "InvalidParameterValue.TaskHookSourceInvalid"
//  INVALIDPARAMETERVALUE_TASKHOOKVALIDATIONFAILED = "InvalidParameterValue.TaskHookValidationFailed"
//  INVALIDPARAMETERVALUE_TASKNAMECONTAINSILLEGALCHARACTERSERROR = "InvalidParameterValue.TaskNameContainsIllegalCharactersError"
//  INVALIDPARAMETERVALUE_TASKNAMEEXCEEDSLIMITERROR = "InvalidParameterValue.TaskNameExceedsLimitError"
//  INVALIDPARAMETERVALUE_TASKTYPENOTSUPPORTRESOURCEGROUP = "InvalidParameterValue.TaskTypeNotSupportResourceGroup"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYERROR = "InvalidParameterValue.TaskTypePropertyKeyError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYVALUEREQUESTREQUIREDERROR = "InvalidParameterValue.TaskTypePropertyKeyValueRequestRequiredError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYMUTUALLYEXCLUSIVEERROR = "InvalidParameterValue.TaskTypePropertyMutuallyExclusiveError"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEEXISTS = "InvalidParameterValue.WorkflowNameExists"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEINVALID = "InvalidParameterValue.WorkflowNameInvalid"
//  INVALIDPARAMETERVALUE_WORKFLOWTRIGGERADVANCEDCONFIGERROR = "InvalidParameterValue.WorkflowTriggerAdvancedConfigError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) CreateWorkspaceWithContext(ctx context.Context, request *CreateWorkspaceRequest) (response *CreateWorkspaceResponse, err error) {
    if request == nil {
        request = NewCreateWorkspaceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "CreateWorkspace")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateWorkspace require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateWorkspaceResponse()
    err = c.Send(request, response)
    return
}

func NewCreateWorkspaceRoleRequest() (request *CreateWorkspaceRoleRequest) {
    request = &CreateWorkspaceRoleRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "CreateWorkspaceRole")
    
    
    return
}

func NewCreateWorkspaceRoleResponse() (response *CreateWorkspaceRoleResponse) {
    response = &CreateWorkspaceRoleResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateWorkspaceRole
// Creates a workspace role
//
// error code that may be returned:
//  LIMITEXCEEDED_CUSTOMROLEQUOTA = "LimitExceeded.CustomRoleQuota"
func (c *Client) CreateWorkspaceRole(request *CreateWorkspaceRoleRequest) (response *CreateWorkspaceRoleResponse, err error) {
    return c.CreateWorkspaceRoleWithContext(context.Background(), request)
}

// CreateWorkspaceRole
// Creates a workspace role
//
// error code that may be returned:
//  LIMITEXCEEDED_CUSTOMROLEQUOTA = "LimitExceeded.CustomRoleQuota"
func (c *Client) CreateWorkspaceRoleWithContext(ctx context.Context, request *CreateWorkspaceRoleRequest) (response *CreateWorkspaceRoleResponse, err error) {
    if request == nil {
        request = NewCreateWorkspaceRoleRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "CreateWorkspaceRole")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateWorkspaceRole require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateWorkspaceRoleResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteAnalysisSpaceRequest() (request *DeleteAnalysisSpaceRequest) {
    request = &DeleteAnalysisSpaceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteAnalysisSpace")
    
    
    return
}

func NewDeleteAnalysisSpaceResponse() (response *DeleteAnalysisSpaceResponse) {
    response = &DeleteAnalysisSpaceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteAnalysisSpace
// This API is used to delete an analysis space (soft delete). AnalysisSpaceId can be obtained through CreateAnalysisSpace, ListAnalysisSpaces, or GetAnalysisSpace.
//
// error code that may be returned:
//  LIMITEXCEEDED_CUSTOMROLEQUOTA = "LimitExceeded.CustomRoleQuota"
func (c *Client) DeleteAnalysisSpace(request *DeleteAnalysisSpaceRequest) (response *DeleteAnalysisSpaceResponse, err error) {
    return c.DeleteAnalysisSpaceWithContext(context.Background(), request)
}

// DeleteAnalysisSpace
// This API is used to delete an analysis space (soft delete). AnalysisSpaceId can be obtained through CreateAnalysisSpace, ListAnalysisSpaces, or GetAnalysisSpace.
//
// error code that may be returned:
//  LIMITEXCEEDED_CUSTOMROLEQUOTA = "LimitExceeded.CustomRoleQuota"
func (c *Client) DeleteAnalysisSpaceWithContext(ctx context.Context, request *DeleteAnalysisSpaceRequest) (response *DeleteAnalysisSpaceResponse, err error) {
    if request == nil {
        request = NewDeleteAnalysisSpaceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteAnalysisSpace")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteAnalysisSpace require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteAnalysisSpaceResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteCatalogRequest() (request *DeleteCatalogRequest) {
    request = &DeleteCatalogRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteCatalog")
    
    
    return
}

func NewDeleteCatalogResponse() (response *DeleteCatalogResponse) {
    response = &DeleteCatalogResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCatalog
// This API is used to delete a catalog.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
func (c *Client) DeleteCatalog(request *DeleteCatalogRequest) (response *DeleteCatalogResponse, err error) {
    return c.DeleteCatalogWithContext(context.Background(), request)
}

// DeleteCatalog
// This API is used to delete a catalog.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
func (c *Client) DeleteCatalogWithContext(ctx context.Context, request *DeleteCatalogRequest) (response *DeleteCatalogResponse, err error) {
    if request == nil {
        request = NewDeleteCatalogRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteCatalog")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCatalog require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteCatalogResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteComputeRequest() (request *DeleteComputeRequest) {
    request = &DeleteComputeRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteCompute")
    
    
    return
}

func NewDeleteComputeResponse() (response *DeleteComputeResponse) {
    response = &DeleteComputeResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteCompute
// This API is used to delete a compute resource.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) DeleteCompute(request *DeleteComputeRequest) (response *DeleteComputeResponse, err error) {
    return c.DeleteComputeWithContext(context.Background(), request)
}

// DeleteCompute
// This API is used to delete a compute resource.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) DeleteComputeWithContext(ctx context.Context, request *DeleteComputeRequest) (response *DeleteComputeResponse, err error) {
    if request == nil {
        request = NewDeleteComputeRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteCompute")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteCompute require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteComputeResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteConsoleGroupsRequest() (request *DeleteConsoleGroupsRequest) {
    request = &DeleteConsoleGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteConsoleGroups")
    
    
    return
}

func NewDeleteConsoleGroupsResponse() (response *DeleteConsoleGroupsResponse) {
    response = &DeleteConsoleGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteConsoleGroups
// This API is used to delete a console user group. This is a console-level API and can only be called in the central region: for the China site, pass in `ap-guangzhou`; for the international site, pass in `ap-singapore`. Calling this API in other regions will return `UnsupportedRegion`.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) DeleteConsoleGroups(request *DeleteConsoleGroupsRequest) (response *DeleteConsoleGroupsResponse, err error) {
    return c.DeleteConsoleGroupsWithContext(context.Background(), request)
}

// DeleteConsoleGroups
// This API is used to delete a console user group. This is a console-level API and can only be called in the central region: for the China site, pass in `ap-guangzhou`; for the international site, pass in `ap-singapore`. Calling this API in other regions will return `UnsupportedRegion`.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) DeleteConsoleGroupsWithContext(ctx context.Context, request *DeleteConsoleGroupsRequest) (response *DeleteConsoleGroupsResponse, err error) {
    if request == nil {
        request = NewDeleteConsoleGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteConsoleGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteConsoleGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteConsoleGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteFileRequest() (request *DeleteFileRequest) {
    request = &DeleteFileRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteFile")
    
    
    return
}

func NewDeleteFileResponse() (response *DeleteFileResponse) {
    response = &DeleteFileResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteFile
// This API is used to move a file to the recycle bin (soft delete) and clear the version records and execution result snapshots of the file.
//
// 
//
// **Prerequisites**
//
// 1. The file corresponding to `FileId` must exist and be in the active state;
//
// 2. The caller must have the delete permission on the file;
//
// 3. The file is not referenced by any workflow task.
//
// 
//
// **Error codes (the Module is `Studio` for all)**
//
// 
//
// | Error Code | InnerCode | Description | Suggestion |
//
// | --- | --- | --- | --- |
//
// | `MissingParameter.WorkspaceId` | 1030001 | `WorkspaceId` is missing. | Pass in `WorkspaceId`. |
//
// | `MissingParameter.FileId` | 1030003 | `FileId` is missing. | Pass in `FileId`. |
//
// | `InvalidParameterValue.FileType` | 1030102 | The value of `FileType` is not supported. | Set `FileType` to `FILE`, `NOTEBOOK_FILE`, or `SQL_FILE`. |
//
// | `ResourceNotFound.FileNotFound` | 1030203 | The file does not exist or has been deleted. | Check `FileId`. |
//
// | `ResourceInUse.FileReferencedByTask` | 1030204 | The file is referenced by a workflow task and cannot be deleted. | Remove the reference from the task before deleting the file. |
//
// | `UnauthorizedOperation.FileDeleteDenied` | 1030303 | You do not have the delete permission on the file. | Contact the file owner or workspace administrator for authorization. |
//
// | `InternalError` | 1030900 | An internal service error occurred. | Contact support with the RequestId. |
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) DeleteFile(request *DeleteFileRequest) (response *DeleteFileResponse, err error) {
    return c.DeleteFileWithContext(context.Background(), request)
}

// DeleteFile
// This API is used to move a file to the recycle bin (soft delete) and clear the version records and execution result snapshots of the file.
//
// 
//
// **Prerequisites**
//
// 1. The file corresponding to `FileId` must exist and be in the active state;
//
// 2. The caller must have the delete permission on the file;
//
// 3. The file is not referenced by any workflow task.
//
// 
//
// **Error codes (the Module is `Studio` for all)**
//
// 
//
// | Error Code | InnerCode | Description | Suggestion |
//
// | --- | --- | --- | --- |
//
// | `MissingParameter.WorkspaceId` | 1030001 | `WorkspaceId` is missing. | Pass in `WorkspaceId`. |
//
// | `MissingParameter.FileId` | 1030003 | `FileId` is missing. | Pass in `FileId`. |
//
// | `InvalidParameterValue.FileType` | 1030102 | The value of `FileType` is not supported. | Set `FileType` to `FILE`, `NOTEBOOK_FILE`, or `SQL_FILE`. |
//
// | `ResourceNotFound.FileNotFound` | 1030203 | The file does not exist or has been deleted. | Check `FileId`. |
//
// | `ResourceInUse.FileReferencedByTask` | 1030204 | The file is referenced by a workflow task and cannot be deleted. | Remove the reference from the task before deleting the file. |
//
// | `UnauthorizedOperation.FileDeleteDenied` | 1030303 | You do not have the delete permission on the file. | Contact the file owner or workspace administrator for authorization. |
//
// | `InternalError` | 1030900 | An internal service error occurred. | Contact support with the RequestId. |
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) DeleteFileWithContext(ctx context.Context, request *DeleteFileRequest) (response *DeleteFileResponse, err error) {
    if request == nil {
        request = NewDeleteFileRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteFile")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteFile require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteFileResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteFolderRequest() (request *DeleteFolderRequest) {
    request = &DeleteFolderRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteFolder")
    
    
    return
}

func NewDeleteFolderResponse() (response *DeleteFolderResponse) {
    response = &DeleteFolderResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteFolder
// Delete folder
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) DeleteFolder(request *DeleteFolderRequest) (response *DeleteFolderResponse, err error) {
    return c.DeleteFolderWithContext(context.Background(), request)
}

// DeleteFolder
// Delete folder
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) DeleteFolderWithContext(ctx context.Context, request *DeleteFolderRequest) (response *DeleteFolderResponse, err error) {
    if request == nil {
        request = NewDeleteFolderRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteFolder")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteFolder require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteFolderResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteModelRequest() (request *DeleteModelRequest) {
    request = &DeleteModelRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteModel")
    
    
    return
}

func NewDeleteModelResponse() (response *DeleteModelResponse) {
    response = &DeleteModelResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteModel
// This API is used to delete a model.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_MODELNOTFOUND = "ResourceNotFound.ModelNotFound"
func (c *Client) DeleteModel(request *DeleteModelRequest) (response *DeleteModelResponse, err error) {
    return c.DeleteModelWithContext(context.Background(), request)
}

// DeleteModel
// This API is used to delete a model.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_MODELNOTFOUND = "ResourceNotFound.ModelNotFound"
func (c *Client) DeleteModelWithContext(ctx context.Context, request *DeleteModelRequest) (response *DeleteModelResponse, err error) {
    if request == nil {
        request = NewDeleteModelRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteModel")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteModel require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteModelResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteQueryRequest() (request *DeleteQueryRequest) {
    request = &DeleteQueryRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteQuery")
    
    
    return
}

func NewDeleteQueryResponse() (response *DeleteQueryResponse) {
    response = &DeleteQueryResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteQuery
// This API is used to delete a SQL script.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) DeleteQuery(request *DeleteQueryRequest) (response *DeleteQueryResponse, err error) {
    return c.DeleteQueryWithContext(context.Background(), request)
}

// DeleteQuery
// This API is used to delete a SQL script.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) DeleteQueryWithContext(ctx context.Context, request *DeleteQueryRequest) (response *DeleteQueryResponse, err error) {
    if request == nil {
        request = NewDeleteQueryRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteQuery")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteQuery require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteQueryResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteScheduledTaskRequest() (request *DeleteScheduledTaskRequest) {
    request = &DeleteScheduledTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteScheduledTask")
    
    
    return
}

func NewDeleteScheduledTaskResponse() (response *DeleteScheduledTaskResponse) {
    response = &DeleteScheduledTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteScheduledTask
// This API is used to delete a scheduled task.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) DeleteScheduledTask(request *DeleteScheduledTaskRequest) (response *DeleteScheduledTaskResponse, err error) {
    return c.DeleteScheduledTaskWithContext(context.Background(), request)
}

// DeleteScheduledTask
// This API is used to delete a scheduled task.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) DeleteScheduledTaskWithContext(ctx context.Context, request *DeleteScheduledTaskRequest) (response *DeleteScheduledTaskResponse, err error) {
    if request == nil {
        request = NewDeleteScheduledTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteScheduledTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteScheduledTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteScheduledTaskResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteSchemaRequest() (request *DeleteSchemaRequest) {
    request = &DeleteSchemaRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteSchema")
    
    
    return
}

func NewDeleteSchemaResponse() (response *DeleteSchemaResponse) {
    response = &DeleteSchemaResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteSchema
// This API is used to delete a schema.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) DeleteSchema(request *DeleteSchemaRequest) (response *DeleteSchemaResponse, err error) {
    return c.DeleteSchemaWithContext(context.Background(), request)
}

// DeleteSchema
// This API is used to delete a schema.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) DeleteSchemaWithContext(ctx context.Context, request *DeleteSchemaRequest) (response *DeleteSchemaResponse, err error) {
    if request == nil {
        request = NewDeleteSchemaRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteSchema")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteSchema require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteSchemaResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteSemanticModelRequest() (request *DeleteSemanticModelRequest) {
    request = &DeleteSemanticModelRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteSemanticModel")
    
    
    return
}

func NewDeleteSemanticModelResponse() (response *DeleteSemanticModelResponse) {
    response = &DeleteSemanticModelResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteSemanticModel
// This API is used to delete a semantic entity (in YAML format).
//
// error code that may be returned:
//  FAILEDOPERATION_COMMONUNKNOWN = "FailedOperation.CommonUnknown"
//  FAILEDOPERATION_DIMENSIONDEPENDENCYERROR = "FailedOperation.DimensionDependencyError"
//  FAILEDOPERATION_DIMENSIONINUSEBYENTITY = "FailedOperation.DimensionInUseByEntity"
//  FAILEDOPERATION_DIMENSIONNOTFOUND = "FailedOperation.DimensionNotFound"
//  FAILEDOPERATION_METRICINUSEBYENTITYDELETE = "FailedOperation.MetricInUseByEntityDelete"
//  FAILEDOPERATION_SEMANTICMODELPUBLISHEDCANNOTDELETE = "FailedOperation.SemanticModelPublishedCannotDelete"
//  FAILEDOPERATION_YAMLCONFIGDELETEFAILED = "FailedOperation.YamlConfigDeleteFailed"
//  INVALIDPARAMETERVALUE_YAMLCONFIGINVALIDFORMAT = "InvalidParameterValue.YamlConfigInvalidFormat"
//  RESOURCEINUSE_SEMANTICMODELINUSEBYENTITY = "ResourceInUse.SemanticModelInUseByEntity"
func (c *Client) DeleteSemanticModel(request *DeleteSemanticModelRequest) (response *DeleteSemanticModelResponse, err error) {
    return c.DeleteSemanticModelWithContext(context.Background(), request)
}

// DeleteSemanticModel
// This API is used to delete a semantic entity (in YAML format).
//
// error code that may be returned:
//  FAILEDOPERATION_COMMONUNKNOWN = "FailedOperation.CommonUnknown"
//  FAILEDOPERATION_DIMENSIONDEPENDENCYERROR = "FailedOperation.DimensionDependencyError"
//  FAILEDOPERATION_DIMENSIONINUSEBYENTITY = "FailedOperation.DimensionInUseByEntity"
//  FAILEDOPERATION_DIMENSIONNOTFOUND = "FailedOperation.DimensionNotFound"
//  FAILEDOPERATION_METRICINUSEBYENTITYDELETE = "FailedOperation.MetricInUseByEntityDelete"
//  FAILEDOPERATION_SEMANTICMODELPUBLISHEDCANNOTDELETE = "FailedOperation.SemanticModelPublishedCannotDelete"
//  FAILEDOPERATION_YAMLCONFIGDELETEFAILED = "FailedOperation.YamlConfigDeleteFailed"
//  INVALIDPARAMETERVALUE_YAMLCONFIGINVALIDFORMAT = "InvalidParameterValue.YamlConfigInvalidFormat"
//  RESOURCEINUSE_SEMANTICMODELINUSEBYENTITY = "ResourceInUse.SemanticModelInUseByEntity"
func (c *Client) DeleteSemanticModelWithContext(ctx context.Context, request *DeleteSemanticModelRequest) (response *DeleteSemanticModelResponse, err error) {
    if request == nil {
        request = NewDeleteSemanticModelRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteSemanticModel")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteSemanticModel require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteSemanticModelResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteTableRequest() (request *DeleteTableRequest) {
    request = &DeleteTableRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteTable")
    
    
    return
}

func NewDeleteTableResponse() (response *DeleteTableResponse) {
    response = &DeleteTableResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteTable
// This API is used to delete a table.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_TABLENOTFOUND = "ResourceNotFound.TableNotFound"
func (c *Client) DeleteTable(request *DeleteTableRequest) (response *DeleteTableResponse, err error) {
    return c.DeleteTableWithContext(context.Background(), request)
}

// DeleteTable
// This API is used to delete a table.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_TABLENOTFOUND = "ResourceNotFound.TableNotFound"
func (c *Client) DeleteTableWithContext(ctx context.Context, request *DeleteTableRequest) (response *DeleteTableResponse, err error) {
    if request == nil {
        request = NewDeleteTableRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteTable")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteTable require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteTableResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteTagsRequest() (request *DeleteTagsRequest) {
    request = &DeleteTagsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteTags")
    
    
    return
}

func NewDeleteTagsResponse() (response *DeleteTagsResponse) {
    response = &DeleteTagsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteTags
// This API is used to delete tags in batches. Governance tags are converted to custom tags instead of being physically deleted.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDLABELID = "InvalidParameterValue.InvalidLabelId"
//  RESOURCENOTFOUND_LABELNOTFOUND = "ResourceNotFound.LabelNotFound"
func (c *Client) DeleteTags(request *DeleteTagsRequest) (response *DeleteTagsResponse, err error) {
    return c.DeleteTagsWithContext(context.Background(), request)
}

// DeleteTags
// This API is used to delete tags in batches. Governance tags are converted to custom tags instead of being physically deleted.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  INVALIDPARAMETERVALUE_INVALIDLABELID = "InvalidParameterValue.InvalidLabelId"
//  RESOURCENOTFOUND_LABELNOTFOUND = "ResourceNotFound.LabelNotFound"
func (c *Client) DeleteTagsWithContext(ctx context.Context, request *DeleteTagsRequest) (response *DeleteTagsResponse, err error) {
    if request == nil {
        request = NewDeleteTagsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteTags")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteTags require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteTagsResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteViewRequest() (request *DeleteViewRequest) {
    request = &DeleteViewRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteView")
    
    
    return
}

func NewDeleteViewResponse() (response *DeleteViewResponse) {
    response = &DeleteViewResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteView
// This API is used to delete a view.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_VIEWNOTFOUND = "ResourceNotFound.ViewNotFound"
func (c *Client) DeleteView(request *DeleteViewRequest) (response *DeleteViewResponse, err error) {
    return c.DeleteViewWithContext(context.Background(), request)
}

// DeleteView
// This API is used to delete a view.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_VIEWNOTFOUND = "ResourceNotFound.ViewNotFound"
func (c *Client) DeleteViewWithContext(ctx context.Context, request *DeleteViewRequest) (response *DeleteViewResponse, err error) {
    if request == nil {
        request = NewDeleteViewRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteView")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteView require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteViewResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteVolumeRequest() (request *DeleteVolumeRequest) {
    request = &DeleteVolumeRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteVolume")
    
    
    return
}

func NewDeleteVolumeResponse() (response *DeleteVolumeResponse) {
    response = &DeleteVolumeResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteVolume
// This API is used to delete a data volume.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_VOLUMENOTFOUND = "ResourceNotFound.VolumeNotFound"
func (c *Client) DeleteVolume(request *DeleteVolumeRequest) (response *DeleteVolumeResponse, err error) {
    return c.DeleteVolumeWithContext(context.Background(), request)
}

// DeleteVolume
// This API is used to delete a data volume.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_VOLUMENOTFOUND = "ResourceNotFound.VolumeNotFound"
func (c *Client) DeleteVolumeWithContext(ctx context.Context, request *DeleteVolumeRequest) (response *DeleteVolumeResponse, err error) {
    if request == nil {
        request = NewDeleteVolumeRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteVolume")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteVolume require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteVolumeResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteWorkflowRequest() (request *DeleteWorkflowRequest) {
    request = &DeleteWorkflowRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteWorkflow")
    
    
    return
}

func NewDeleteWorkflowResponse() (response *DeleteWorkflowResponse) {
    response = &DeleteWorkflowResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteWorkflow
// Deletes a workflow
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_ONEFLOWRESOURCENOEXISTERROR = "ResourceNotFound.OneFlowResourceNoExistError"
func (c *Client) DeleteWorkflow(request *DeleteWorkflowRequest) (response *DeleteWorkflowResponse, err error) {
    return c.DeleteWorkflowWithContext(context.Background(), request)
}

// DeleteWorkflow
// Deletes a workflow
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_ONEFLOWRESOURCENOEXISTERROR = "ResourceNotFound.OneFlowResourceNoExistError"
func (c *Client) DeleteWorkflowWithContext(ctx context.Context, request *DeleteWorkflowRequest) (response *DeleteWorkflowResponse, err error) {
    if request == nil {
        request = NewDeleteWorkflowRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteWorkflow")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteWorkflow require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteWorkflowResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteWorkspaceRequest() (request *DeleteWorkspaceRequest) {
    request = &DeleteWorkspaceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteWorkspace")
    
    
    return
}

func NewDeleteWorkspaceResponse() (response *DeleteWorkspaceResponse) {
    response = &DeleteWorkspaceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteWorkspace
// Delete a workspace.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_ONEFLOWRESOURCENOEXISTERROR = "ResourceNotFound.OneFlowResourceNoExistError"
func (c *Client) DeleteWorkspace(request *DeleteWorkspaceRequest) (response *DeleteWorkspaceResponse, err error) {
    return c.DeleteWorkspaceWithContext(context.Background(), request)
}

// DeleteWorkspace
// Delete a workspace.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_ONEFLOWRESOURCENOEXISTERROR = "ResourceNotFound.OneFlowResourceNoExistError"
func (c *Client) DeleteWorkspaceWithContext(ctx context.Context, request *DeleteWorkspaceRequest) (response *DeleteWorkspaceResponse, err error) {
    if request == nil {
        request = NewDeleteWorkspaceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteWorkspace")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteWorkspace require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteWorkspaceResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteWorkspaceRoleRequest() (request *DeleteWorkspaceRoleRequest) {
    request = &DeleteWorkspaceRoleRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DeleteWorkspaceRole")
    
    
    return
}

func NewDeleteWorkspaceRoleResponse() (response *DeleteWorkspaceRoleResponse) {
    response = &DeleteWorkspaceRoleResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteWorkspaceRole
// Delete a workspace role.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_ONEFLOWRESOURCENOEXISTERROR = "ResourceNotFound.OneFlowResourceNoExistError"
func (c *Client) DeleteWorkspaceRole(request *DeleteWorkspaceRoleRequest) (response *DeleteWorkspaceRoleResponse, err error) {
    return c.DeleteWorkspaceRoleWithContext(context.Background(), request)
}

// DeleteWorkspaceRole
// Delete a workspace role.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_ONEFLOWRESOURCENOEXISTERROR = "ResourceNotFound.OneFlowResourceNoExistError"
func (c *Client) DeleteWorkspaceRoleWithContext(ctx context.Context, request *DeleteWorkspaceRoleRequest) (response *DeleteWorkspaceRoleResponse, err error) {
    if request == nil {
        request = NewDeleteWorkspaceRoleRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DeleteWorkspaceRole")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteWorkspaceRole require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteWorkspaceRoleResponse()
    err = c.Send(request, response)
    return
}

func NewDisableSemanticModelRequest() (request *DisableSemanticModelRequest) {
    request = &DisableSemanticModelRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "DisableSemanticModel")
    
    
    return
}

func NewDisableSemanticModelResponse() (response *DisableSemanticModelResponse) {
    response = &DisableSemanticModelResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DisableSemanticModel
// This API is used to take a semantic entity offline (in YAML format).
//
// error code that may be returned:
//  FAILEDOPERATION_COMMONUNKNOWN = "FailedOperation.CommonUnknown"
//  INVALIDPARAMETER_COMMONINVALIDARGUMENT = "InvalidParameter.CommonInvalidArgument"
//  INVALIDPARAMETER_DIMENSIONNOTFOUND = "InvalidParameter.DimensionNotFound"
//  INVALIDPARAMETER_METRICINVALIDSTATUS = "InvalidParameter.MetricInvalidStatus"
//  INVALIDPARAMETER_METRICNOTFOUND = "InvalidParameter.MetricNotFound"
//  INVALIDPARAMETER_SEMANTICMODELNOTFOUND = "InvalidParameter.SemanticModelNotFound"
//  MISSINGPARAMETER_METRICVIEWCONFIGNOTFOUND = "MissingParameter.MetricViewConfigNotFound"
func (c *Client) DisableSemanticModel(request *DisableSemanticModelRequest) (response *DisableSemanticModelResponse, err error) {
    return c.DisableSemanticModelWithContext(context.Background(), request)
}

// DisableSemanticModel
// This API is used to take a semantic entity offline (in YAML format).
//
// error code that may be returned:
//  FAILEDOPERATION_COMMONUNKNOWN = "FailedOperation.CommonUnknown"
//  INVALIDPARAMETER_COMMONINVALIDARGUMENT = "InvalidParameter.CommonInvalidArgument"
//  INVALIDPARAMETER_DIMENSIONNOTFOUND = "InvalidParameter.DimensionNotFound"
//  INVALIDPARAMETER_METRICINVALIDSTATUS = "InvalidParameter.MetricInvalidStatus"
//  INVALIDPARAMETER_METRICNOTFOUND = "InvalidParameter.MetricNotFound"
//  INVALIDPARAMETER_SEMANTICMODELNOTFOUND = "InvalidParameter.SemanticModelNotFound"
//  MISSINGPARAMETER_METRICVIEWCONFIGNOTFOUND = "MissingParameter.MetricViewConfigNotFound"
func (c *Client) DisableSemanticModelWithContext(ctx context.Context, request *DisableSemanticModelRequest) (response *DisableSemanticModelResponse, err error) {
    if request == nil {
        request = NewDisableSemanticModelRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "DisableSemanticModel")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DisableSemanticModel require credential")
    }

    request.SetContext(ctx)
    
    response = NewDisableSemanticModelResponse()
    err = c.Send(request, response)
    return
}

func NewEnableSemanticModelRequest() (request *EnableSemanticModelRequest) {
    request = &EnableSemanticModelRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "EnableSemanticModel")
    
    
    return
}

func NewEnableSemanticModelResponse() (response *EnableSemanticModelResponse) {
    response = &EnableSemanticModelResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// EnableSemanticModel
// This API is used to bring a semantic entity online (in YAML format).
//
// error code that may be returned:
//  FAILEDOPERATION_COMMONUNKNOWN = "FailedOperation.CommonUnknown"
//  INVALIDPARAMETER_COMMONINVALIDARGUMENT = "InvalidParameter.CommonInvalidArgument"
//  INVALIDPARAMETER_DIMENSIONNOTFOUND = "InvalidParameter.DimensionNotFound"
//  INVALIDPARAMETER_METRICINVALIDSTATUS = "InvalidParameter.MetricInvalidStatus"
//  INVALIDPARAMETER_METRICNOTFOUND = "InvalidParameter.MetricNotFound"
//  INVALIDPARAMETER_SEMANTICMODELNOTFOUND = "InvalidParameter.SemanticModelNotFound"
//  MISSINGPARAMETER_METRICVIEWCONFIGNOTFOUND = "MissingParameter.MetricViewConfigNotFound"
func (c *Client) EnableSemanticModel(request *EnableSemanticModelRequest) (response *EnableSemanticModelResponse, err error) {
    return c.EnableSemanticModelWithContext(context.Background(), request)
}

// EnableSemanticModel
// This API is used to bring a semantic entity online (in YAML format).
//
// error code that may be returned:
//  FAILEDOPERATION_COMMONUNKNOWN = "FailedOperation.CommonUnknown"
//  INVALIDPARAMETER_COMMONINVALIDARGUMENT = "InvalidParameter.CommonInvalidArgument"
//  INVALIDPARAMETER_DIMENSIONNOTFOUND = "InvalidParameter.DimensionNotFound"
//  INVALIDPARAMETER_METRICINVALIDSTATUS = "InvalidParameter.MetricInvalidStatus"
//  INVALIDPARAMETER_METRICNOTFOUND = "InvalidParameter.MetricNotFound"
//  INVALIDPARAMETER_SEMANTICMODELNOTFOUND = "InvalidParameter.SemanticModelNotFound"
//  MISSINGPARAMETER_METRICVIEWCONFIGNOTFOUND = "MissingParameter.MetricViewConfigNotFound"
func (c *Client) EnableSemanticModelWithContext(ctx context.Context, request *EnableSemanticModelRequest) (response *EnableSemanticModelResponse, err error) {
    if request == nil {
        request = NewEnableSemanticModelRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "EnableSemanticModel")
    
    if c.GetCredential() == nil {
        return nil, errors.New("EnableSemanticModel require credential")
    }

    request.SetContext(ctx)
    
    response = NewEnableSemanticModelResponse()
    err = c.Send(request, response)
    return
}

func NewExportSemanticModelRequest() (request *ExportSemanticModelRequest) {
    request = &ExportSemanticModelRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ExportSemanticModel")
    
    
    return
}

func NewExportSemanticModelResponse() (response *ExportSemanticModelResponse) {
    response = &ExportSemanticModelResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ExportSemanticModel
// This API is used to export semantic assets in YAML format.
//
// error code that may be returned:
//  FAILEDOPERATION_COMMONUNKNOWN = "FailedOperation.CommonUnknown"
//  INVALIDPARAMETER_COMMONINVALIDARGUMENT = "InvalidParameter.CommonInvalidArgument"
//  INVALIDPARAMETER_DIMENSIONNOTFOUND = "InvalidParameter.DimensionNotFound"
//  INVALIDPARAMETER_METRICINVALIDSTATUS = "InvalidParameter.MetricInvalidStatus"
//  INVALIDPARAMETER_METRICNOTFOUND = "InvalidParameter.MetricNotFound"
//  INVALIDPARAMETER_SEMANTICMODELNOTFOUND = "InvalidParameter.SemanticModelNotFound"
//  MISSINGPARAMETER_METRICVIEWCONFIGNOTFOUND = "MissingParameter.MetricViewConfigNotFound"
func (c *Client) ExportSemanticModel(request *ExportSemanticModelRequest) (response *ExportSemanticModelResponse, err error) {
    return c.ExportSemanticModelWithContext(context.Background(), request)
}

// ExportSemanticModel
// This API is used to export semantic assets in YAML format.
//
// error code that may be returned:
//  FAILEDOPERATION_COMMONUNKNOWN = "FailedOperation.CommonUnknown"
//  INVALIDPARAMETER_COMMONINVALIDARGUMENT = "InvalidParameter.CommonInvalidArgument"
//  INVALIDPARAMETER_DIMENSIONNOTFOUND = "InvalidParameter.DimensionNotFound"
//  INVALIDPARAMETER_METRICINVALIDSTATUS = "InvalidParameter.MetricInvalidStatus"
//  INVALIDPARAMETER_METRICNOTFOUND = "InvalidParameter.MetricNotFound"
//  INVALIDPARAMETER_SEMANTICMODELNOTFOUND = "InvalidParameter.SemanticModelNotFound"
//  MISSINGPARAMETER_METRICVIEWCONFIGNOTFOUND = "MissingParameter.MetricViewConfigNotFound"
func (c *Client) ExportSemanticModelWithContext(ctx context.Context, request *ExportSemanticModelRequest) (response *ExportSemanticModelResponse, err error) {
    if request == nil {
        request = NewExportSemanticModelRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ExportSemanticModel")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ExportSemanticModel require credential")
    }

    request.SetContext(ctx)
    
    response = NewExportSemanticModelResponse()
    err = c.Send(request, response)
    return
}

func NewGetAnalysisSpaceRequest() (request *GetAnalysisSpaceRequest) {
    request = &GetAnalysisSpaceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetAnalysisSpace")
    
    
    return
}

func NewGetAnalysisSpaceResponse() (response *GetAnalysisSpaceResponse) {
    response = &GetAnalysisSpaceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetAnalysisSpace
// This API is used to obtain the details of an analysis space (basic information only, excluding the resource list). To obtain the resource list, call ListAnalysisSpaceResources.
//
// error code that may be returned:
//  FAILEDOPERATION_COMMONUNKNOWN = "FailedOperation.CommonUnknown"
//  INVALIDPARAMETER_COMMONINVALIDARGUMENT = "InvalidParameter.CommonInvalidArgument"
//  INVALIDPARAMETER_DIMENSIONNOTFOUND = "InvalidParameter.DimensionNotFound"
//  INVALIDPARAMETER_METRICINVALIDSTATUS = "InvalidParameter.MetricInvalidStatus"
//  INVALIDPARAMETER_METRICNOTFOUND = "InvalidParameter.MetricNotFound"
//  INVALIDPARAMETER_SEMANTICMODELNOTFOUND = "InvalidParameter.SemanticModelNotFound"
//  MISSINGPARAMETER_METRICVIEWCONFIGNOTFOUND = "MissingParameter.MetricViewConfigNotFound"
func (c *Client) GetAnalysisSpace(request *GetAnalysisSpaceRequest) (response *GetAnalysisSpaceResponse, err error) {
    return c.GetAnalysisSpaceWithContext(context.Background(), request)
}

// GetAnalysisSpace
// This API is used to obtain the details of an analysis space (basic information only, excluding the resource list). To obtain the resource list, call ListAnalysisSpaceResources.
//
// error code that may be returned:
//  FAILEDOPERATION_COMMONUNKNOWN = "FailedOperation.CommonUnknown"
//  INVALIDPARAMETER_COMMONINVALIDARGUMENT = "InvalidParameter.CommonInvalidArgument"
//  INVALIDPARAMETER_DIMENSIONNOTFOUND = "InvalidParameter.DimensionNotFound"
//  INVALIDPARAMETER_METRICINVALIDSTATUS = "InvalidParameter.MetricInvalidStatus"
//  INVALIDPARAMETER_METRICNOTFOUND = "InvalidParameter.MetricNotFound"
//  INVALIDPARAMETER_SEMANTICMODELNOTFOUND = "InvalidParameter.SemanticModelNotFound"
//  MISSINGPARAMETER_METRICVIEWCONFIGNOTFOUND = "MissingParameter.MetricViewConfigNotFound"
func (c *Client) GetAnalysisSpaceWithContext(ctx context.Context, request *GetAnalysisSpaceRequest) (response *GetAnalysisSpaceResponse, err error) {
    if request == nil {
        request = NewGetAnalysisSpaceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetAnalysisSpace")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetAnalysisSpace require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetAnalysisSpaceResponse()
    err = c.Send(request, response)
    return
}

func NewGetAssetTagsRequest() (request *GetAssetTagsRequest) {
    request = &GetAssetTagsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetAssetTags")
    
    
    return
}

func NewGetAssetTagsResponse() (response *GetAssetTagsResponse) {
    response = &GetAssetTagsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetAssetTags
// This API is used to query the tag information of assets in batches.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) GetAssetTags(request *GetAssetTagsRequest) (response *GetAssetTagsResponse, err error) {
    return c.GetAssetTagsWithContext(context.Background(), request)
}

// GetAssetTags
// This API is used to query the tag information of assets in batches.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) GetAssetTagsWithContext(ctx context.Context, request *GetAssetTagsRequest) (response *GetAssetTagsResponse, err error) {
    if request == nil {
        request = NewGetAssetTagsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetAssetTags")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetAssetTags require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetAssetTagsResponse()
    err = c.Send(request, response)
    return
}

func NewGetCatalogRequest() (request *GetCatalogRequest) {
    request = &GetCatalogRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetCatalog")
    
    
    return
}

func NewGetCatalogResponse() (response *GetCatalogResponse) {
    response = &GetCatalogResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetCatalog
// This API is used to query catalog details.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
func (c *Client) GetCatalog(request *GetCatalogRequest) (response *GetCatalogResponse, err error) {
    return c.GetCatalogWithContext(context.Background(), request)
}

// GetCatalog
// This API is used to query catalog details.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
func (c *Client) GetCatalogWithContext(ctx context.Context, request *GetCatalogRequest) (response *GetCatalogResponse, err error) {
    if request == nil {
        request = NewGetCatalogRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetCatalog")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetCatalog require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetCatalogResponse()
    err = c.Send(request, response)
    return
}

func NewGetFileRequest() (request *GetFileRequest) {
    request = &GetFileRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetFile")
    
    
    return
}

func NewGetFileResponse() (response *GetFileResponse) {
    response = &GetFileResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetFile
// This API is used to obtain file metadata, optionally including file content, and supports reading historical snapshots by version.
//
// 
//
// **Prerequisites**
//
// 1. Pass in either `FileId` or `FilePath`, at least one is required. If both are passed in, `FileId` takes precedence;
//
// 2. The corresponding file must exist, and the caller must have read permission on the file;
//
// 3. If `VersionId` is passed in, the version must exist.
//
// 
//
// **Error codes (the Module for all is `Studio`)**
//
// 
//
// | Error Code | InnerCode | Description | Troubleshooting Suggestion |
//
// | --- | --- | --- | --- |
//
// | `MissingParameter.WorkspaceId` | 1030001 | `WorkspaceId` is missing. | Pass in `WorkspaceId`. |
//
// | `MissingParameter.FileId` | 1030003 | Both `FileId` and `FilePath` are empty. | Pass in either `FileId` or `FilePath`, at least one is required. |
//
// | `InvalidParameterValue.FileType` | 1030102 | The value of `FileType` is not supported. | Set `FileType` to `FILE`, `NOTEBOOK_FILE`, or `SQL_FILE`. |
//
// | `ResourceNotFound.FileNotFound` | 1030203 | The file does not exist or has been deleted. | Check `FileId` or `FilePath`. |
//
// | `ResourceNotFound.FileVersionNotFound` | 1030205 | The specified file version does not exist. | Check `VersionId`, or call `ListFileVersions` to obtain it. |
//
// | `UnauthorizedOperation.FileReadDenied` | 1030304 | You do not have read permission on the file. | Contact the file owner or workspace administrator for authorization. |
//
// | `InternalError` | 1030900 | Internal service error. | Contact support with the `RequestId`. |
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
func (c *Client) GetFile(request *GetFileRequest) (response *GetFileResponse, err error) {
    return c.GetFileWithContext(context.Background(), request)
}

// GetFile
// This API is used to obtain file metadata, optionally including file content, and supports reading historical snapshots by version.
//
// 
//
// **Prerequisites**
//
// 1. Pass in either `FileId` or `FilePath`, at least one is required. If both are passed in, `FileId` takes precedence;
//
// 2. The corresponding file must exist, and the caller must have read permission on the file;
//
// 3. If `VersionId` is passed in, the version must exist.
//
// 
//
// **Error codes (the Module for all is `Studio`)**
//
// 
//
// | Error Code | InnerCode | Description | Troubleshooting Suggestion |
//
// | --- | --- | --- | --- |
//
// | `MissingParameter.WorkspaceId` | 1030001 | `WorkspaceId` is missing. | Pass in `WorkspaceId`. |
//
// | `MissingParameter.FileId` | 1030003 | Both `FileId` and `FilePath` are empty. | Pass in either `FileId` or `FilePath`, at least one is required. |
//
// | `InvalidParameterValue.FileType` | 1030102 | The value of `FileType` is not supported. | Set `FileType` to `FILE`, `NOTEBOOK_FILE`, or `SQL_FILE`. |
//
// | `ResourceNotFound.FileNotFound` | 1030203 | The file does not exist or has been deleted. | Check `FileId` or `FilePath`. |
//
// | `ResourceNotFound.FileVersionNotFound` | 1030205 | The specified file version does not exist. | Check `VersionId`, or call `ListFileVersions` to obtain it. |
//
// | `UnauthorizedOperation.FileReadDenied` | 1030304 | You do not have read permission on the file. | Contact the file owner or workspace administrator for authorization. |
//
// | `InternalError` | 1030900 | Internal service error. | Contact support with the `RequestId`. |
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
func (c *Client) GetFileWithContext(ctx context.Context, request *GetFileRequest) (response *GetFileResponse, err error) {
    if request == nil {
        request = NewGetFileRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetFile")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetFile require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetFileResponse()
    err = c.Send(request, response)
    return
}

func NewGetFolderRequest() (request *GetFolderRequest) {
    request = &GetFolderRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetFolder")
    
    
    return
}

func NewGetFolderResponse() (response *GetFolderResponse) {
    response = &GetFolderResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetFolder
// Get folder details.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
func (c *Client) GetFolder(request *GetFolderRequest) (response *GetFolderResponse, err error) {
    return c.GetFolderWithContext(context.Background(), request)
}

// GetFolder
// Get folder details.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
func (c *Client) GetFolderWithContext(ctx context.Context, request *GetFolderRequest) (response *GetFolderResponse, err error) {
    if request == nil {
        request = NewGetFolderRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetFolder")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetFolder require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetFolderResponse()
    err = c.Send(request, response)
    return
}

func NewGetModelRequest() (request *GetModelRequest) {
    request = &GetModelRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetModel")
    
    
    return
}

func NewGetModelResponse() (response *GetModelResponse) {
    response = &GetModelResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetModel
// This API is used to obtain model details.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_MODELNOTFOUND = "ResourceNotFound.ModelNotFound"
func (c *Client) GetModel(request *GetModelRequest) (response *GetModelResponse, err error) {
    return c.GetModelWithContext(context.Background(), request)
}

// GetModel
// This API is used to obtain model details.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_MODELNOTFOUND = "ResourceNotFound.ModelNotFound"
func (c *Client) GetModelWithContext(ctx context.Context, request *GetModelRequest) (response *GetModelResponse, err error) {
    if request == nil {
        request = NewGetModelRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetModel")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetModel require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetModelResponse()
    err = c.Send(request, response)
    return
}

func NewGetModelVersionRequest() (request *GetModelVersionRequest) {
    request = &GetModelVersionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetModelVersion")
    
    
    return
}

func NewGetModelVersionResponse() (response *GetModelVersionResponse) {
    response = &GetModelVersionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetModelVersion
// This API is used to obtain model version details.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_MODELVERSIONNOTFOUND = "ResourceNotFound.ModelVersionNotFound"
func (c *Client) GetModelVersion(request *GetModelVersionRequest) (response *GetModelVersionResponse, err error) {
    return c.GetModelVersionWithContext(context.Background(), request)
}

// GetModelVersion
// This API is used to obtain model version details.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_MODELVERSIONNOTFOUND = "ResourceNotFound.ModelVersionNotFound"
func (c *Client) GetModelVersionWithContext(ctx context.Context, request *GetModelVersionRequest) (response *GetModelVersionResponse, err error) {
    if request == nil {
        request = NewGetModelVersionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetModelVersion")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetModelVersion require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetModelVersionResponse()
    err = c.Send(request, response)
    return
}

func NewGetQueryRequest() (request *GetQueryRequest) {
    request = &GetQueryRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetQuery")
    
    
    return
}

func NewGetQueryResponse() (response *GetQueryResponse) {
    response = &GetQueryResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetQuery
// This API is used to obtain SQL script details.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) GetQuery(request *GetQueryRequest) (response *GetQueryResponse, err error) {
    return c.GetQueryWithContext(context.Background(), request)
}

// GetQuery
// This API is used to obtain SQL script details.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) GetQueryWithContext(ctx context.Context, request *GetQueryRequest) (response *GetQueryResponse, err error) {
    if request == nil {
        request = NewGetQueryRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetQuery")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetQuery require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetQueryResponse()
    err = c.Send(request, response)
    return
}

func NewGetQueryRunRequest() (request *GetQueryRunRequest) {
    request = &GetQueryRunRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetQueryRun")
    
    
    return
}

func NewGetQueryRunResponse() (response *GetQueryRunResponse) {
    response = &GetQueryRunResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetQueryRun
// This API is used to obtain the result of an SQL script execution record.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) GetQueryRun(request *GetQueryRunRequest) (response *GetQueryRunResponse, err error) {
    return c.GetQueryRunWithContext(context.Background(), request)
}

// GetQueryRun
// This API is used to obtain the result of an SQL script execution record.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) GetQueryRunWithContext(ctx context.Context, request *GetQueryRunRequest) (response *GetQueryRunResponse, err error) {
    if request == nil {
        request = NewGetQueryRunRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetQueryRun")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetQueryRun require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetQueryRunResponse()
    err = c.Send(request, response)
    return
}

func NewGetSchemaRequest() (request *GetSchemaRequest) {
    request = &GetSchemaRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetSchema")
    
    
    return
}

func NewGetSchemaResponse() (response *GetSchemaResponse) {
    response = &GetSchemaResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetSchema
// This API is used to query schema details.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) GetSchema(request *GetSchemaRequest) (response *GetSchemaResponse, err error) {
    return c.GetSchemaWithContext(context.Background(), request)
}

// GetSchema
// This API is used to query schema details.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) GetSchemaWithContext(ctx context.Context, request *GetSchemaRequest) (response *GetSchemaResponse, err error) {
    if request == nil {
        request = NewGetSchemaRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetSchema")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetSchema require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetSchemaResponse()
    err = c.Send(request, response)
    return
}

func NewGetSemanticModelRequest() (request *GetSemanticModelRequest) {
    request = &GetSemanticModelRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetSemanticModel")
    
    
    return
}

func NewGetSemanticModelResponse() (response *GetSemanticModelResponse) {
    response = &GetSemanticModelResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetSemanticModel
// This API is used to query the details of a semantic model.
//
// error code that may be returned:
//  INVALIDPARAMETER_COMMONINVALIDARGUMENT = "InvalidParameter.CommonInvalidArgument"
//  INVALIDPARAMETER_SEMANTICMODELNOTFOUND = "InvalidParameter.SemanticModelNotFound"
func (c *Client) GetSemanticModel(request *GetSemanticModelRequest) (response *GetSemanticModelResponse, err error) {
    return c.GetSemanticModelWithContext(context.Background(), request)
}

// GetSemanticModel
// This API is used to query the details of a semantic model.
//
// error code that may be returned:
//  INVALIDPARAMETER_COMMONINVALIDARGUMENT = "InvalidParameter.CommonInvalidArgument"
//  INVALIDPARAMETER_SEMANTICMODELNOTFOUND = "InvalidParameter.SemanticModelNotFound"
func (c *Client) GetSemanticModelWithContext(ctx context.Context, request *GetSemanticModelRequest) (response *GetSemanticModelResponse, err error) {
    if request == nil {
        request = NewGetSemanticModelRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetSemanticModel")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetSemanticModel require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetSemanticModelResponse()
    err = c.Send(request, response)
    return
}

func NewGetTableRequest() (request *GetTableRequest) {
    request = &GetTableRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetTable")
    
    
    return
}

func NewGetTableResponse() (response *GetTableResponse) {
    response = &GetTableResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetTable
// This API is used to query table details.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
//  RESOURCENOTFOUND_TABLENOTFOUND = "ResourceNotFound.TableNotFound"
func (c *Client) GetTable(request *GetTableRequest) (response *GetTableResponse, err error) {
    return c.GetTableWithContext(context.Background(), request)
}

// GetTable
// This API is used to query table details.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
//  RESOURCENOTFOUND_TABLENOTFOUND = "ResourceNotFound.TableNotFound"
func (c *Client) GetTableWithContext(ctx context.Context, request *GetTableRequest) (response *GetTableResponse, err error) {
    if request == nil {
        request = NewGetTableRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetTable")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetTable require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetTableResponse()
    err = c.Send(request, response)
    return
}

func NewGetTablesRequest() (request *GetTablesRequest) {
    request = &GetTablesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetTables")
    
    
    return
}

func NewGetTablesResponse() (response *GetTablesResponse) {
    response = &GetTablesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetTables
// This API is used to obtain table metadata in batches. Use case: obtain detailed metadata of tables in batches based on a list of full table names (catalogName.schemaName.tableName). Prerequisites: read permission on the corresponding workspace is required, and only tables in catalogs for which the current workspace has permissions are returned. Permission check: filter tables by obtaining authorized catalog names through getAuthedCatalogNames. Tables that are not within the permission scope are silently skipped. Limitation: FullNames supports a maximum of 20 full table names.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_TABLENOTFOUND = "ResourceNotFound.TableNotFound"
func (c *Client) GetTables(request *GetTablesRequest) (response *GetTablesResponse, err error) {
    return c.GetTablesWithContext(context.Background(), request)
}

// GetTables
// This API is used to obtain table metadata in batches. Use case: obtain detailed metadata of tables in batches based on a list of full table names (catalogName.schemaName.tableName). Prerequisites: read permission on the corresponding workspace is required, and only tables in catalogs for which the current workspace has permissions are returned. Permission check: filter tables by obtaining authorized catalog names through getAuthedCatalogNames. Tables that are not within the permission scope are silently skipped. Limitation: FullNames supports a maximum of 20 full table names.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_TABLENOTFOUND = "ResourceNotFound.TableNotFound"
func (c *Client) GetTablesWithContext(ctx context.Context, request *GetTablesRequest) (response *GetTablesResponse, err error) {
    if request == nil {
        request = NewGetTablesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetTables")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetTables require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetTablesResponse()
    err = c.Send(request, response)
    return
}

func NewGetTagsRequest() (request *GetTagsRequest) {
    request = &GetTagsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetTags")
    
    
    return
}

func NewGetTagsResponse() (response *GetTagsResponse) {
    response = &GetTagsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetTags
// This API is used to query tag names and tag values in batches by tag ID and value ID. The results correspond to the order of the requested QueryItems.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) GetTags(request *GetTagsRequest) (response *GetTagsResponse, err error) {
    return c.GetTagsWithContext(context.Background(), request)
}

// GetTags
// This API is used to query tag names and tag values in batches by tag ID and value ID. The results correspond to the order of the requested QueryItems.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) GetTagsWithContext(ctx context.Context, request *GetTagsRequest) (response *GetTagsResponse, err error) {
    if request == nil {
        request = NewGetTagsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetTags")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetTags require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetTagsResponse()
    err = c.Send(request, response)
    return
}

func NewGetViewRequest() (request *GetViewRequest) {
    request = &GetViewRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetView")
    
    
    return
}

func NewGetViewResponse() (response *GetViewResponse) {
    response = &GetViewResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetView
// This API is used to query view details.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
//  RESOURCENOTFOUND_VIEWNOTFOUND = "ResourceNotFound.ViewNotFound"
func (c *Client) GetView(request *GetViewRequest) (response *GetViewResponse, err error) {
    return c.GetViewWithContext(context.Background(), request)
}

// GetView
// This API is used to query view details.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
//  RESOURCENOTFOUND_VIEWNOTFOUND = "ResourceNotFound.ViewNotFound"
func (c *Client) GetViewWithContext(ctx context.Context, request *GetViewRequest) (response *GetViewResponse, err error) {
    if request == nil {
        request = NewGetViewRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetView")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetView require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetViewResponse()
    err = c.Send(request, response)
    return
}

func NewGetVolumeRequest() (request *GetVolumeRequest) {
    request = &GetVolumeRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetVolume")
    
    
    return
}

func NewGetVolumeResponse() (response *GetVolumeResponse) {
    response = &GetVolumeResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetVolume
// This API is used to get model details.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_VOLUMENOTFOUND = "ResourceNotFound.VolumeNotFound"
func (c *Client) GetVolume(request *GetVolumeRequest) (response *GetVolumeResponse, err error) {
    return c.GetVolumeWithContext(context.Background(), request)
}

// GetVolume
// This API is used to get model details.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_VOLUMENOTFOUND = "ResourceNotFound.VolumeNotFound"
func (c *Client) GetVolumeWithContext(ctx context.Context, request *GetVolumeRequest) (response *GetVolumeResponse, err error) {
    if request == nil {
        request = NewGetVolumeRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetVolume")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetVolume require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetVolumeResponse()
    err = c.Send(request, response)
    return
}

func NewGetWorkflowRequest() (request *GetWorkflowRequest) {
    request = &GetWorkflowRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetWorkflow")
    
    
    return
}

func NewGetWorkflowResponse() (response *GetWorkflowResponse) {
    response = &GetWorkflowResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetWorkflow
// This API is used to query workflow details.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_WORKFLOWTRIGGERADVANCEDCONFIGERROR = "InvalidParameterValue.WorkflowTriggerAdvancedConfigError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) GetWorkflow(request *GetWorkflowRequest) (response *GetWorkflowResponse, err error) {
    return c.GetWorkflowWithContext(context.Background(), request)
}

// GetWorkflow
// This API is used to query workflow details.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_WORKFLOWTRIGGERADVANCEDCONFIGERROR = "InvalidParameterValue.WorkflowTriggerAdvancedConfigError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) GetWorkflowWithContext(ctx context.Context, request *GetWorkflowRequest) (response *GetWorkflowResponse, err error) {
    if request == nil {
        request = NewGetWorkflowRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetWorkflow")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetWorkflow require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetWorkflowResponse()
    err = c.Send(request, response)
    return
}

func NewGetWorkflowRunRequest() (request *GetWorkflowRunRequest) {
    request = &GetWorkflowRunRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetWorkflowRun")
    
    
    return
}

func NewGetWorkflowRunResponse() (response *GetWorkflowRunResponse) {
    response = &GetWorkflowRunResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetWorkflowRun
// Queries workflow running details.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_WORKFLOWEXECUTIONNOTEXIST = "ResourceNotFound.WorkflowExecutionNotExist"
func (c *Client) GetWorkflowRun(request *GetWorkflowRunRequest) (response *GetWorkflowRunResponse, err error) {
    return c.GetWorkflowRunWithContext(context.Background(), request)
}

// GetWorkflowRun
// Queries workflow running details.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR = "InternalError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_WORKFLOWEXECUTIONNOTEXIST = "ResourceNotFound.WorkflowExecutionNotExist"
func (c *Client) GetWorkflowRunWithContext(ctx context.Context, request *GetWorkflowRunRequest) (response *GetWorkflowRunResponse, err error) {
    if request == nil {
        request = NewGetWorkflowRunRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetWorkflowRun")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetWorkflowRun require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetWorkflowRunResponse()
    err = c.Send(request, response)
    return
}

func NewGetWorkflowTaskRunRequest() (request *GetWorkflowTaskRunRequest) {
    request = &GetWorkflowTaskRunRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetWorkflowTaskRun")
    
    
    return
}

func NewGetWorkflowTaskRunResponse() (response *GetWorkflowTaskRunResponse) {
    response = &GetWorkflowTaskRunResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetWorkflowTaskRun
// Query task execution details
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_TASKEXECUTIONNOTEXIST = "ResourceNotFound.TaskExecutionNotExist"
func (c *Client) GetWorkflowTaskRun(request *GetWorkflowTaskRunRequest) (response *GetWorkflowTaskRunResponse, err error) {
    return c.GetWorkflowTaskRunWithContext(context.Background(), request)
}

// GetWorkflowTaskRun
// Query task execution details
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_TASKEXECUTIONNOTEXIST = "ResourceNotFound.TaskExecutionNotExist"
func (c *Client) GetWorkflowTaskRunWithContext(ctx context.Context, request *GetWorkflowTaskRunRequest) (response *GetWorkflowTaskRunResponse, err error) {
    if request == nil {
        request = NewGetWorkflowTaskRunRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetWorkflowTaskRun")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetWorkflowTaskRun require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetWorkflowTaskRunResponse()
    err = c.Send(request, response)
    return
}

func NewGetWorkspaceRequest() (request *GetWorkspaceRequest) {
    request = &GetWorkspaceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GetWorkspace")
    
    
    return
}

func NewGetWorkspaceResponse() (response *GetWorkspaceResponse) {
    response = &GetWorkspaceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GetWorkspace
// Queries the details of a workspace.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_TASKEXECUTIONNOTEXIST = "ResourceNotFound.TaskExecutionNotExist"
func (c *Client) GetWorkspace(request *GetWorkspaceRequest) (response *GetWorkspaceResponse, err error) {
    return c.GetWorkspaceWithContext(context.Background(), request)
}

// GetWorkspace
// Queries the details of a workspace.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_TASKEXECUTIONNOTEXIST = "ResourceNotFound.TaskExecutionNotExist"
func (c *Client) GetWorkspaceWithContext(ctx context.Context, request *GetWorkspaceRequest) (response *GetWorkspaceResponse, err error) {
    if request == nil {
        request = NewGetWorkspaceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GetWorkspace")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GetWorkspace require credential")
    }

    request.SetContext(ctx)
    
    response = NewGetWorkspaceResponse()
    err = c.Send(request, response)
    return
}

func NewGrantEntityPermissionRequest() (request *GrantEntityPermissionRequest) {
    request = &GrantEntityPermissionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "GrantEntityPermission")
    
    
    return
}

func NewGrantEntityPermissionResponse() (response *GrantEntityPermissionResponse) {
    response = &GrantEntityPermissionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// GrantEntityPermission
// This API is used to grant operation permissions to entities in batches.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_TASKEXECUTIONNOTEXIST = "ResourceNotFound.TaskExecutionNotExist"
func (c *Client) GrantEntityPermission(request *GrantEntityPermissionRequest) (response *GrantEntityPermissionResponse, err error) {
    return c.GrantEntityPermissionWithContext(context.Background(), request)
}

// GrantEntityPermission
// This API is used to grant operation permissions to entities in batches.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_TASKEXECUTIONNOTEXIST = "ResourceNotFound.TaskExecutionNotExist"
func (c *Client) GrantEntityPermissionWithContext(ctx context.Context, request *GrantEntityPermissionRequest) (response *GrantEntityPermissionResponse, err error) {
    if request == nil {
        request = NewGrantEntityPermissionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "GrantEntityPermission")
    
    if c.GetCredential() == nil {
        return nil, errors.New("GrantEntityPermission require credential")
    }

    request.SetContext(ctx)
    
    response = NewGrantEntityPermissionResponse()
    err = c.Send(request, response)
    return
}

func NewKillWorkflowRunRequest() (request *KillWorkflowRunRequest) {
    request = &KillWorkflowRunRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "KillWorkflowRun")
    
    
    return
}

func NewKillWorkflowRunResponse() (response *KillWorkflowRunResponse) {
    response = &KillWorkflowRunResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// KillWorkflowRun
// This API is used to terminate a workflow run.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_NOWORKFLOWEXECUTIONNEEDOPERATE = "FailedOperation.NoWorkflowExecutionNeedOperate"
//  FAILEDOPERATION_WORKFLOWEXECUTIONHASBEENDELETED = "FailedOperation.WorkflowExecutionHasBeenDeleted"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMGROUPMISSINGERROR = "InvalidParameterValue.ParamGroupMissingError"
//  INVALIDPARAMETERVALUE_PARAMNULLERROR = "InvalidParameterValue.ParamNullError"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  REGIONERROR = "RegionError"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION_WORKFLOWEXECUTIONHASREACHEDFINALSTATECANNOTBESTOPPED = "UnsupportedOperation.WorkflowExecutionHasReachedFinalStateCannotBeStopped"
func (c *Client) KillWorkflowRun(request *KillWorkflowRunRequest) (response *KillWorkflowRunResponse, err error) {
    return c.KillWorkflowRunWithContext(context.Background(), request)
}

// KillWorkflowRun
// This API is used to terminate a workflow run.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_NOWORKFLOWEXECUTIONNEEDOPERATE = "FailedOperation.NoWorkflowExecutionNeedOperate"
//  FAILEDOPERATION_WORKFLOWEXECUTIONHASBEENDELETED = "FailedOperation.WorkflowExecutionHasBeenDeleted"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMGROUPMISSINGERROR = "InvalidParameterValue.ParamGroupMissingError"
//  INVALIDPARAMETERVALUE_PARAMNULLERROR = "InvalidParameterValue.ParamNullError"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  REGIONERROR = "RegionError"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION_WORKFLOWEXECUTIONHASREACHEDFINALSTATECANNOTBESTOPPED = "UnsupportedOperation.WorkflowExecutionHasReachedFinalStateCannotBeStopped"
func (c *Client) KillWorkflowRunWithContext(ctx context.Context, request *KillWorkflowRunRequest) (response *KillWorkflowRunResponse, err error) {
    if request == nil {
        request = NewKillWorkflowRunRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "KillWorkflowRun")
    
    if c.GetCredential() == nil {
        return nil, errors.New("KillWorkflowRun require credential")
    }

    request.SetContext(ctx)
    
    response = NewKillWorkflowRunResponse()
    err = c.Send(request, response)
    return
}

func NewListAnalysisSpacesRequest() (request *ListAnalysisSpacesRequest) {
    request = &ListAnalysisSpacesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListAnalysisSpaces")
    
    
    return
}

func NewListAnalysisSpacesResponse() (response *ListAnalysisSpacesResponse) {
    response = &ListAnalysisSpacesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListAnalysisSpaces
// This API is used to query the list of analysis spaces with page-based pagination. Enterprise sharing: visible to all members in the same workspace of the enterprise. The list is sorted by creation time in descending order.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_NOWORKFLOWEXECUTIONNEEDOPERATE = "FailedOperation.NoWorkflowExecutionNeedOperate"
//  FAILEDOPERATION_WORKFLOWEXECUTIONHASBEENDELETED = "FailedOperation.WorkflowExecutionHasBeenDeleted"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMGROUPMISSINGERROR = "InvalidParameterValue.ParamGroupMissingError"
//  INVALIDPARAMETERVALUE_PARAMNULLERROR = "InvalidParameterValue.ParamNullError"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  REGIONERROR = "RegionError"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION_WORKFLOWEXECUTIONHASREACHEDFINALSTATECANNOTBESTOPPED = "UnsupportedOperation.WorkflowExecutionHasReachedFinalStateCannotBeStopped"
func (c *Client) ListAnalysisSpaces(request *ListAnalysisSpacesRequest) (response *ListAnalysisSpacesResponse, err error) {
    return c.ListAnalysisSpacesWithContext(context.Background(), request)
}

// ListAnalysisSpaces
// This API is used to query the list of analysis spaces with page-based pagination. Enterprise sharing: visible to all members in the same workspace of the enterprise. The list is sorted by creation time in descending order.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_NOWORKFLOWEXECUTIONNEEDOPERATE = "FailedOperation.NoWorkflowExecutionNeedOperate"
//  FAILEDOPERATION_WORKFLOWEXECUTIONHASBEENDELETED = "FailedOperation.WorkflowExecutionHasBeenDeleted"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMGROUPMISSINGERROR = "InvalidParameterValue.ParamGroupMissingError"
//  INVALIDPARAMETERVALUE_PARAMNULLERROR = "InvalidParameterValue.ParamNullError"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  REGIONERROR = "RegionError"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION_WORKFLOWEXECUTIONHASREACHEDFINALSTATECANNOTBESTOPPED = "UnsupportedOperation.WorkflowExecutionHasReachedFinalStateCannotBeStopped"
func (c *Client) ListAnalysisSpacesWithContext(ctx context.Context, request *ListAnalysisSpacesRequest) (response *ListAnalysisSpacesResponse, err error) {
    if request == nil {
        request = NewListAnalysisSpacesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListAnalysisSpaces")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListAnalysisSpaces require credential")
    }

    request.SetContext(ctx)
    
    response = NewListAnalysisSpacesResponse()
    err = c.Send(request, response)
    return
}

func NewListCatalogNamesRequest() (request *ListCatalogNamesRequest) {
    request = &ListCatalogNamesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListCatalogNames")
    
    
    return
}

func NewListCatalogNamesResponse() (response *ListCatalogNamesResponse) {
    response = &ListCatalogNamesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListCatalogNames
// This API is used to query the data catalog name list by page.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_NOWORKFLOWEXECUTIONNEEDOPERATE = "FailedOperation.NoWorkflowExecutionNeedOperate"
//  FAILEDOPERATION_WORKFLOWEXECUTIONHASBEENDELETED = "FailedOperation.WorkflowExecutionHasBeenDeleted"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMGROUPMISSINGERROR = "InvalidParameterValue.ParamGroupMissingError"
//  INVALIDPARAMETERVALUE_PARAMNULLERROR = "InvalidParameterValue.ParamNullError"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  REGIONERROR = "RegionError"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION_WORKFLOWEXECUTIONHASREACHEDFINALSTATECANNOTBESTOPPED = "UnsupportedOperation.WorkflowExecutionHasReachedFinalStateCannotBeStopped"
func (c *Client) ListCatalogNames(request *ListCatalogNamesRequest) (response *ListCatalogNamesResponse, err error) {
    return c.ListCatalogNamesWithContext(context.Background(), request)
}

// ListCatalogNames
// This API is used to query the data catalog name list by page.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_NOWORKFLOWEXECUTIONNEEDOPERATE = "FailedOperation.NoWorkflowExecutionNeedOperate"
//  FAILEDOPERATION_WORKFLOWEXECUTIONHASBEENDELETED = "FailedOperation.WorkflowExecutionHasBeenDeleted"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMGROUPMISSINGERROR = "InvalidParameterValue.ParamGroupMissingError"
//  INVALIDPARAMETERVALUE_PARAMNULLERROR = "InvalidParameterValue.ParamNullError"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  REGIONERROR = "RegionError"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  UNKNOWNPARAMETER = "UnknownParameter"
//  UNSUPPORTEDOPERATION_WORKFLOWEXECUTIONHASREACHEDFINALSTATECANNOTBESTOPPED = "UnsupportedOperation.WorkflowExecutionHasReachedFinalStateCannotBeStopped"
func (c *Client) ListCatalogNamesWithContext(ctx context.Context, request *ListCatalogNamesRequest) (response *ListCatalogNamesResponse, err error) {
    if request == nil {
        request = NewListCatalogNamesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListCatalogNames")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListCatalogNames require credential")
    }

    request.SetContext(ctx)
    
    response = NewListCatalogNamesResponse()
    err = c.Send(request, response)
    return
}

func NewListCatalogsRequest() (request *ListCatalogsRequest) {
    request = &ListCatalogsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListCatalogs")
    
    
    return
}

func NewListCatalogsResponse() (response *ListCatalogsResponse) {
    response = &ListCatalogsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListCatalogs
// This API is used to obtain a paginated list of data catalogs.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListCatalogs(request *ListCatalogsRequest) (response *ListCatalogsResponse, err error) {
    return c.ListCatalogsWithContext(context.Background(), request)
}

// ListCatalogs
// This API is used to obtain a paginated list of data catalogs.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListCatalogsWithContext(ctx context.Context, request *ListCatalogsRequest) (response *ListCatalogsResponse, err error) {
    if request == nil {
        request = NewListCatalogsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListCatalogs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListCatalogs require credential")
    }

    request.SetContext(ctx)
    
    response = NewListCatalogsResponse()
    err = c.Send(request, response)
    return
}

func NewListConsoleGroupUsersRequest() (request *ListConsoleGroupUsersRequest) {
    request = &ListConsoleGroupUsersRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListConsoleGroupUsers")
    
    
    return
}

func NewListConsoleGroupUsersResponse() (response *ListConsoleGroupUsersResponse) {
    response = &ListConsoleGroupUsersResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListConsoleGroupUsers
// Queries the console user group member list. This API is a console-level API and is only supported in the central region: use ap-guangzhou for the Chinese site and ap-singapore for the international site. Calls from other regions will return UnsupportedRegion.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListConsoleGroupUsers(request *ListConsoleGroupUsersRequest) (response *ListConsoleGroupUsersResponse, err error) {
    return c.ListConsoleGroupUsersWithContext(context.Background(), request)
}

// ListConsoleGroupUsers
// Queries the console user group member list. This API is a console-level API and is only supported in the central region: use ap-guangzhou for the Chinese site and ap-singapore for the international site. Calls from other regions will return UnsupportedRegion.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListConsoleGroupUsersWithContext(ctx context.Context, request *ListConsoleGroupUsersRequest) (response *ListConsoleGroupUsersResponse, err error) {
    if request == nil {
        request = NewListConsoleGroupUsersRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListConsoleGroupUsers")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListConsoleGroupUsers require credential")
    }

    request.SetContext(ctx)
    
    response = NewListConsoleGroupUsersResponse()
    err = c.Send(request, response)
    return
}

func NewListConsoleGroupsRequest() (request *ListConsoleGroupsRequest) {
    request = &ListConsoleGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListConsoleGroups")
    
    
    return
}

func NewListConsoleGroupsResponse() (response *ListConsoleGroupsResponse) {
    response = &ListConsoleGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListConsoleGroups
// Queries the console user group list. This API is a console-level API and is only supported in the central region: use ap-guangzhou for the Chinese site and ap-singapore for the international site. Calls from other regions will return UnsupportedRegion.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListConsoleGroups(request *ListConsoleGroupsRequest) (response *ListConsoleGroupsResponse, err error) {
    return c.ListConsoleGroupsWithContext(context.Background(), request)
}

// ListConsoleGroups
// Queries the console user group list. This API is a console-level API and is only supported in the central region: use ap-guangzhou for the Chinese site and ap-singapore for the international site. Calls from other regions will return UnsupportedRegion.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListConsoleGroupsWithContext(ctx context.Context, request *ListConsoleGroupsRequest) (response *ListConsoleGroupsResponse, err error) {
    if request == nil {
        request = NewListConsoleGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListConsoleGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListConsoleGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewListConsoleGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewListConsoleRolesRequest() (request *ListConsoleRolesRequest) {
    request = &ListConsoleRolesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListConsoleRoles")
    
    
    return
}

func NewListConsoleRolesResponse() (response *ListConsoleRolesResponse) {
    response = &ListConsoleRolesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListConsoleRoles
// Queries the console role list. This API is a console-level API and is only supported in the central region: use ap-guangzhou for the Chinese site and ap-singapore for the international site. Calls from other regions will return UnsupportedRegion.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListConsoleRoles(request *ListConsoleRolesRequest) (response *ListConsoleRolesResponse, err error) {
    return c.ListConsoleRolesWithContext(context.Background(), request)
}

// ListConsoleRoles
// Queries the console role list. This API is a console-level API and is only supported in the central region: use ap-guangzhou for the Chinese site and ap-singapore for the international site. Calls from other regions will return UnsupportedRegion.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListConsoleRolesWithContext(ctx context.Context, request *ListConsoleRolesRequest) (response *ListConsoleRolesResponse, err error) {
    if request == nil {
        request = NewListConsoleRolesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListConsoleRoles")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListConsoleRoles require credential")
    }

    request.SetContext(ctx)
    
    response = NewListConsoleRolesResponse()
    err = c.Send(request, response)
    return
}

func NewListConsoleUsersRequest() (request *ListConsoleUsersRequest) {
    request = &ListConsoleUsersRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListConsoleUsers")
    
    
    return
}

func NewListConsoleUsersResponse() (response *ListConsoleUsersResponse) {
    response = &ListConsoleUsersResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListConsoleUsers
// Queries the console user list. This API is a console-level API and is only supported in the central region: use ap-guangzhou for the Chinese site and ap-singapore for the international site. Calls from other regions will return UnsupportedRegion.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListConsoleUsers(request *ListConsoleUsersRequest) (response *ListConsoleUsersResponse, err error) {
    return c.ListConsoleUsersWithContext(context.Background(), request)
}

// ListConsoleUsers
// Queries the console user list. This API is a console-level API and is only supported in the central region: use ap-guangzhou for the Chinese site and ap-singapore for the international site. Calls from other regions will return UnsupportedRegion.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListConsoleUsersWithContext(ctx context.Context, request *ListConsoleUsersRequest) (response *ListConsoleUsersResponse, err error) {
    if request == nil {
        request = NewListConsoleUsersRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListConsoleUsers")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListConsoleUsers require credential")
    }

    request.SetContext(ctx)
    
    response = NewListConsoleUsersResponse()
    err = c.Send(request, response)
    return
}

func NewListEntityPermissionScopesRequest() (request *ListEntityPermissionScopesRequest) {
    request = &ListEntityPermissionScopesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListEntityPermissionScopes")
    
    
    return
}

func NewListEntityPermissionScopesResponse() (response *ListEntityPermissionScopesResponse) {
    response = &ListEntityPermissionScopesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListEntityPermissionScopes
// This API is used to query entity permission types.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListEntityPermissionScopes(request *ListEntityPermissionScopesRequest) (response *ListEntityPermissionScopesResponse, err error) {
    return c.ListEntityPermissionScopesWithContext(context.Background(), request)
}

// ListEntityPermissionScopes
// This API is used to query entity permission types.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListEntityPermissionScopesWithContext(ctx context.Context, request *ListEntityPermissionScopesRequest) (response *ListEntityPermissionScopesResponse, err error) {
    if request == nil {
        request = NewListEntityPermissionScopesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListEntityPermissionScopes")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListEntityPermissionScopes require credential")
    }

    request.SetContext(ctx)
    
    response = NewListEntityPermissionScopesResponse()
    err = c.Send(request, response)
    return
}

func NewListEntityPermissionsRequest() (request *ListEntityPermissionsRequest) {
    request = &ListEntityPermissionsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListEntityPermissions")
    
    
    return
}

func NewListEntityPermissionsResponse() (response *ListEntityPermissionsResponse) {
    response = &ListEntityPermissionsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListEntityPermissions
// This API is used to query the list of authorized entities.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListEntityPermissions(request *ListEntityPermissionsRequest) (response *ListEntityPermissionsResponse, err error) {
    return c.ListEntityPermissionsWithContext(context.Background(), request)
}

// ListEntityPermissions
// This API is used to query the list of authorized entities.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListEntityPermissionsWithContext(ctx context.Context, request *ListEntityPermissionsRequest) (response *ListEntityPermissionsResponse, err error) {
    if request == nil {
        request = NewListEntityPermissionsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListEntityPermissions")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListEntityPermissions require credential")
    }

    request.SetContext(ctx)
    
    response = NewListEntityPermissionsResponse()
    err = c.Send(request, response)
    return
}

func NewListEntityTypeMetasRequest() (request *ListEntityTypeMetasRequest) {
    request = &ListEntityTypeMetasRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListEntityTypeMetas")
    
    
    return
}

func NewListEntityTypeMetasResponse() (response *ListEntityTypeMetasResponse) {
    response = &ListEntityTypeMetasResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListEntityTypeMetas
// This API is used to query all supported entity types and their display names.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListEntityTypeMetas(request *ListEntityTypeMetasRequest) (response *ListEntityTypeMetasResponse, err error) {
    return c.ListEntityTypeMetasWithContext(context.Background(), request)
}

// ListEntityTypeMetas
// This API is used to query all supported entity types and their display names.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListEntityTypeMetasWithContext(ctx context.Context, request *ListEntityTypeMetasRequest) (response *ListEntityTypeMetasResponse, err error) {
    if request == nil {
        request = NewListEntityTypeMetasRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListEntityTypeMetas")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListEntityTypeMetas require credential")
    }

    request.SetContext(ctx)
    
    response = NewListEntityTypeMetasResponse()
    err = c.Send(request, response)
    return
}

func NewListFeatureTablesRequest() (request *ListFeatureTablesRequest) {
    request = &ListFeatureTablesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListFeatureTables")
    
    
    return
}

func NewListFeatureTablesResponse() (response *ListFeatureTablesResponse) {
    response = &ListFeatureTablesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListFeatureTables
// This API is used to query the feature table list.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) ListFeatureTables(request *ListFeatureTablesRequest) (response *ListFeatureTablesResponse, err error) {
    return c.ListFeatureTablesWithContext(context.Background(), request)
}

// ListFeatureTables
// This API is used to query the feature table list.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) ListFeatureTablesWithContext(ctx context.Context, request *ListFeatureTablesRequest) (response *ListFeatureTablesResponse, err error) {
    if request == nil {
        request = NewListFeatureTablesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListFeatureTables")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListFeatureTables require credential")
    }

    request.SetContext(ctx)
    
    response = NewListFeatureTablesResponse()
    err = c.Send(request, response)
    return
}

func NewListFilesRequest() (request *ListFilesRequest) {
    request = &ListFilesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListFiles")
    
    
    return
}

func NewListFilesResponse() (response *ListFilesResponse) {
    response = &ListFilesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListFiles
// Get the folder and file list
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) ListFiles(request *ListFilesRequest) (response *ListFilesResponse, err error) {
    return c.ListFilesWithContext(context.Background(), request)
}

// ListFiles
// Get the folder and file list
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) ListFilesWithContext(ctx context.Context, request *ListFilesRequest) (response *ListFilesResponse, err error) {
    if request == nil {
        request = NewListFilesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListFiles")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListFiles require credential")
    }

    request.SetContext(ctx)
    
    response = NewListFilesResponse()
    err = c.Send(request, response)
    return
}

func NewListLocationsRequest() (request *ListLocationsRequest) {
    request = &ListLocationsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListLocations")
    
    
    return
}

func NewListLocationsResponse() (response *ListLocationsResponse) {
    response = &ListLocationsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListLocations
// This API is used to query the storage location list by page.
//
// Use case: This API is used to query the storage location details list in a data lake warehouse by page, with support for pattern matching and snapshot pagination.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) ListLocations(request *ListLocationsRequest) (response *ListLocationsResponse, err error) {
    return c.ListLocationsWithContext(context.Background(), request)
}

// ListLocations
// This API is used to query the storage location list by page.
//
// Use case: This API is used to query the storage location details list in a data lake warehouse by page, with support for pattern matching and snapshot pagination.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) ListLocationsWithContext(ctx context.Context, request *ListLocationsRequest) (response *ListLocationsResponse, err error) {
    if request == nil {
        request = NewListLocationsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListLocations")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListLocations require credential")
    }

    request.SetContext(ctx)
    
    response = NewListLocationsResponse()
    err = c.Send(request, response)
    return
}

func NewListModelsRequest() (request *ListModelsRequest) {
    request = &ListModelsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListModels")
    
    
    return
}

func NewListModelsResponse() (response *ListModelsResponse) {
    response = &ListModelsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListModels
// This API is used to obtain model information by page.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) ListModels(request *ListModelsRequest) (response *ListModelsResponse, err error) {
    return c.ListModelsWithContext(context.Background(), request)
}

// ListModels
// This API is used to obtain model information by page.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) ListModelsWithContext(ctx context.Context, request *ListModelsRequest) (response *ListModelsResponse, err error) {
    if request == nil {
        request = NewListModelsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListModels")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListModels require credential")
    }

    request.SetContext(ctx)
    
    response = NewListModelsResponse()
    err = c.Send(request, response)
    return
}

func NewListQueriesRequest() (request *ListQueriesRequest) {
    request = &ListQueriesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListQueries")
    
    
    return
}

func NewListQueriesResponse() (response *ListQueriesResponse) {
    response = &ListQueriesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListQueries
// This API is used to obtain the SQL script list.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
func (c *Client) ListQueries(request *ListQueriesRequest) (response *ListQueriesResponse, err error) {
    return c.ListQueriesWithContext(context.Background(), request)
}

// ListQueries
// This API is used to obtain the SQL script list.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
func (c *Client) ListQueriesWithContext(ctx context.Context, request *ListQueriesRequest) (response *ListQueriesResponse, err error) {
    if request == nil {
        request = NewListQueriesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListQueries")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListQueries require credential")
    }

    request.SetContext(ctx)
    
    response = NewListQueriesResponse()
    err = c.Send(request, response)
    return
}

func NewListQueryRunsRequest() (request *ListQueryRunsRequest) {
    request = &ListQueryRunsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListQueryRuns")
    
    
    return
}

func NewListQueryRunsResponse() (response *ListQueryRunsResponse) {
    response = &ListQueryRunsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListQueryRuns
// This API is used to obtain all running records of a SQL script.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
func (c *Client) ListQueryRuns(request *ListQueryRunsRequest) (response *ListQueryRunsResponse, err error) {
    return c.ListQueryRunsWithContext(context.Background(), request)
}

// ListQueryRuns
// This API is used to obtain all running records of a SQL script.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
func (c *Client) ListQueryRunsWithContext(ctx context.Context, request *ListQueryRunsRequest) (response *ListQueryRunsResponse, err error) {
    if request == nil {
        request = NewListQueryRunsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListQueryRuns")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListQueryRuns require credential")
    }

    request.SetContext(ctx)
    
    response = NewListQueryRunsResponse()
    err = c.Send(request, response)
    return
}

func NewListReleasedQueriesRequest() (request *ListReleasedQueriesRequest) {
    request = &ListReleasedQueriesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListReleasedQueries")
    
    
    return
}

func NewListReleasedQueriesResponse() (response *ListReleasedQueriesResponse) {
    response = &ListReleasedQueriesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListReleasedQueries
// This API is used to obtain the list of published SQL scripts.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
func (c *Client) ListReleasedQueries(request *ListReleasedQueriesRequest) (response *ListReleasedQueriesResponse, err error) {
    return c.ListReleasedQueriesWithContext(context.Background(), request)
}

// ListReleasedQueries
// This API is used to obtain the list of published SQL scripts.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
func (c *Client) ListReleasedQueriesWithContext(ctx context.Context, request *ListReleasedQueriesRequest) (response *ListReleasedQueriesResponse, err error) {
    if request == nil {
        request = NewListReleasedQueriesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListReleasedQueries")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListReleasedQueries require credential")
    }

    request.SetContext(ctx)
    
    response = NewListReleasedQueriesResponse()
    err = c.Send(request, response)
    return
}

func NewListScheduledTaskLogsRequest() (request *ListScheduledTaskLogsRequest) {
    request = &ListScheduledTaskLogsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListScheduledTaskLogs")
    
    
    return
}

func NewListScheduledTaskLogsResponse() (response *ListScheduledTaskLogsResponse) {
    response = &ListScheduledTaskLogsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListScheduledTaskLogs
// This API is used to query the execution record list.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
func (c *Client) ListScheduledTaskLogs(request *ListScheduledTaskLogsRequest) (response *ListScheduledTaskLogsResponse, err error) {
    return c.ListScheduledTaskLogsWithContext(context.Background(), request)
}

// ListScheduledTaskLogs
// This API is used to query the execution record list.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
func (c *Client) ListScheduledTaskLogsWithContext(ctx context.Context, request *ListScheduledTaskLogsRequest) (response *ListScheduledTaskLogsResponse, err error) {
    if request == nil {
        request = NewListScheduledTaskLogsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListScheduledTaskLogs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListScheduledTaskLogs require credential")
    }

    request.SetContext(ctx)
    
    response = NewListScheduledTaskLogsResponse()
    err = c.Send(request, response)
    return
}

func NewListScheduledTasksRequest() (request *ListScheduledTasksRequest) {
    request = &ListScheduledTasksRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListScheduledTasks")
    
    
    return
}

func NewListScheduledTasksResponse() (response *ListScheduledTasksResponse) {
    response = &ListScheduledTasksResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListScheduledTasks
// This API is used to query the scheduled task list in a workspace by page. It supports filtering by SessionType, AnalysisSpaceId, and TaskName. The response contains the complete task details, including SkillIds and MCPIds.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
func (c *Client) ListScheduledTasks(request *ListScheduledTasksRequest) (response *ListScheduledTasksResponse, err error) {
    return c.ListScheduledTasksWithContext(context.Background(), request)
}

// ListScheduledTasks
// This API is used to query the scheduled task list in a workspace by page. It supports filtering by SessionType, AnalysisSpaceId, and TaskName. The response contains the complete task details, including SkillIds and MCPIds.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
func (c *Client) ListScheduledTasksWithContext(ctx context.Context, request *ListScheduledTasksRequest) (response *ListScheduledTasksResponse, err error) {
    if request == nil {
        request = NewListScheduledTasksRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListScheduledTasks")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListScheduledTasks require credential")
    }

    request.SetContext(ctx)
    
    response = NewListScheduledTasksResponse()
    err = c.Send(request, response)
    return
}

func NewListSchemaNamesRequest() (request *ListSchemaNamesRequest) {
    request = &ListSchemaNamesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListSchemaNames")
    
    
    return
}

func NewListSchemaNamesResponse() (response *ListSchemaNamesResponse) {
    response = &ListSchemaNamesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListSchemaNames
// This API is used to query the database name list by page.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
func (c *Client) ListSchemaNames(request *ListSchemaNamesRequest) (response *ListSchemaNamesResponse, err error) {
    return c.ListSchemaNamesWithContext(context.Background(), request)
}

// ListSchemaNames
// This API is used to query the database name list by page.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
func (c *Client) ListSchemaNamesWithContext(ctx context.Context, request *ListSchemaNamesRequest) (response *ListSchemaNamesResponse, err error) {
    if request == nil {
        request = NewListSchemaNamesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListSchemaNames")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListSchemaNames require credential")
    }

    request.SetContext(ctx)
    
    response = NewListSchemaNamesResponse()
    err = c.Send(request, response)
    return
}

func NewListSchemasRequest() (request *ListSchemasRequest) {
    request = &ListSchemasRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListSchemas")
    
    
    return
}

func NewListSchemasResponse() (response *ListSchemasResponse) {
    response = &ListSchemasResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListSchemas
// This API is used to get the schema list.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
func (c *Client) ListSchemas(request *ListSchemasRequest) (response *ListSchemasResponse, err error) {
    return c.ListSchemasWithContext(context.Background(), request)
}

// ListSchemas
// This API is used to get the schema list.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
func (c *Client) ListSchemasWithContext(ctx context.Context, request *ListSchemasRequest) (response *ListSchemasResponse, err error) {
    if request == nil {
        request = NewListSchemasRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListSchemas")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListSchemas require credential")
    }

    request.SetContext(ctx)
    
    response = NewListSchemasResponse()
    err = c.Send(request, response)
    return
}

func NewListSemanticModelsRequest() (request *ListSemanticModelsRequest) {
    request = &ListSemanticModelsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListSemanticModels")
    
    
    return
}

func NewListSemanticModelsResponse() (response *ListSemanticModelsResponse) {
    response = &ListSemanticModelsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListSemanticModels
// This API is used to query the list of semantic models.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
func (c *Client) ListSemanticModels(request *ListSemanticModelsRequest) (response *ListSemanticModelsResponse, err error) {
    return c.ListSemanticModelsWithContext(context.Background(), request)
}

// ListSemanticModels
// This API is used to query the list of semantic models.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
func (c *Client) ListSemanticModelsWithContext(ctx context.Context, request *ListSemanticModelsRequest) (response *ListSemanticModelsResponse, err error) {
    if request == nil {
        request = NewListSemanticModelsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListSemanticModels")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListSemanticModels require credential")
    }

    request.SetContext(ctx)
    
    response = NewListSemanticModelsResponse()
    err = c.Send(request, response)
    return
}

func NewListTableNamesRequest() (request *ListTableNamesRequest) {
    request = &ListTableNamesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListTableNames")
    
    
    return
}

func NewListTableNamesResponse() (response *ListTableNamesResponse) {
    response = &ListTableNamesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListTableNames
// This API is used to query the data table name list by page.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
func (c *Client) ListTableNames(request *ListTableNamesRequest) (response *ListTableNamesResponse, err error) {
    return c.ListTableNamesWithContext(context.Background(), request)
}

// ListTableNames
// This API is used to query the data table name list by page.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
func (c *Client) ListTableNamesWithContext(ctx context.Context, request *ListTableNamesRequest) (response *ListTableNamesResponse, err error) {
    if request == nil {
        request = NewListTableNamesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListTableNames")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListTableNames require credential")
    }

    request.SetContext(ctx)
    
    response = NewListTableNamesResponse()
    err = c.Send(request, response)
    return
}

func NewListTablesRequest() (request *ListTablesRequest) {
    request = &ListTablesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListTables")
    
    
    return
}

func NewListTablesResponse() (response *ListTablesResponse) {
    response = &ListTablesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListTables
// This API is used to get the table list.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) ListTables(request *ListTablesRequest) (response *ListTablesResponse, err error) {
    return c.ListTablesWithContext(context.Background(), request)
}

// ListTables
// This API is used to get the table list.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) ListTablesWithContext(ctx context.Context, request *ListTablesRequest) (response *ListTablesResponse, err error) {
    if request == nil {
        request = NewListTablesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListTables")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListTables require credential")
    }

    request.SetContext(ctx)
    
    response = NewListTablesResponse()
    err = c.Send(request, response)
    return
}

func NewListTagsRequest() (request *ListTagsRequest) {
    request = &ListTagsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListTags")
    
    
    return
}

func NewListTagsResponse() (response *ListTagsResponse) {
    response = &ListTagsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListTags
// This API is used to query the tag list. It supports filtering by conditions and includes pagination.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListTags(request *ListTagsRequest) (response *ListTagsResponse, err error) {
    return c.ListTagsWithContext(context.Background(), request)
}

// ListTags
// This API is used to query the tag list. It supports filtering by conditions and includes pagination.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListTagsWithContext(ctx context.Context, request *ListTagsRequest) (response *ListTagsResponse, err error) {
    if request == nil {
        request = NewListTagsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListTags")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListTags require credential")
    }

    request.SetContext(ctx)
    
    response = NewListTagsResponse()
    err = c.Send(request, response)
    return
}

func NewListViewNamesRequest() (request *ListViewNamesRequest) {
    request = &ListViewNamesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListViewNames")
    
    
    return
}

func NewListViewNamesResponse() (response *ListViewNamesResponse) {
    response = &ListViewNamesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListViewNames
// This API is used to query the list of view names with pagination.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListViewNames(request *ListViewNamesRequest) (response *ListViewNamesResponse, err error) {
    return c.ListViewNamesWithContext(context.Background(), request)
}

// ListViewNames
// This API is used to query the list of view names with pagination.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) ListViewNamesWithContext(ctx context.Context, request *ListViewNamesRequest) (response *ListViewNamesResponse, err error) {
    if request == nil {
        request = NewListViewNamesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListViewNames")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListViewNames require credential")
    }

    request.SetContext(ctx)
    
    response = NewListViewNamesResponse()
    err = c.Send(request, response)
    return
}

func NewListViewsRequest() (request *ListViewsRequest) {
    request = &ListViewsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListViews")
    
    
    return
}

func NewListViewsResponse() (response *ListViewsResponse) {
    response = &ListViewsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListViews
// This API is used to obtain the view list.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) ListViews(request *ListViewsRequest) (response *ListViewsResponse, err error) {
    return c.ListViewsWithContext(context.Background(), request)
}

// ListViews
// This API is used to obtain the view list.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) ListViewsWithContext(ctx context.Context, request *ListViewsRequest) (response *ListViewsResponse, err error) {
    if request == nil {
        request = NewListViewsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListViews")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListViews require credential")
    }

    request.SetContext(ctx)
    
    response = NewListViewsResponse()
    err = c.Send(request, response)
    return
}

func NewListVolumesRequest() (request *ListVolumesRequest) {
    request = &ListVolumesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListVolumes")
    
    
    return
}

func NewListVolumesResponse() (response *ListVolumesResponse) {
    response = &ListVolumesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListVolumes
// This API is used to obtain volume information with pagination.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) ListVolumes(request *ListVolumesRequest) (response *ListVolumesResponse, err error) {
    return c.ListVolumesWithContext(context.Background(), request)
}

// ListVolumes
// This API is used to obtain volume information with pagination.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_CATALOGNOTFOUND = "ResourceNotFound.CatalogNotFound"
//  RESOURCENOTFOUND_SCHEMANOTFOUND = "ResourceNotFound.SchemaNotFound"
func (c *Client) ListVolumesWithContext(ctx context.Context, request *ListVolumesRequest) (response *ListVolumesResponse, err error) {
    if request == nil {
        request = NewListVolumesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListVolumes")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListVolumes require credential")
    }

    request.SetContext(ctx)
    
    response = NewListVolumesResponse()
    err = c.Send(request, response)
    return
}

func NewListWorkflowRunsRequest() (request *ListWorkflowRunsRequest) {
    request = &ListWorkflowRunsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListWorkflowRuns")
    
    
    return
}

func NewListWorkflowRunsResponse() (response *ListWorkflowRunsResponse) {
    response = &ListWorkflowRunsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListWorkflowRuns
// This API is used to list workflow runs.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXISTWORKFLOWEXECUTIONS = "FailedOperation.ExistWorkflowExecutions"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETER = "InvalidParameterValue.InvalidParameter"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_PARAMNULLERROR = "InvalidParameterValue.ParamNullError"
//  INVALIDPARAMETERVALUE_WORKFLOWENDTIMELESSSTARTTIME = "InvalidParameterValue.WorkflowEndTimeLessStartTime"
//  INVALIDPARAMETERVALUE_WORKFLOWQUERYENDTIMEANDSTARTTIMEEXCEED = "InvalidParameterValue.WorkflowQueryEndTimeAndStartTimeExceed"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_WORKFLOWNOTEXIST = "ResourceNotFound.WorkflowNotExist"
func (c *Client) ListWorkflowRuns(request *ListWorkflowRunsRequest) (response *ListWorkflowRunsResponse, err error) {
    return c.ListWorkflowRunsWithContext(context.Background(), request)
}

// ListWorkflowRuns
// This API is used to list workflow runs.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_EXISTWORKFLOWEXECUTIONS = "FailedOperation.ExistWorkflowExecutions"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETER = "InvalidParameterValue.InvalidParameter"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_PARAMNULLERROR = "InvalidParameterValue.ParamNullError"
//  INVALIDPARAMETERVALUE_WORKFLOWENDTIMELESSSTARTTIME = "InvalidParameterValue.WorkflowEndTimeLessStartTime"
//  INVALIDPARAMETERVALUE_WORKFLOWQUERYENDTIMEANDSTARTTIMEEXCEED = "InvalidParameterValue.WorkflowQueryEndTimeAndStartTimeExceed"
//  MISSINGPARAMETER_MISSINGPARAMETER = "MissingParameter.MissingParameter"
//  RESOURCENOTFOUND_WORKFLOWNOTEXIST = "ResourceNotFound.WorkflowNotExist"
func (c *Client) ListWorkflowRunsWithContext(ctx context.Context, request *ListWorkflowRunsRequest) (response *ListWorkflowRunsResponse, err error) {
    if request == nil {
        request = NewListWorkflowRunsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListWorkflowRuns")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListWorkflowRuns require credential")
    }

    request.SetContext(ctx)
    
    response = NewListWorkflowRunsResponse()
    err = c.Send(request, response)
    return
}

func NewListWorkflowTaskRunsRequest() (request *ListWorkflowTaskRunsRequest) {
    request = &ListWorkflowTaskRunsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListWorkflowTaskRuns")
    
    
    return
}

func NewListWorkflowTaskRunsResponse() (response *ListWorkflowTaskRunsResponse) {
    response = &ListWorkflowTaskRunsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListWorkflowTaskRuns
// Query the historical operation list of workflow tasks
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_PARAMNULLERROR = "InvalidParameterValue.ParamNullError"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  REGIONERROR = "RegionError"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ListWorkflowTaskRuns(request *ListWorkflowTaskRunsRequest) (response *ListWorkflowTaskRunsResponse, err error) {
    return c.ListWorkflowTaskRunsWithContext(context.Background(), request)
}

// ListWorkflowTaskRuns
// Query the historical operation list of workflow tasks
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_PARAMNULLERROR = "InvalidParameterValue.ParamNullError"
//  MISSINGPARAMETER = "MissingParameter"
//  OPERATIONDENIED = "OperationDenied"
//  REGIONERROR = "RegionError"
//  RESOURCENOTFOUND = "ResourceNotFound"
func (c *Client) ListWorkflowTaskRunsWithContext(ctx context.Context, request *ListWorkflowTaskRunsRequest) (response *ListWorkflowTaskRunsResponse, err error) {
    if request == nil {
        request = NewListWorkflowTaskRunsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListWorkflowTaskRuns")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListWorkflowTaskRuns require credential")
    }

    request.SetContext(ctx)
    
    response = NewListWorkflowTaskRunsResponse()
    err = c.Send(request, response)
    return
}

func NewListWorkflowsRequest() (request *ListWorkflowsRequest) {
    request = &ListWorkflowsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListWorkflows")
    
    
    return
}

func NewListWorkflowsResponse() (response *ListWorkflowsResponse) {
    response = &ListWorkflowsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListWorkflows
// This API is used to query the list of workflows.
//
// error code that may be returned:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_LISTWORKFLOWFILTERPARAMERROR = "InvalidParameterValue.ListWorkflowFilterParamError"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_WORKFLOWTRIGGERADVANCEDCONFIGERROR = "InvalidParameterValue.WorkflowTriggerAdvancedConfigError"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) ListWorkflows(request *ListWorkflowsRequest) (response *ListWorkflowsResponse, err error) {
    return c.ListWorkflowsWithContext(context.Background(), request)
}

// ListWorkflows
// This API is used to query the list of workflows.
//
// error code that may be returned:
//  AUTHFAILURE = "AuthFailure"
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETER = "InvalidParameter"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_LISTWORKFLOWFILTERPARAMERROR = "InvalidParameterValue.ListWorkflowFilterParamError"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_WORKFLOWTRIGGERADVANCEDCONFIGERROR = "InvalidParameterValue.WorkflowTriggerAdvancedConfigError"
//  MISSINGPARAMETER = "MissingParameter"
func (c *Client) ListWorkflowsWithContext(ctx context.Context, request *ListWorkflowsRequest) (response *ListWorkflowsResponse, err error) {
    if request == nil {
        request = NewListWorkflowsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListWorkflows")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListWorkflows require credential")
    }

    request.SetContext(ctx)
    
    response = NewListWorkflowsResponse()
    err = c.Send(request, response)
    return
}

func NewListWorkspaceGroupUsersRequest() (request *ListWorkspaceGroupUsersRequest) {
    request = &ListWorkspaceGroupUsersRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListWorkspaceGroupUsers")
    
    
    return
}

func NewListWorkspaceGroupUsersResponse() (response *ListWorkspaceGroupUsersResponse) {
    response = &ListWorkspaceGroupUsersResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListWorkspaceGroupUsers
// This API is used to query the list of users in a workspace user group.
//
// error code that may be returned:
//  INVALIDPARAMETER_UGRUSERNOTEXIST = "InvalidParameter.UGRUserNotExist"
//  INVALIDPARAMETERVALUE_GROUPNOTEXIST = "InvalidParameterValue.GroupNotExist"
//  INVALIDPARAMETERVALUE_INVALIDGROUPID = "InvalidParameterValue.InvalidGroupId"
//  UNSUPPORTEDOPERATION_DELETESYSTEMGROUPFAIL = "UnsupportedOperation.DeleteSystemGroupFail"
//  UNSUPPORTEDOPERATION_UPDATESYSTEMGROUPFAIL = "UnsupportedOperation.UpdateSystemGroupFail"
func (c *Client) ListWorkspaceGroupUsers(request *ListWorkspaceGroupUsersRequest) (response *ListWorkspaceGroupUsersResponse, err error) {
    return c.ListWorkspaceGroupUsersWithContext(context.Background(), request)
}

// ListWorkspaceGroupUsers
// This API is used to query the list of users in a workspace user group.
//
// error code that may be returned:
//  INVALIDPARAMETER_UGRUSERNOTEXIST = "InvalidParameter.UGRUserNotExist"
//  INVALIDPARAMETERVALUE_GROUPNOTEXIST = "InvalidParameterValue.GroupNotExist"
//  INVALIDPARAMETERVALUE_INVALIDGROUPID = "InvalidParameterValue.InvalidGroupId"
//  UNSUPPORTEDOPERATION_DELETESYSTEMGROUPFAIL = "UnsupportedOperation.DeleteSystemGroupFail"
//  UNSUPPORTEDOPERATION_UPDATESYSTEMGROUPFAIL = "UnsupportedOperation.UpdateSystemGroupFail"
func (c *Client) ListWorkspaceGroupUsersWithContext(ctx context.Context, request *ListWorkspaceGroupUsersRequest) (response *ListWorkspaceGroupUsersResponse, err error) {
    if request == nil {
        request = NewListWorkspaceGroupUsersRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListWorkspaceGroupUsers")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListWorkspaceGroupUsers require credential")
    }

    request.SetContext(ctx)
    
    response = NewListWorkspaceGroupUsersResponse()
    err = c.Send(request, response)
    return
}

func NewListWorkspaceGroupsRequest() (request *ListWorkspaceGroupsRequest) {
    request = &ListWorkspaceGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListWorkspaceGroups")
    
    
    return
}

func NewListWorkspaceGroupsResponse() (response *ListWorkspaceGroupsResponse) {
    response = &ListWorkspaceGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListWorkspaceGroups
// This API is used to query the list of user groups in a workspace.
//
// error code that may be returned:
//  INVALIDPARAMETER_UGRUSERNOTEXIST = "InvalidParameter.UGRUserNotExist"
//  INVALIDPARAMETERVALUE_GROUPNOTEXIST = "InvalidParameterValue.GroupNotExist"
//  INVALIDPARAMETERVALUE_INVALIDGROUPID = "InvalidParameterValue.InvalidGroupId"
//  UNSUPPORTEDOPERATION_DELETESYSTEMGROUPFAIL = "UnsupportedOperation.DeleteSystemGroupFail"
//  UNSUPPORTEDOPERATION_UPDATESYSTEMGROUPFAIL = "UnsupportedOperation.UpdateSystemGroupFail"
func (c *Client) ListWorkspaceGroups(request *ListWorkspaceGroupsRequest) (response *ListWorkspaceGroupsResponse, err error) {
    return c.ListWorkspaceGroupsWithContext(context.Background(), request)
}

// ListWorkspaceGroups
// This API is used to query the list of user groups in a workspace.
//
// error code that may be returned:
//  INVALIDPARAMETER_UGRUSERNOTEXIST = "InvalidParameter.UGRUserNotExist"
//  INVALIDPARAMETERVALUE_GROUPNOTEXIST = "InvalidParameterValue.GroupNotExist"
//  INVALIDPARAMETERVALUE_INVALIDGROUPID = "InvalidParameterValue.InvalidGroupId"
//  UNSUPPORTEDOPERATION_DELETESYSTEMGROUPFAIL = "UnsupportedOperation.DeleteSystemGroupFail"
//  UNSUPPORTEDOPERATION_UPDATESYSTEMGROUPFAIL = "UnsupportedOperation.UpdateSystemGroupFail"
func (c *Client) ListWorkspaceGroupsWithContext(ctx context.Context, request *ListWorkspaceGroupsRequest) (response *ListWorkspaceGroupsResponse, err error) {
    if request == nil {
        request = NewListWorkspaceGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListWorkspaceGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListWorkspaceGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewListWorkspaceGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewListWorkspaceRolesRequest() (request *ListWorkspaceRolesRequest) {
    request = &ListWorkspaceRolesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListWorkspaceRoles")
    
    
    return
}

func NewListWorkspaceRolesResponse() (response *ListWorkspaceRolesResponse) {
    response = &ListWorkspaceRolesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListWorkspaceRoles
// This API is used to query the list of workspace roles.
//
// error code that may be returned:
//  INVALIDPARAMETER_UGRUSERNOTEXIST = "InvalidParameter.UGRUserNotExist"
//  INVALIDPARAMETERVALUE_GROUPNOTEXIST = "InvalidParameterValue.GroupNotExist"
//  INVALIDPARAMETERVALUE_INVALIDGROUPID = "InvalidParameterValue.InvalidGroupId"
//  UNSUPPORTEDOPERATION_DELETESYSTEMGROUPFAIL = "UnsupportedOperation.DeleteSystemGroupFail"
//  UNSUPPORTEDOPERATION_UPDATESYSTEMGROUPFAIL = "UnsupportedOperation.UpdateSystemGroupFail"
func (c *Client) ListWorkspaceRoles(request *ListWorkspaceRolesRequest) (response *ListWorkspaceRolesResponse, err error) {
    return c.ListWorkspaceRolesWithContext(context.Background(), request)
}

// ListWorkspaceRoles
// This API is used to query the list of workspace roles.
//
// error code that may be returned:
//  INVALIDPARAMETER_UGRUSERNOTEXIST = "InvalidParameter.UGRUserNotExist"
//  INVALIDPARAMETERVALUE_GROUPNOTEXIST = "InvalidParameterValue.GroupNotExist"
//  INVALIDPARAMETERVALUE_INVALIDGROUPID = "InvalidParameterValue.InvalidGroupId"
//  UNSUPPORTEDOPERATION_DELETESYSTEMGROUPFAIL = "UnsupportedOperation.DeleteSystemGroupFail"
//  UNSUPPORTEDOPERATION_UPDATESYSTEMGROUPFAIL = "UnsupportedOperation.UpdateSystemGroupFail"
func (c *Client) ListWorkspaceRolesWithContext(ctx context.Context, request *ListWorkspaceRolesRequest) (response *ListWorkspaceRolesResponse, err error) {
    if request == nil {
        request = NewListWorkspaceRolesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListWorkspaceRoles")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListWorkspaceRoles require credential")
    }

    request.SetContext(ctx)
    
    response = NewListWorkspaceRolesResponse()
    err = c.Send(request, response)
    return
}

func NewListWorkspaceUsersRequest() (request *ListWorkspaceUsersRequest) {
    request = &ListWorkspaceUsersRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListWorkspaceUsers")
    
    
    return
}

func NewListWorkspaceUsersResponse() (response *ListWorkspaceUsersResponse) {
    response = &ListWorkspaceUsersResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListWorkspaceUsers
// Queries the list of users in a workspace.
//
// error code that may be returned:
//  INVALIDPARAMETER_UGRUSERNOTEXIST = "InvalidParameter.UGRUserNotExist"
//  INVALIDPARAMETERVALUE_GROUPNOTEXIST = "InvalidParameterValue.GroupNotExist"
//  INVALIDPARAMETERVALUE_INVALIDGROUPID = "InvalidParameterValue.InvalidGroupId"
//  UNSUPPORTEDOPERATION_DELETESYSTEMGROUPFAIL = "UnsupportedOperation.DeleteSystemGroupFail"
//  UNSUPPORTEDOPERATION_UPDATESYSTEMGROUPFAIL = "UnsupportedOperation.UpdateSystemGroupFail"
func (c *Client) ListWorkspaceUsers(request *ListWorkspaceUsersRequest) (response *ListWorkspaceUsersResponse, err error) {
    return c.ListWorkspaceUsersWithContext(context.Background(), request)
}

// ListWorkspaceUsers
// Queries the list of users in a workspace.
//
// error code that may be returned:
//  INVALIDPARAMETER_UGRUSERNOTEXIST = "InvalidParameter.UGRUserNotExist"
//  INVALIDPARAMETERVALUE_GROUPNOTEXIST = "InvalidParameterValue.GroupNotExist"
//  INVALIDPARAMETERVALUE_INVALIDGROUPID = "InvalidParameterValue.InvalidGroupId"
//  UNSUPPORTEDOPERATION_DELETESYSTEMGROUPFAIL = "UnsupportedOperation.DeleteSystemGroupFail"
//  UNSUPPORTEDOPERATION_UPDATESYSTEMGROUPFAIL = "UnsupportedOperation.UpdateSystemGroupFail"
func (c *Client) ListWorkspaceUsersWithContext(ctx context.Context, request *ListWorkspaceUsersRequest) (response *ListWorkspaceUsersResponse, err error) {
    if request == nil {
        request = NewListWorkspaceUsersRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListWorkspaceUsers")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListWorkspaceUsers require credential")
    }

    request.SetContext(ctx)
    
    response = NewListWorkspaceUsersResponse()
    err = c.Send(request, response)
    return
}

func NewListWorkspacesRequest() (request *ListWorkspacesRequest) {
    request = &ListWorkspacesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "ListWorkspaces")
    
    
    return
}

func NewListWorkspacesResponse() (response *ListWorkspacesResponse) {
    response = &ListWorkspacesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ListWorkspaces
// This API is used to query the workspace list. This is a console-level API and can only be called in the central region: for the China site, pass in `ap-guangzhou`; for the international site, pass in `ap-singapore`. Calling this API in other regions will return `UnsupportedRegion`.
//
// error code that may be returned:
//  INVALIDPARAMETER_UGRUSERNOTEXIST = "InvalidParameter.UGRUserNotExist"
//  INVALIDPARAMETERVALUE_GROUPNOTEXIST = "InvalidParameterValue.GroupNotExist"
//  INVALIDPARAMETERVALUE_INVALIDGROUPID = "InvalidParameterValue.InvalidGroupId"
//  UNSUPPORTEDOPERATION_DELETESYSTEMGROUPFAIL = "UnsupportedOperation.DeleteSystemGroupFail"
//  UNSUPPORTEDOPERATION_UPDATESYSTEMGROUPFAIL = "UnsupportedOperation.UpdateSystemGroupFail"
func (c *Client) ListWorkspaces(request *ListWorkspacesRequest) (response *ListWorkspacesResponse, err error) {
    return c.ListWorkspacesWithContext(context.Background(), request)
}

// ListWorkspaces
// This API is used to query the workspace list. This is a console-level API and can only be called in the central region: for the China site, pass in `ap-guangzhou`; for the international site, pass in `ap-singapore`. Calling this API in other regions will return `UnsupportedRegion`.
//
// error code that may be returned:
//  INVALIDPARAMETER_UGRUSERNOTEXIST = "InvalidParameter.UGRUserNotExist"
//  INVALIDPARAMETERVALUE_GROUPNOTEXIST = "InvalidParameterValue.GroupNotExist"
//  INVALIDPARAMETERVALUE_INVALIDGROUPID = "InvalidParameterValue.InvalidGroupId"
//  UNSUPPORTEDOPERATION_DELETESYSTEMGROUPFAIL = "UnsupportedOperation.DeleteSystemGroupFail"
//  UNSUPPORTEDOPERATION_UPDATESYSTEMGROUPFAIL = "UnsupportedOperation.UpdateSystemGroupFail"
func (c *Client) ListWorkspacesWithContext(ctx context.Context, request *ListWorkspacesRequest) (response *ListWorkspacesResponse, err error) {
    if request == nil {
        request = NewListWorkspacesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "ListWorkspaces")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ListWorkspaces require credential")
    }

    request.SetContext(ctx)
    
    response = NewListWorkspacesResponse()
    err = c.Send(request, response)
    return
}

func NewPublishQueryRequest() (request *PublishQueryRequest) {
    request = &PublishQueryRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "PublishQuery")
    
    
    return
}

func NewPublishQueryResponse() (response *PublishQueryResponse) {
    response = &PublishQueryResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// PublishQuery
// This API is used to publish a SQL script.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) PublishQuery(request *PublishQueryRequest) (response *PublishQueryResponse, err error) {
    return c.PublishQueryWithContext(context.Background(), request)
}

// PublishQuery
// This API is used to publish a SQL script.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) PublishQueryWithContext(ctx context.Context, request *PublishQueryRequest) (response *PublishQueryResponse, err error) {
    if request == nil {
        request = NewPublishQueryRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "PublishQuery")
    
    if c.GetCredential() == nil {
        return nil, errors.New("PublishQuery require credential")
    }

    request.SetContext(ctx)
    
    response = NewPublishQueryResponse()
    err = c.Send(request, response)
    return
}

func NewRemoveConsoleUsersRequest() (request *RemoveConsoleUsersRequest) {
    request = &RemoveConsoleUsersRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "RemoveConsoleUsers")
    
    
    return
}

func NewRemoveConsoleUsersResponse() (response *RemoveConsoleUsersResponse) {
    response = &RemoveConsoleUsersResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RemoveConsoleUsers
// <p>This API is used to remove console users in batches (up to 10 at a time; if any precheck fails, the entire request is rejected; during execution, a single failure does not interrupt subsequent deletions, and the final result is determined by SuccessUins/FailItems). This is a console-level API and can only be called in the central region: for the China site, pass in ap-guangzhou; for the international site, pass in ap-singapore. Calling it in other regions returns UnsupportedRegion.</p>
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) RemoveConsoleUsers(request *RemoveConsoleUsersRequest) (response *RemoveConsoleUsersResponse, err error) {
    return c.RemoveConsoleUsersWithContext(context.Background(), request)
}

// RemoveConsoleUsers
// <p>This API is used to remove console users in batches (up to 10 at a time; if any precheck fails, the entire request is rejected; during execution, a single failure does not interrupt subsequent deletions, and the final result is determined by SuccessUins/FailItems). This is a console-level API and can only be called in the central region: for the China site, pass in ap-guangzhou; for the international site, pass in ap-singapore. Calling it in other regions returns UnsupportedRegion.</p>
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) RemoveConsoleUsersWithContext(ctx context.Context, request *RemoveConsoleUsersRequest) (response *RemoveConsoleUsersResponse, err error) {
    if request == nil {
        request = NewRemoveConsoleUsersRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "RemoveConsoleUsers")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RemoveConsoleUsers require credential")
    }

    request.SetContext(ctx)
    
    response = NewRemoveConsoleUsersResponse()
    err = c.Send(request, response)
    return
}

func NewRemoveWorkspaceGroupsRequest() (request *RemoveWorkspaceGroupsRequest) {
    request = &RemoveWorkspaceGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "RemoveWorkspaceGroups")
    
    
    return
}

func NewRemoveWorkspaceGroupsResponse() (response *RemoveWorkspaceGroupsResponse) {
    response = &RemoveWorkspaceGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RemoveWorkspaceGroups
// Remove a user group from a workspace.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) RemoveWorkspaceGroups(request *RemoveWorkspaceGroupsRequest) (response *RemoveWorkspaceGroupsResponse, err error) {
    return c.RemoveWorkspaceGroupsWithContext(context.Background(), request)
}

// RemoveWorkspaceGroups
// Remove a user group from a workspace.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) RemoveWorkspaceGroupsWithContext(ctx context.Context, request *RemoveWorkspaceGroupsRequest) (response *RemoveWorkspaceGroupsResponse, err error) {
    if request == nil {
        request = NewRemoveWorkspaceGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "RemoveWorkspaceGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RemoveWorkspaceGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewRemoveWorkspaceGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewRemoveWorkspaceUsersRequest() (request *RemoveWorkspaceUsersRequest) {
    request = &RemoveWorkspaceUsersRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "RemoveWorkspaceUsers")
    
    
    return
}

func NewRemoveWorkspaceUsersResponse() (response *RemoveWorkspaceUsersResponse) {
    response = &RemoveWorkspaceUsersResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RemoveWorkspaceUsers
// <p>This API is used to remove workspace users in batches (up to 10 at a time). The failure of a single UIN does not affect the removal of other UINs. The success or failure is determined by SuccessUins/FailItems.</p>
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) RemoveWorkspaceUsers(request *RemoveWorkspaceUsersRequest) (response *RemoveWorkspaceUsersResponse, err error) {
    return c.RemoveWorkspaceUsersWithContext(context.Background(), request)
}

// RemoveWorkspaceUsers
// <p>This API is used to remove workspace users in batches (up to 10 at a time). The failure of a single UIN does not affect the removal of other UINs. The success or failure is determined by SuccessUins/FailItems.</p>
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) RemoveWorkspaceUsersWithContext(ctx context.Context, request *RemoveWorkspaceUsersRequest) (response *RemoveWorkspaceUsersResponse, err error) {
    if request == nil {
        request = NewRemoveWorkspaceUsersRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "RemoveWorkspaceUsers")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RemoveWorkspaceUsers require credential")
    }

    request.SetContext(ctx)
    
    response = NewRemoveWorkspaceUsersResponse()
    err = c.Send(request, response)
    return
}

func NewRerunWorkflowRunRequest() (request *RerunWorkflowRunRequest) {
    request = &RerunWorkflowRunRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "RerunWorkflowRun")
    
    
    return
}

func NewRerunWorkflowRunResponse() (response *RerunWorkflowRunResponse) {
    response = &RerunWorkflowRunResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RerunWorkflowRun
// Rerun a workflow
//
// error code that may be returned:
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_RERUNWORKFLOWFAIL = "FailedOperation.RerunWorkflowFail"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER_INVALIDPARAMSERROR = "InvalidParameter.InvalidParamsError"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_PARAMNULLERROR = "InvalidParameterValue.ParamNullError"
//  RESOURCENOTFOUND_WORKFLOWEXECUTIONNOTEXIST = "ResourceNotFound.WorkflowExecutionNotExist"
//  RESOURCENOTFOUND_WORKFLOWNOTEXIST = "ResourceNotFound.WorkflowNotExist"
//  RESOURCENOTFOUND_WORKFLOWTASKNOTEXIST = "ResourceNotFound.WorkflowTaskNotExist"
func (c *Client) RerunWorkflowRun(request *RerunWorkflowRunRequest) (response *RerunWorkflowRunResponse, err error) {
    return c.RerunWorkflowRunWithContext(context.Background(), request)
}

// RerunWorkflowRun
// Rerun a workflow
//
// error code that may be returned:
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_RERUNWORKFLOWFAIL = "FailedOperation.RerunWorkflowFail"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER_INVALIDPARAMSERROR = "InvalidParameter.InvalidParamsError"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_PARAMNULLERROR = "InvalidParameterValue.ParamNullError"
//  RESOURCENOTFOUND_WORKFLOWEXECUTIONNOTEXIST = "ResourceNotFound.WorkflowExecutionNotExist"
//  RESOURCENOTFOUND_WORKFLOWNOTEXIST = "ResourceNotFound.WorkflowNotExist"
//  RESOURCENOTFOUND_WORKFLOWTASKNOTEXIST = "ResourceNotFound.WorkflowTaskNotExist"
func (c *Client) RerunWorkflowRunWithContext(ctx context.Context, request *RerunWorkflowRunRequest) (response *RerunWorkflowRunResponse, err error) {
    if request == nil {
        request = NewRerunWorkflowRunRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "RerunWorkflowRun")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RerunWorkflowRun require credential")
    }

    request.SetContext(ctx)
    
    response = NewRerunWorkflowRunResponse()
    err = c.Send(request, response)
    return
}

func NewRevokeEntityPermissionRequest() (request *RevokeEntityPermissionRequest) {
    request = &RevokeEntityPermissionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "RevokeEntityPermission")
    
    
    return
}

func NewRevokeEntityPermissionResponse() (response *RevokeEntityPermissionResponse) {
    response = &RevokeEntityPermissionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RevokeEntityPermission
// This API is used to revoke entity operation permissions in batches.
//
// error code that may be returned:
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_RERUNWORKFLOWFAIL = "FailedOperation.RerunWorkflowFail"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER_INVALIDPARAMSERROR = "InvalidParameter.InvalidParamsError"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_PARAMNULLERROR = "InvalidParameterValue.ParamNullError"
//  RESOURCENOTFOUND_WORKFLOWEXECUTIONNOTEXIST = "ResourceNotFound.WorkflowExecutionNotExist"
//  RESOURCENOTFOUND_WORKFLOWNOTEXIST = "ResourceNotFound.WorkflowNotExist"
//  RESOURCENOTFOUND_WORKFLOWTASKNOTEXIST = "ResourceNotFound.WorkflowTaskNotExist"
func (c *Client) RevokeEntityPermission(request *RevokeEntityPermissionRequest) (response *RevokeEntityPermissionResponse, err error) {
    return c.RevokeEntityPermissionWithContext(context.Background(), request)
}

// RevokeEntityPermission
// This API is used to revoke entity operation permissions in batches.
//
// error code that may be returned:
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_RERUNWORKFLOWFAIL = "FailedOperation.RerunWorkflowFail"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETER_INVALIDPARAMSERROR = "InvalidParameter.InvalidParamsError"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_PARAMNULLERROR = "InvalidParameterValue.ParamNullError"
//  RESOURCENOTFOUND_WORKFLOWEXECUTIONNOTEXIST = "ResourceNotFound.WorkflowExecutionNotExist"
//  RESOURCENOTFOUND_WORKFLOWNOTEXIST = "ResourceNotFound.WorkflowNotExist"
//  RESOURCENOTFOUND_WORKFLOWTASKNOTEXIST = "ResourceNotFound.WorkflowTaskNotExist"
func (c *Client) RevokeEntityPermissionWithContext(ctx context.Context, request *RevokeEntityPermissionRequest) (response *RevokeEntityPermissionResponse, err error) {
    if request == nil {
        request = NewRevokeEntityPermissionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "RevokeEntityPermission")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RevokeEntityPermission require credential")
    }

    request.SetContext(ctx)
    
    response = NewRevokeEntityPermissionResponse()
    err = c.Send(request, response)
    return
}

func NewRunWorkflowRequest() (request *RunWorkflowRequest) {
    request = &RunWorkflowRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "RunWorkflow")
    
    
    return
}

func NewRunWorkflowResponse() (response *RunWorkflowResponse) {
    response = &RunWorkflowResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RunWorkflow
// Runs the workflow
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_RUNWORKFLOWFAIL = "FailedOperation.RunWorkflowFail"
//  FAILEDOPERATION_RUNWORKFLOWFAILEXECUTIONIDEMPTY = "FailedOperation.RunWorkflowFailExecutionIdEmpty"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETER = "InvalidParameterValue.InvalidParameter"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_PARAMNULLERROR = "InvalidParameterValue.ParamNullError"
//  INVALIDPARAMETERVALUE_SCHEDULEDTIMECONFIGPREVIEWOVERFLOW = "InvalidParameterValue.ScheduledTimeConfigPreviewOverflow"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_WORKFLOWNOTEXIST = "ResourceNotFound.WorkflowNotExist"
//  RESOURCENOTFOUND_WORKFLOWTASKNOTEXIST = "ResourceNotFound.WorkflowTaskNotExist"
func (c *Client) RunWorkflow(request *RunWorkflowRequest) (response *RunWorkflowResponse, err error) {
    return c.RunWorkflowWithContext(context.Background(), request)
}

// RunWorkflow
// Runs the workflow
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_RUNWORKFLOWFAIL = "FailedOperation.RunWorkflowFail"
//  FAILEDOPERATION_RUNWORKFLOWFAILEXECUTIONIDEMPTY = "FailedOperation.RunWorkflowFailExecutionIdEmpty"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INTERNALERROR = "InternalError"
//  INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"
//  INVALIDPARAMETERVALUE_INVALIDPARAMETER = "InvalidParameterValue.InvalidParameter"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_PARAMNULLERROR = "InvalidParameterValue.ParamNullError"
//  INVALIDPARAMETERVALUE_SCHEDULEDTIMECONFIGPREVIEWOVERFLOW = "InvalidParameterValue.ScheduledTimeConfigPreviewOverflow"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND_WORKFLOWNOTEXIST = "ResourceNotFound.WorkflowNotExist"
//  RESOURCENOTFOUND_WORKFLOWTASKNOTEXIST = "ResourceNotFound.WorkflowTaskNotExist"
func (c *Client) RunWorkflowWithContext(ctx context.Context, request *RunWorkflowRequest) (response *RunWorkflowResponse, err error) {
    if request == nil {
        request = NewRunWorkflowRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "RunWorkflow")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RunWorkflow require credential")
    }

    request.SetContext(ctx)
    
    response = NewRunWorkflowResponse()
    err = c.Send(request, response)
    return
}

func NewSearchAssetRequest() (request *SearchAssetRequest) {
    request = &SearchAssetRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "SearchAsset")
    
    
    return
}

func NewSearchAssetResponse() (response *SearchAssetResponse) {
    response = &SearchAssetResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// SearchAsset
// This API is used to perform unified asset search.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) SearchAsset(request *SearchAssetRequest) (response *SearchAssetResponse, err error) {
    return c.SearchAssetWithContext(context.Background(), request)
}

// SearchAsset
// This API is used to perform unified asset search.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
func (c *Client) SearchAssetWithContext(ctx context.Context, request *SearchAssetRequest) (response *SearchAssetResponse, err error) {
    if request == nil {
        request = NewSearchAssetRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "SearchAsset")
    
    if c.GetCredential() == nil {
        return nil, errors.New("SearchAsset require credential")
    }

    request.SetContext(ctx)
    
    response = NewSearchAssetResponse()
    err = c.Send(request, response)
    return
}

func NewStartComputeRequest() (request *StartComputeRequest) {
    request = &StartComputeRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "StartCompute")
    
    
    return
}

func NewStartComputeResponse() (response *StartComputeResponse) {
    response = &StartComputeResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// StartCompute
// This API is used to start a compute resource.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) StartCompute(request *StartComputeRequest) (response *StartComputeResponse, err error) {
    return c.StartComputeWithContext(context.Background(), request)
}

// StartCompute
// This API is used to start a compute resource.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) StartComputeWithContext(ctx context.Context, request *StartComputeRequest) (response *StartComputeResponse, err error) {
    if request == nil {
        request = NewStartComputeRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "StartCompute")
    
    if c.GetCredential() == nil {
        return nil, errors.New("StartCompute require credential")
    }

    request.SetContext(ctx)
    
    response = NewStartComputeResponse()
    err = c.Send(request, response)
    return
}

func NewStopComputeRequest() (request *StopComputeRequest) {
    request = &StopComputeRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "StopCompute")
    
    
    return
}

func NewStopComputeResponse() (response *StopComputeResponse) {
    response = &StopComputeResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// StopCompute
// This API is used to stop a compute resource.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) StopCompute(request *StopComputeRequest) (response *StopComputeResponse, err error) {
    return c.StopComputeWithContext(context.Background(), request)
}

// StopCompute
// This API is used to stop a compute resource.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) StopComputeWithContext(ctx context.Context, request *StopComputeRequest) (response *StopComputeResponse, err error) {
    if request == nil {
        request = NewStopComputeRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "StopCompute")
    
    if c.GetCredential() == nil {
        return nil, errors.New("StopCompute require credential")
    }

    request.SetContext(ctx)
    
    response = NewStopComputeResponse()
    err = c.Send(request, response)
    return
}

func NewUnbindWorkflowBundleRequest() (request *UnbindWorkflowBundleRequest) {
    request = &UnbindWorkflowBundleRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UnbindWorkflowBundle")
    
    
    return
}

func NewUnbindWorkflowBundleResponse() (response *UnbindWorkflowBundleResponse) {
    response = &UnbindWorkflowBundleResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UnbindWorkflowBundle
// Unbind workflow Bundle info
//
// Description: This interface is semantically equivalent to Detach in the standard verb list. The name Unbind is retained for compatibility with existing product forms.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) UnbindWorkflowBundle(request *UnbindWorkflowBundleRequest) (response *UnbindWorkflowBundleResponse, err error) {
    return c.UnbindWorkflowBundleWithContext(context.Background(), request)
}

// UnbindWorkflowBundle
// Unbind workflow Bundle info
//
// Description: This interface is semantically equivalent to Detach in the standard verb list. The name Unbind is retained for compatibility with existing product forms.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) UnbindWorkflowBundleWithContext(ctx context.Context, request *UnbindWorkflowBundleRequest) (response *UnbindWorkflowBundleResponse, err error) {
    if request == nil {
        request = NewUnbindWorkflowBundleRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UnbindWorkflowBundle")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UnbindWorkflowBundle require credential")
    }

    request.SetContext(ctx)
    
    response = NewUnbindWorkflowBundleResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateAnalysisSpaceRequest() (request *UpdateAnalysisSpaceRequest) {
    request = &UpdateAnalysisSpaceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateAnalysisSpace")
    
    
    return
}

func NewUpdateAnalysisSpaceResponse() (response *UpdateAnalysisSpaceResponse) {
    response = &UpdateAnalysisSpaceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateAnalysisSpace
// This API is used to update the basic information of an analysis space, including its name, description, and sample questions. If Name and Description are not passed in, they remain unchanged. ExampleQuestions is a required field and overwrites the existing value. To update resource binding, call UpdateAnalysisSpaceResources.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) UpdateAnalysisSpace(request *UpdateAnalysisSpaceRequest) (response *UpdateAnalysisSpaceResponse, err error) {
    return c.UpdateAnalysisSpaceWithContext(context.Background(), request)
}

// UpdateAnalysisSpace
// This API is used to update the basic information of an analysis space, including its name, description, and sample questions. If Name and Description are not passed in, they remain unchanged. ExampleQuestions is a required field and overwrites the existing value. To update resource binding, call UpdateAnalysisSpaceResources.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) UpdateAnalysisSpaceWithContext(ctx context.Context, request *UpdateAnalysisSpaceRequest) (response *UpdateAnalysisSpaceResponse, err error) {
    if request == nil {
        request = NewUpdateAnalysisSpaceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateAnalysisSpace")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateAnalysisSpace require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateAnalysisSpaceResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateCatalogRequest() (request *UpdateCatalogRequest) {
    request = &UpdateCatalogRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateCatalog")
    
    
    return
}

func NewUpdateCatalogResponse() (response *UpdateCatalogResponse) {
    response = &UpdateCatalogResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateCatalog
// This API is used to modify data catalog information.
//
// Use case: Modify the comment of a data catalog. Pass the `NewComment` field as needed.
//
// Prerequisite: The data catalog must exist.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) UpdateCatalog(request *UpdateCatalogRequest) (response *UpdateCatalogResponse, err error) {
    return c.UpdateCatalogWithContext(context.Background(), request)
}

// UpdateCatalog
// This API is used to modify data catalog information.
//
// Use case: Modify the comment of a data catalog. Pass the `NewComment` field as needed.
//
// Prerequisite: The data catalog must exist.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) UpdateCatalogWithContext(ctx context.Context, request *UpdateCatalogRequest) (response *UpdateCatalogResponse, err error) {
    if request == nil {
        request = NewUpdateCatalogRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateCatalog")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateCatalog require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateCatalogResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateConsoleGroupRequest() (request *UpdateConsoleGroupRequest) {
    request = &UpdateConsoleGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateConsoleGroup")
    
    
    return
}

func NewUpdateConsoleGroupResponse() (response *UpdateConsoleGroupResponse) {
    response = &UpdateConsoleGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateConsoleGroup
// This API is used to modify a console user group. This is a console-level API and can only be called in the central region: for the China site, pass in ap-guangzhou; for the international site, pass in ap-singapore. If it is called in other regions, UnsupportedRegion will be returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) UpdateConsoleGroup(request *UpdateConsoleGroupRequest) (response *UpdateConsoleGroupResponse, err error) {
    return c.UpdateConsoleGroupWithContext(context.Background(), request)
}

// UpdateConsoleGroup
// This API is used to modify a console user group. This is a console-level API and can only be called in the central region: for the China site, pass in ap-guangzhou; for the international site, pass in ap-singapore. If it is called in other regions, UnsupportedRegion will be returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) UpdateConsoleGroupWithContext(ctx context.Context, request *UpdateConsoleGroupRequest) (response *UpdateConsoleGroupResponse, err error) {
    if request == nil {
        request = NewUpdateConsoleGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateConsoleGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateConsoleGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateConsoleGroupResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateConsoleUsersRequest() (request *UpdateConsoleUsersRequest) {
    request = &UpdateConsoleUsersRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateConsoleUsers")
    
    
    return
}

func NewUpdateConsoleUsersResponse() (response *UpdateConsoleUsersResponse) {
    response = &UpdateConsoleUsersResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateConsoleUsers
// This API is used to modify a console user role. This is a console-level API and can only be called in the central region: for the China site, pass in ap-guangzhou; for the international site, pass in ap-singapore. If it is called in other regions, UnsupportedRegion will be returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) UpdateConsoleUsers(request *UpdateConsoleUsersRequest) (response *UpdateConsoleUsersResponse, err error) {
    return c.UpdateConsoleUsersWithContext(context.Background(), request)
}

// UpdateConsoleUsers
// This API is used to modify a console user role. This is a console-level API and can only be called in the central region: for the China site, pass in ap-guangzhou; for the international site, pass in ap-singapore. If it is called in other regions, UnsupportedRegion will be returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) UpdateConsoleUsersWithContext(ctx context.Context, request *UpdateConsoleUsersRequest) (response *UpdateConsoleUsersResponse, err error) {
    if request == nil {
        request = NewUpdateConsoleUsersRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateConsoleUsers")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateConsoleUsers require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateConsoleUsersResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateEntityPermissionRequest() (request *UpdateEntityPermissionRequest) {
    request = &UpdateEntityPermissionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateEntityPermission")
    
    
    return
}

func NewUpdateEntityPermissionResponse() (response *UpdateEntityPermissionResponse) {
    response = &UpdateEntityPermissionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateEntityPermission
// This API is used to update entity operation permissions in batches.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) UpdateEntityPermission(request *UpdateEntityPermissionRequest) (response *UpdateEntityPermissionResponse, err error) {
    return c.UpdateEntityPermissionWithContext(context.Background(), request)
}

// UpdateEntityPermission
// This API is used to update entity operation permissions in batches.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) UpdateEntityPermissionWithContext(ctx context.Context, request *UpdateEntityPermissionRequest) (response *UpdateEntityPermissionResponse, err error) {
    if request == nil {
        request = NewUpdateEntityPermissionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateEntityPermission")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateEntityPermission require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateEntityPermissionResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateFileRequest() (request *UpdateFileRequest) {
    request = &UpdateFileRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateFile")
    
    
    return
}

func NewUpdateFileResponse() (response *UpdateFileResponse) {
    response = &UpdateFileResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateFile
// Update file contents and running configuration (computational resource, default catalog/schema, parameters), and return the file metadata after the update.
//
// 
//
// **Prerequisite**
//
// 1. The file corresponding to FileId must exist and be in active status;
//
// 2. The caller has write permission on the file;
//
// 3. To update only the configuration, do not pass in Storage. To update only the content, do not pass in FileConfig.
//
// 4. If FileConfig.ResourceId is not empty, the match between the resource type and file type will be validated.
//
// 
//
// **Error codes (Module: `Studio`)**
//
// 
//
// | Error Code (Code) | InnerCode | Description | Handling Suggestions |
//
// | --- | --- | --- | --- |
//
// | `MissingParameter.WorkspaceId` | 1030001 | lack of WorkspaceId | Please input WorkspaceId |
//
// | `MissingParameter.FileId` | 1030003 | lack of FileId | Please import FileId |
//
// | `InvalidParameterValue.FileType` | 1030102 | FileType value not supported | FileType takes FILE/NOTEBOOK_FILE/SQL_FILE |
//
// | `InvalidParameterValue.ResourceId` | 1030104 | Compute resource type and file type mismatch | Select a computational resource for Python/Notebook and a data analysis resource for SQL |
//
// | `ResourceNotFound.FileNotFound` | 1030203 | File does not exist or has been deleted | confirm the FileId or call GetFile to check the file status |
//
// | `UnauthorizedOperation.FileWriteDenied` | 1030302 | No write permission for this file | Contact the file owner or space admin for authorization |
//
// | `FailedOperation.FileStorageUpdateFailed` | 1030401 | Failed to write file content to storage | Try again later. If the failure persists, contact support with the RequestId. |
//
// | `InternalError` | 1030900 | Internal service error | Please carry the RequestId and contact support |
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) UpdateFile(request *UpdateFileRequest) (response *UpdateFileResponse, err error) {
    return c.UpdateFileWithContext(context.Background(), request)
}

// UpdateFile
// Update file contents and running configuration (computational resource, default catalog/schema, parameters), and return the file metadata after the update.
//
// 
//
// **Prerequisite**
//
// 1. The file corresponding to FileId must exist and be in active status;
//
// 2. The caller has write permission on the file;
//
// 3. To update only the configuration, do not pass in Storage. To update only the content, do not pass in FileConfig.
//
// 4. If FileConfig.ResourceId is not empty, the match between the resource type and file type will be validated.
//
// 
//
// **Error codes (Module: `Studio`)**
//
// 
//
// | Error Code (Code) | InnerCode | Description | Handling Suggestions |
//
// | --- | --- | --- | --- |
//
// | `MissingParameter.WorkspaceId` | 1030001 | lack of WorkspaceId | Please input WorkspaceId |
//
// | `MissingParameter.FileId` | 1030003 | lack of FileId | Please import FileId |
//
// | `InvalidParameterValue.FileType` | 1030102 | FileType value not supported | FileType takes FILE/NOTEBOOK_FILE/SQL_FILE |
//
// | `InvalidParameterValue.ResourceId` | 1030104 | Compute resource type and file type mismatch | Select a computational resource for Python/Notebook and a data analysis resource for SQL |
//
// | `ResourceNotFound.FileNotFound` | 1030203 | File does not exist or has been deleted | confirm the FileId or call GetFile to check the file status |
//
// | `UnauthorizedOperation.FileWriteDenied` | 1030302 | No write permission for this file | Contact the file owner or space admin for authorization |
//
// | `FailedOperation.FileStorageUpdateFailed` | 1030401 | Failed to write file content to storage | Try again later. If the failure persists, contact support with the RequestId. |
//
// | `InternalError` | 1030900 | Internal service error | Please carry the RequestId and contact support |
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) UpdateFileWithContext(ctx context.Context, request *UpdateFileRequest) (response *UpdateFileResponse, err error) {
    if request == nil {
        request = NewUpdateFileRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateFile")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateFile require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateFileResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateFolderRequest() (request *UpdateFolderRequest) {
    request = &UpdateFolderRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateFolder")
    
    
    return
}

func NewUpdateFolderResponse() (response *UpdateFolderResponse) {
    response = &UpdateFolderResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateFolder
// Update folder (supports rename and move)
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) UpdateFolder(request *UpdateFolderRequest) (response *UpdateFolderResponse, err error) {
    return c.UpdateFolderWithContext(context.Background(), request)
}

// UpdateFolder
// Update folder (supports rename and move)
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_PARAMBLANKERROR = "InvalidParameterValue.ParamBlankError"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
func (c *Client) UpdateFolderWithContext(ctx context.Context, request *UpdateFolderRequest) (response *UpdateFolderResponse, err error) {
    if request == nil {
        request = NewUpdateFolderRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateFolder")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateFolder require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateFolderResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateLocationRequest() (request *UpdateLocationRequest) {
    request = &UpdateLocationRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateLocation")
    
    
    return
}

func NewUpdateLocationResponse() (response *UpdateLocationResponse) {
    response = &UpdateLocationResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateLocation
// Modify the storage location
//
// Use case: Modify the name, description, or attribute information of a storage location
//
// Prerequisite: The storage location name must exist
//
// Error code: MetaLakeNotFound - The storage location does not exist.
//
// error code that may be returned:
//  RESOURCEINUSE_LOCATIONALREADYEXISTS = "ResourceInUse.LocationAlreadyExists"
func (c *Client) UpdateLocation(request *UpdateLocationRequest) (response *UpdateLocationResponse, err error) {
    return c.UpdateLocationWithContext(context.Background(), request)
}

// UpdateLocation
// Modify the storage location
//
// Use case: Modify the name, description, or attribute information of a storage location
//
// Prerequisite: The storage location name must exist
//
// Error code: MetaLakeNotFound - The storage location does not exist.
//
// error code that may be returned:
//  RESOURCEINUSE_LOCATIONALREADYEXISTS = "ResourceInUse.LocationAlreadyExists"
func (c *Client) UpdateLocationWithContext(ctx context.Context, request *UpdateLocationRequest) (response *UpdateLocationResponse, err error) {
    if request == nil {
        request = NewUpdateLocationRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateLocation")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateLocation require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateLocationResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateModelVersionRequest() (request *UpdateModelVersionRequest) {
    request = &UpdateModelVersionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateModelVersion")
    
    
    return
}

func NewUpdateModelVersionResponse() (response *UpdateModelVersionResponse) {
    response = &UpdateModelVersionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateModelVersion
// This API is used to modify model version information.
//
// Use case: Modify the alias or comment of a model version. Pass the corresponding fields as needed.
//
// Prerequisite: The model version must exist.
//
// error code that may be returned:
//  RESOURCEINUSE_LOCATIONALREADYEXISTS = "ResourceInUse.LocationAlreadyExists"
func (c *Client) UpdateModelVersion(request *UpdateModelVersionRequest) (response *UpdateModelVersionResponse, err error) {
    return c.UpdateModelVersionWithContext(context.Background(), request)
}

// UpdateModelVersion
// This API is used to modify model version information.
//
// Use case: Modify the alias or comment of a model version. Pass the corresponding fields as needed.
//
// Prerequisite: The model version must exist.
//
// error code that may be returned:
//  RESOURCEINUSE_LOCATIONALREADYEXISTS = "ResourceInUse.LocationAlreadyExists"
func (c *Client) UpdateModelVersionWithContext(ctx context.Context, request *UpdateModelVersionRequest) (response *UpdateModelVersionResponse, err error) {
    if request == nil {
        request = NewUpdateModelVersionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateModelVersion")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateModelVersion require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateModelVersionResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateQueryRequest() (request *UpdateQueryRequest) {
    request = &UpdateQueryRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateQuery")
    
    
    return
}

func NewUpdateQueryResponse() (response *UpdateQueryResponse) {
    response = &UpdateQueryResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateQuery
// This API is used to update a SQL script.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) UpdateQuery(request *UpdateQueryRequest) (response *UpdateQueryResponse, err error) {
    return c.UpdateQueryWithContext(context.Background(), request)
}

// UpdateQuery
// This API is used to update a SQL script.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) UpdateQueryWithContext(ctx context.Context, request *UpdateQueryRequest) (response *UpdateQueryResponse, err error) {
    if request == nil {
        request = NewUpdateQueryRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateQuery")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateQuery require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateQueryResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateScheduledTaskRequest() (request *UpdateScheduledTaskRequest) {
    request = &UpdateScheduledTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateScheduledTask")
    
    
    return
}

func NewUpdateScheduledTaskResponse() (response *UpdateScheduledTaskResponse) {
    response = &UpdateScheduledTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateScheduledTask
// This API is used to update a scheduled task (PATCH semantics; only fields that need to be updated are passed in). If SkillIds/ModelId changes, the sandbox Runtime is rebuilt at the next execution. If MCPIds changes, only the prompt soft guidance is refreshed, and the Runtime is not rebuilt. For tri-state fields (SkillIds and MCPIds): if not passed in, the original values are retained; if an empty string is passed in, the values are cleared; if a non-empty value is passed in, the values are overwritten.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) UpdateScheduledTask(request *UpdateScheduledTaskRequest) (response *UpdateScheduledTaskResponse, err error) {
    return c.UpdateScheduledTaskWithContext(context.Background(), request)
}

// UpdateScheduledTask
// This API is used to update a scheduled task (PATCH semantics; only fields that need to be updated are passed in). If SkillIds/ModelId changes, the sandbox Runtime is rebuilt at the next execution. If MCPIds changes, only the prompt soft guidance is refreshed, and the Runtime is not rebuilt. For tri-state fields (SkillIds and MCPIds): if not passed in, the original values are retained; if an empty string is passed in, the values are cleared; if a non-empty value is passed in, the values are overwritten.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) UpdateScheduledTaskWithContext(ctx context.Context, request *UpdateScheduledTaskRequest) (response *UpdateScheduledTaskResponse, err error) {
    if request == nil {
        request = NewUpdateScheduledTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateScheduledTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateScheduledTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateScheduledTaskResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateSchemaRequest() (request *UpdateSchemaRequest) {
    request = &UpdateSchemaRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateSchema")
    
    
    return
}

func NewUpdateSchemaResponse() (response *UpdateSchemaResponse) {
    response = &UpdateSchemaResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateSchema
// This API is used to modify schema information.
//
// Use case: This API is used to modify the comment of a schema. Pass in the NewComment field as needed.
//
// Prerequisite: The schema must exist.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) UpdateSchema(request *UpdateSchemaRequest) (response *UpdateSchemaResponse, err error) {
    return c.UpdateSchemaWithContext(context.Background(), request)
}

// UpdateSchema
// This API is used to modify schema information.
//
// Use case: This API is used to modify the comment of a schema. Pass in the NewComment field as needed.
//
// Prerequisite: The schema must exist.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) UpdateSchemaWithContext(ctx context.Context, request *UpdateSchemaRequest) (response *UpdateSchemaResponse, err error) {
    if request == nil {
        request = NewUpdateSchemaRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateSchema")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateSchema require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateSchemaResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateTableRequest() (request *UpdateTableRequest) {
    request = &UpdateTableRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateTable")
    
    
    return
}

func NewUpdateTableResponse() (response *UpdateTableResponse) {
    response = &UpdateTableResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateTable
// This API is used to modify table information.
//
// Use case: Modify the name or comment of a table by passing in the NewName/NewComment fields as needed.
//
// Prerequisite: The table must exist.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) UpdateTable(request *UpdateTableRequest) (response *UpdateTableResponse, err error) {
    return c.UpdateTableWithContext(context.Background(), request)
}

// UpdateTable
// This API is used to modify table information.
//
// Use case: Modify the name or comment of a table by passing in the NewName/NewComment fields as needed.
//
// Prerequisite: The table must exist.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) UpdateTableWithContext(ctx context.Context, request *UpdateTableRequest) (response *UpdateTableResponse, err error) {
    if request == nil {
        request = NewUpdateTableRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateTable")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateTable require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateTableResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateTableColumnRequest() (request *UpdateTableColumnRequest) {
    request = &UpdateTableColumnRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateTableColumn")
    
    
    return
}

func NewUpdateTableColumnResponse() (response *UpdateTableColumnResponse) {
    response = &UpdateTableColumnResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateTableColumn
// This API is used to modify the description of a table field.
//
// Use case: Modify the comments of one or more fields in a table.
//
// Prerequisites: The user must have write permission on the target table. The field names must exist in the target table.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) UpdateTableColumn(request *UpdateTableColumnRequest) (response *UpdateTableColumnResponse, err error) {
    return c.UpdateTableColumnWithContext(context.Background(), request)
}

// UpdateTableColumn
// This API is used to modify the description of a table field.
//
// Use case: Modify the comments of one or more fields in a table.
//
// Prerequisites: The user must have write permission on the target table. The field names must exist in the target table.
//
// error code that may be returned:
//  INTERNALERROR_BIZEXCEPTION = "InternalError.BizException"
//  INTERNALERROR_FAILEDOPERATION = "InternalError.FailedOperation"
//  INTERNALERROR_INVALIDPARAMETER = "InternalError.InvalidParameter"
//  INTERNALERROR_PERMISSIONDENIED = "InternalError.PermissionDenied"
//  INTERNALERROR_RESOURCENOTFOUND = "InternalError.ResourceNotFound"
func (c *Client) UpdateTableColumnWithContext(ctx context.Context, request *UpdateTableColumnRequest) (response *UpdateTableColumnResponse, err error) {
    if request == nil {
        request = NewUpdateTableColumnRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateTableColumn")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateTableColumn require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateTableColumnResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateTagsRequest() (request *UpdateTagsRequest) {
    request = &UpdateTagsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateTags")
    
    
    return
}

func NewUpdateTagsResponse() (response *UpdateTagsResponse) {
    response = &UpdateTagsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateTags
// This API is used to modify the basic information and values of a tag.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_LABELNOTFOUND = "ResourceNotFound.LabelNotFound"
func (c *Client) UpdateTags(request *UpdateTagsRequest) (response *UpdateTagsResponse, err error) {
    return c.UpdateTagsWithContext(context.Background(), request)
}

// UpdateTags
// This API is used to modify the basic information and values of a tag.
//
// error code that may be returned:
//  INVALIDPARAMETER_INVALIDPARAMETER = "InvalidParameter.InvalidParameter"
//  RESOURCENOTFOUND_LABELNOTFOUND = "ResourceNotFound.LabelNotFound"
func (c *Client) UpdateTagsWithContext(ctx context.Context, request *UpdateTagsRequest) (response *UpdateTagsResponse, err error) {
    if request == nil {
        request = NewUpdateTagsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateTags")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateTags require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateTagsResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateWorkflowRequest() (request *UpdateWorkflowRequest) {
    request = &UpdateWorkflowRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateWorkflow")
    
    
    return
}

func NewUpdateWorkflowResponse() (response *UpdateWorkflowResponse) {
    response = &UpdateWorkflowResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateWorkflow
// Updating a Workflow
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_LABELCOUNTLIMIT = "FailedOperation.LabelCountLimit"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWCREATELOCKACQUIREFAILED = "FailedOperation.WorkflowCreateLockAcquireFailed"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DUPLICATETASKNAMEERROR = "InvalidParameterValue.DuplicateTaskNameError"
//  INVALIDPARAMETERVALUE_FIELDTOREMOVEPATHINVALID = "InvalidParameterValue.FieldToRemovePathInvalid"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYELEMENTCOUNTLIMIT = "InvalidParameterValue.LoopDataArrayElementCountLimit"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYJSONINVALID = "InvalidParameterValue.LoopDataArrayJsonInvalid"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYNOTJSONARRAY = "InvalidParameterValue.LoopDataArrayNotJsonArray"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYNOTJSONARRAYLITERAL = "InvalidParameterValue.LoopDataArrayNotJsonArrayLiteral"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVALUEBLANK = "InvalidParameterValue.LoopDataArrayValueBlank"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVALUELENGTHLIMIT = "InvalidParameterValue.LoopDataArrayValueLengthLimit"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVARIABLEEXPRESSIONINVALID = "InvalidParameterValue.LoopDataArrayVariableExpressionInvalid"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_TASKGPUCOMPUTETYPEREQUIREDERROR = "InvalidParameterValue.TaskGpuComputeTypeRequiredError"
//  INVALIDPARAMETERVALUE_TASKHOOKSOURCEINVALID = "InvalidParameterValue.TaskHookSourceInvalid"
//  INVALIDPARAMETERVALUE_TASKHOOKVALIDATIONFAILED = "InvalidParameterValue.TaskHookValidationFailed"
//  INVALIDPARAMETERVALUE_TASKNAMECONTAINSILLEGALCHARACTERSERROR = "InvalidParameterValue.TaskNameContainsIllegalCharactersError"
//  INVALIDPARAMETERVALUE_TASKNAMEEXCEEDSLIMITERROR = "InvalidParameterValue.TaskNameExceedsLimitError"
//  INVALIDPARAMETERVALUE_TASKTYPENOTSUPPORTRESOURCEGROUP = "InvalidParameterValue.TaskTypeNotSupportResourceGroup"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYERROR = "InvalidParameterValue.TaskTypePropertyKeyError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYVALUEREQUESTREQUIREDERROR = "InvalidParameterValue.TaskTypePropertyKeyValueRequestRequiredError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYMUTUALLYEXCLUSIVEERROR = "InvalidParameterValue.TaskTypePropertyMutuallyExclusiveError"
//  INVALIDPARAMETERVALUE_WORKFLOWCRONEXPRESSIONERROR = "InvalidParameterValue.WorkflowCronExpressionError"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEEXISTS = "InvalidParameterValue.WorkflowNameExists"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEINVALID = "InvalidParameterValue.WorkflowNameInvalid"
//  INVALIDPARAMETERVALUE_WORKFLOWSTARTTIMEAFTERENDTIMEERROR = "InvalidParameterValue.WorkflowStartTimeAfterEndTimeError"
//  INVALIDPARAMETERVALUE_WORKFLOWTRIGGERADVANCEDCONFIGERROR = "InvalidParameterValue.WorkflowTriggerAdvancedConfigError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
//  RESOURCENOTFOUND_WORKFLOWTRIGGERNOTFOUND = "ResourceNotFound.WorkflowTriggerNotFound"
func (c *Client) UpdateWorkflow(request *UpdateWorkflowRequest) (response *UpdateWorkflowResponse, err error) {
    return c.UpdateWorkflowWithContext(context.Background(), request)
}

// UpdateWorkflow
// Updating a Workflow
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_LABELCOUNTLIMIT = "FailedOperation.LabelCountLimit"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWCREATELOCKACQUIREFAILED = "FailedOperation.WorkflowCreateLockAcquireFailed"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DUPLICATETASKNAMEERROR = "InvalidParameterValue.DuplicateTaskNameError"
//  INVALIDPARAMETERVALUE_FIELDTOREMOVEPATHINVALID = "InvalidParameterValue.FieldToRemovePathInvalid"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYELEMENTCOUNTLIMIT = "InvalidParameterValue.LoopDataArrayElementCountLimit"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYJSONINVALID = "InvalidParameterValue.LoopDataArrayJsonInvalid"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYNOTJSONARRAY = "InvalidParameterValue.LoopDataArrayNotJsonArray"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYNOTJSONARRAYLITERAL = "InvalidParameterValue.LoopDataArrayNotJsonArrayLiteral"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVALUEBLANK = "InvalidParameterValue.LoopDataArrayValueBlank"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVALUELENGTHLIMIT = "InvalidParameterValue.LoopDataArrayValueLengthLimit"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVARIABLEEXPRESSIONINVALID = "InvalidParameterValue.LoopDataArrayVariableExpressionInvalid"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_TASKGPUCOMPUTETYPEREQUIREDERROR = "InvalidParameterValue.TaskGpuComputeTypeRequiredError"
//  INVALIDPARAMETERVALUE_TASKHOOKSOURCEINVALID = "InvalidParameterValue.TaskHookSourceInvalid"
//  INVALIDPARAMETERVALUE_TASKHOOKVALIDATIONFAILED = "InvalidParameterValue.TaskHookValidationFailed"
//  INVALIDPARAMETERVALUE_TASKNAMECONTAINSILLEGALCHARACTERSERROR = "InvalidParameterValue.TaskNameContainsIllegalCharactersError"
//  INVALIDPARAMETERVALUE_TASKNAMEEXCEEDSLIMITERROR = "InvalidParameterValue.TaskNameExceedsLimitError"
//  INVALIDPARAMETERVALUE_TASKTYPENOTSUPPORTRESOURCEGROUP = "InvalidParameterValue.TaskTypeNotSupportResourceGroup"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYERROR = "InvalidParameterValue.TaskTypePropertyKeyError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYVALUEREQUESTREQUIREDERROR = "InvalidParameterValue.TaskTypePropertyKeyValueRequestRequiredError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYMUTUALLYEXCLUSIVEERROR = "InvalidParameterValue.TaskTypePropertyMutuallyExclusiveError"
//  INVALIDPARAMETERVALUE_WORKFLOWCRONEXPRESSIONERROR = "InvalidParameterValue.WorkflowCronExpressionError"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEEXISTS = "InvalidParameterValue.WorkflowNameExists"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEINVALID = "InvalidParameterValue.WorkflowNameInvalid"
//  INVALIDPARAMETERVALUE_WORKFLOWSTARTTIMEAFTERENDTIMEERROR = "InvalidParameterValue.WorkflowStartTimeAfterEndTimeError"
//  INVALIDPARAMETERVALUE_WORKFLOWTRIGGERADVANCEDCONFIGERROR = "InvalidParameterValue.WorkflowTriggerAdvancedConfigError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
//  RESOURCENOTFOUND_WORKFLOWTRIGGERNOTFOUND = "ResourceNotFound.WorkflowTriggerNotFound"
func (c *Client) UpdateWorkflowWithContext(ctx context.Context, request *UpdateWorkflowRequest) (response *UpdateWorkflowResponse, err error) {
    if request == nil {
        request = NewUpdateWorkflowRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateWorkflow")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateWorkflow require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateWorkflowResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateWorkspaceRequest() (request *UpdateWorkspaceRequest) {
    request = &UpdateWorkspaceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateWorkspace")
    
    
    return
}

func NewUpdateWorkspaceResponse() (response *UpdateWorkspaceResponse) {
    response = &UpdateWorkspaceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateWorkspace
// This API is used to modify a workspace. This is a console-level API and can only be called in central regions: for the China site, pass in ap-guangzhou; for the international site, pass in ap-singapore. If it is called in other regions, UnsupportedRegion will be returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_LABELCOUNTLIMIT = "FailedOperation.LabelCountLimit"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWCREATELOCKACQUIREFAILED = "FailedOperation.WorkflowCreateLockAcquireFailed"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DUPLICATETASKNAMEERROR = "InvalidParameterValue.DuplicateTaskNameError"
//  INVALIDPARAMETERVALUE_FIELDTOREMOVEPATHINVALID = "InvalidParameterValue.FieldToRemovePathInvalid"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYELEMENTCOUNTLIMIT = "InvalidParameterValue.LoopDataArrayElementCountLimit"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYJSONINVALID = "InvalidParameterValue.LoopDataArrayJsonInvalid"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYNOTJSONARRAY = "InvalidParameterValue.LoopDataArrayNotJsonArray"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYNOTJSONARRAYLITERAL = "InvalidParameterValue.LoopDataArrayNotJsonArrayLiteral"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVALUEBLANK = "InvalidParameterValue.LoopDataArrayValueBlank"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVALUELENGTHLIMIT = "InvalidParameterValue.LoopDataArrayValueLengthLimit"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVARIABLEEXPRESSIONINVALID = "InvalidParameterValue.LoopDataArrayVariableExpressionInvalid"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_TASKGPUCOMPUTETYPEREQUIREDERROR = "InvalidParameterValue.TaskGpuComputeTypeRequiredError"
//  INVALIDPARAMETERVALUE_TASKHOOKSOURCEINVALID = "InvalidParameterValue.TaskHookSourceInvalid"
//  INVALIDPARAMETERVALUE_TASKHOOKVALIDATIONFAILED = "InvalidParameterValue.TaskHookValidationFailed"
//  INVALIDPARAMETERVALUE_TASKNAMECONTAINSILLEGALCHARACTERSERROR = "InvalidParameterValue.TaskNameContainsIllegalCharactersError"
//  INVALIDPARAMETERVALUE_TASKNAMEEXCEEDSLIMITERROR = "InvalidParameterValue.TaskNameExceedsLimitError"
//  INVALIDPARAMETERVALUE_TASKTYPENOTSUPPORTRESOURCEGROUP = "InvalidParameterValue.TaskTypeNotSupportResourceGroup"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYERROR = "InvalidParameterValue.TaskTypePropertyKeyError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYVALUEREQUESTREQUIREDERROR = "InvalidParameterValue.TaskTypePropertyKeyValueRequestRequiredError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYMUTUALLYEXCLUSIVEERROR = "InvalidParameterValue.TaskTypePropertyMutuallyExclusiveError"
//  INVALIDPARAMETERVALUE_WORKFLOWCRONEXPRESSIONERROR = "InvalidParameterValue.WorkflowCronExpressionError"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEEXISTS = "InvalidParameterValue.WorkflowNameExists"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEINVALID = "InvalidParameterValue.WorkflowNameInvalid"
//  INVALIDPARAMETERVALUE_WORKFLOWSTARTTIMEAFTERENDTIMEERROR = "InvalidParameterValue.WorkflowStartTimeAfterEndTimeError"
//  INVALIDPARAMETERVALUE_WORKFLOWTRIGGERADVANCEDCONFIGERROR = "InvalidParameterValue.WorkflowTriggerAdvancedConfigError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
//  RESOURCENOTFOUND_WORKFLOWTRIGGERNOTFOUND = "ResourceNotFound.WorkflowTriggerNotFound"
func (c *Client) UpdateWorkspace(request *UpdateWorkspaceRequest) (response *UpdateWorkspaceResponse, err error) {
    return c.UpdateWorkspaceWithContext(context.Background(), request)
}

// UpdateWorkspace
// This API is used to modify a workspace. This is a console-level API and can only be called in central regions: for the China site, pass in ap-guangzhou; for the international site, pass in ap-singapore. If it is called in other regions, UnsupportedRegion will be returned.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_LABELCOUNTLIMIT = "FailedOperation.LabelCountLimit"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWCREATELOCKACQUIREFAILED = "FailedOperation.WorkflowCreateLockAcquireFailed"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DUPLICATETASKNAMEERROR = "InvalidParameterValue.DuplicateTaskNameError"
//  INVALIDPARAMETERVALUE_FIELDTOREMOVEPATHINVALID = "InvalidParameterValue.FieldToRemovePathInvalid"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYELEMENTCOUNTLIMIT = "InvalidParameterValue.LoopDataArrayElementCountLimit"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYJSONINVALID = "InvalidParameterValue.LoopDataArrayJsonInvalid"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYNOTJSONARRAY = "InvalidParameterValue.LoopDataArrayNotJsonArray"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYNOTJSONARRAYLITERAL = "InvalidParameterValue.LoopDataArrayNotJsonArrayLiteral"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVALUEBLANK = "InvalidParameterValue.LoopDataArrayValueBlank"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVALUELENGTHLIMIT = "InvalidParameterValue.LoopDataArrayValueLengthLimit"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVARIABLEEXPRESSIONINVALID = "InvalidParameterValue.LoopDataArrayVariableExpressionInvalid"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_TASKGPUCOMPUTETYPEREQUIREDERROR = "InvalidParameterValue.TaskGpuComputeTypeRequiredError"
//  INVALIDPARAMETERVALUE_TASKHOOKSOURCEINVALID = "InvalidParameterValue.TaskHookSourceInvalid"
//  INVALIDPARAMETERVALUE_TASKHOOKVALIDATIONFAILED = "InvalidParameterValue.TaskHookValidationFailed"
//  INVALIDPARAMETERVALUE_TASKNAMECONTAINSILLEGALCHARACTERSERROR = "InvalidParameterValue.TaskNameContainsIllegalCharactersError"
//  INVALIDPARAMETERVALUE_TASKNAMEEXCEEDSLIMITERROR = "InvalidParameterValue.TaskNameExceedsLimitError"
//  INVALIDPARAMETERVALUE_TASKTYPENOTSUPPORTRESOURCEGROUP = "InvalidParameterValue.TaskTypeNotSupportResourceGroup"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYERROR = "InvalidParameterValue.TaskTypePropertyKeyError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYVALUEREQUESTREQUIREDERROR = "InvalidParameterValue.TaskTypePropertyKeyValueRequestRequiredError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYMUTUALLYEXCLUSIVEERROR = "InvalidParameterValue.TaskTypePropertyMutuallyExclusiveError"
//  INVALIDPARAMETERVALUE_WORKFLOWCRONEXPRESSIONERROR = "InvalidParameterValue.WorkflowCronExpressionError"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEEXISTS = "InvalidParameterValue.WorkflowNameExists"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEINVALID = "InvalidParameterValue.WorkflowNameInvalid"
//  INVALIDPARAMETERVALUE_WORKFLOWSTARTTIMEAFTERENDTIMEERROR = "InvalidParameterValue.WorkflowStartTimeAfterEndTimeError"
//  INVALIDPARAMETERVALUE_WORKFLOWTRIGGERADVANCEDCONFIGERROR = "InvalidParameterValue.WorkflowTriggerAdvancedConfigError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
//  RESOURCENOTFOUND_WORKFLOWTRIGGERNOTFOUND = "ResourceNotFound.WorkflowTriggerNotFound"
func (c *Client) UpdateWorkspaceWithContext(ctx context.Context, request *UpdateWorkspaceRequest) (response *UpdateWorkspaceResponse, err error) {
    if request == nil {
        request = NewUpdateWorkspaceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateWorkspace")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateWorkspace require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateWorkspaceResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateWorkspaceGroupsRolesRequest() (request *UpdateWorkspaceGroupsRolesRequest) {
    request = &UpdateWorkspaceGroupsRolesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateWorkspaceGroupsRoles")
    
    
    return
}

func NewUpdateWorkspaceGroupsRolesResponse() (response *UpdateWorkspaceGroupsRolesResponse) {
    response = &UpdateWorkspaceGroupsRolesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateWorkspaceGroupsRoles
// This API is used to update the role of a user group in a workspace.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_LABELCOUNTLIMIT = "FailedOperation.LabelCountLimit"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWCREATELOCKACQUIREFAILED = "FailedOperation.WorkflowCreateLockAcquireFailed"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DUPLICATETASKNAMEERROR = "InvalidParameterValue.DuplicateTaskNameError"
//  INVALIDPARAMETERVALUE_FIELDTOREMOVEPATHINVALID = "InvalidParameterValue.FieldToRemovePathInvalid"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYELEMENTCOUNTLIMIT = "InvalidParameterValue.LoopDataArrayElementCountLimit"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYJSONINVALID = "InvalidParameterValue.LoopDataArrayJsonInvalid"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYNOTJSONARRAY = "InvalidParameterValue.LoopDataArrayNotJsonArray"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYNOTJSONARRAYLITERAL = "InvalidParameterValue.LoopDataArrayNotJsonArrayLiteral"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVALUEBLANK = "InvalidParameterValue.LoopDataArrayValueBlank"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVALUELENGTHLIMIT = "InvalidParameterValue.LoopDataArrayValueLengthLimit"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVARIABLEEXPRESSIONINVALID = "InvalidParameterValue.LoopDataArrayVariableExpressionInvalid"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_TASKGPUCOMPUTETYPEREQUIREDERROR = "InvalidParameterValue.TaskGpuComputeTypeRequiredError"
//  INVALIDPARAMETERVALUE_TASKHOOKSOURCEINVALID = "InvalidParameterValue.TaskHookSourceInvalid"
//  INVALIDPARAMETERVALUE_TASKHOOKVALIDATIONFAILED = "InvalidParameterValue.TaskHookValidationFailed"
//  INVALIDPARAMETERVALUE_TASKNAMECONTAINSILLEGALCHARACTERSERROR = "InvalidParameterValue.TaskNameContainsIllegalCharactersError"
//  INVALIDPARAMETERVALUE_TASKNAMEEXCEEDSLIMITERROR = "InvalidParameterValue.TaskNameExceedsLimitError"
//  INVALIDPARAMETERVALUE_TASKTYPENOTSUPPORTRESOURCEGROUP = "InvalidParameterValue.TaskTypeNotSupportResourceGroup"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYERROR = "InvalidParameterValue.TaskTypePropertyKeyError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYVALUEREQUESTREQUIREDERROR = "InvalidParameterValue.TaskTypePropertyKeyValueRequestRequiredError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYMUTUALLYEXCLUSIVEERROR = "InvalidParameterValue.TaskTypePropertyMutuallyExclusiveError"
//  INVALIDPARAMETERVALUE_WORKFLOWCRONEXPRESSIONERROR = "InvalidParameterValue.WorkflowCronExpressionError"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEEXISTS = "InvalidParameterValue.WorkflowNameExists"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEINVALID = "InvalidParameterValue.WorkflowNameInvalid"
//  INVALIDPARAMETERVALUE_WORKFLOWSTARTTIMEAFTERENDTIMEERROR = "InvalidParameterValue.WorkflowStartTimeAfterEndTimeError"
//  INVALIDPARAMETERVALUE_WORKFLOWTRIGGERADVANCEDCONFIGERROR = "InvalidParameterValue.WorkflowTriggerAdvancedConfigError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
//  RESOURCENOTFOUND_WORKFLOWTRIGGERNOTFOUND = "ResourceNotFound.WorkflowTriggerNotFound"
func (c *Client) UpdateWorkspaceGroupsRoles(request *UpdateWorkspaceGroupsRolesRequest) (response *UpdateWorkspaceGroupsRolesResponse, err error) {
    return c.UpdateWorkspaceGroupsRolesWithContext(context.Background(), request)
}

// UpdateWorkspaceGroupsRoles
// This API is used to update the role of a user group in a workspace.
//
// error code that may be returned:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_CALLTHIRDPARTAPIERROR = "FailedOperation.CallThirdPartApiError"
//  FAILEDOPERATION_LABELCOUNTLIMIT = "FailedOperation.LabelCountLimit"
//  FAILEDOPERATION_UPDATEWORKFLOWFAILED = "FailedOperation.UpdateWorkflowFailed"
//  FAILEDOPERATION_WORKFLOWBUNDLENOPERMISSION = "FailedOperation.WorkflowBundleNoPermission"
//  FAILEDOPERATION_WORKFLOWCREATELOCKACQUIREFAILED = "FailedOperation.WorkflowCreateLockAcquireFailed"
//  FAILEDOPERATION_WORKFLOWNOPERMISSION = "FailedOperation.WorkflowNoPermission"
//  INVALIDPARAMETERVALUE = "InvalidParameterValue"
//  INVALIDPARAMETERVALUE_DUPLICATETASKNAMEERROR = "InvalidParameterValue.DuplicateTaskNameError"
//  INVALIDPARAMETERVALUE_FIELDTOREMOVEPATHINVALID = "InvalidParameterValue.FieldToRemovePathInvalid"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYELEMENTCOUNTLIMIT = "InvalidParameterValue.LoopDataArrayElementCountLimit"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYJSONINVALID = "InvalidParameterValue.LoopDataArrayJsonInvalid"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYNOTJSONARRAY = "InvalidParameterValue.LoopDataArrayNotJsonArray"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYNOTJSONARRAYLITERAL = "InvalidParameterValue.LoopDataArrayNotJsonArrayLiteral"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVALUEBLANK = "InvalidParameterValue.LoopDataArrayValueBlank"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVALUELENGTHLIMIT = "InvalidParameterValue.LoopDataArrayValueLengthLimit"
//  INVALIDPARAMETERVALUE_LOOPDATAARRAYVARIABLEEXPRESSIONINVALID = "InvalidParameterValue.LoopDataArrayVariableExpressionInvalid"
//  INVALIDPARAMETERVALUE_PARAMILLEGALERROR = "InvalidParameterValue.ParamIllegalError"
//  INVALIDPARAMETERVALUE_TASKGPUCOMPUTETYPEREQUIREDERROR = "InvalidParameterValue.TaskGpuComputeTypeRequiredError"
//  INVALIDPARAMETERVALUE_TASKHOOKSOURCEINVALID = "InvalidParameterValue.TaskHookSourceInvalid"
//  INVALIDPARAMETERVALUE_TASKHOOKVALIDATIONFAILED = "InvalidParameterValue.TaskHookValidationFailed"
//  INVALIDPARAMETERVALUE_TASKNAMECONTAINSILLEGALCHARACTERSERROR = "InvalidParameterValue.TaskNameContainsIllegalCharactersError"
//  INVALIDPARAMETERVALUE_TASKNAMEEXCEEDSLIMITERROR = "InvalidParameterValue.TaskNameExceedsLimitError"
//  INVALIDPARAMETERVALUE_TASKTYPENOTSUPPORTRESOURCEGROUP = "InvalidParameterValue.TaskTypeNotSupportResourceGroup"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYERROR = "InvalidParameterValue.TaskTypePropertyKeyError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYKEYVALUEREQUESTREQUIREDERROR = "InvalidParameterValue.TaskTypePropertyKeyValueRequestRequiredError"
//  INVALIDPARAMETERVALUE_TASKTYPEPROPERTYMUTUALLYEXCLUSIVEERROR = "InvalidParameterValue.TaskTypePropertyMutuallyExclusiveError"
//  INVALIDPARAMETERVALUE_WORKFLOWCRONEXPRESSIONERROR = "InvalidParameterValue.WorkflowCronExpressionError"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEEXISTS = "InvalidParameterValue.WorkflowNameExists"
//  INVALIDPARAMETERVALUE_WORKFLOWNAMEINVALID = "InvalidParameterValue.WorkflowNameInvalid"
//  INVALIDPARAMETERVALUE_WORKFLOWSTARTTIMEAFTERENDTIMEERROR = "InvalidParameterValue.WorkflowStartTimeAfterEndTimeError"
//  INVALIDPARAMETERVALUE_WORKFLOWTRIGGERADVANCEDCONFIGERROR = "InvalidParameterValue.WorkflowTriggerAdvancedConfigError"
//  MISSINGPARAMETER = "MissingParameter"
//  RESOURCENOTFOUND = "ResourceNotFound"
//  RESOURCENOTFOUND_WORKFLOWNOTFOUND = "ResourceNotFound.WorkflowNotFound"
//  RESOURCENOTFOUND_WORKFLOWTRIGGERNOTFOUND = "ResourceNotFound.WorkflowTriggerNotFound"
func (c *Client) UpdateWorkspaceGroupsRolesWithContext(ctx context.Context, request *UpdateWorkspaceGroupsRolesRequest) (response *UpdateWorkspaceGroupsRolesResponse, err error) {
    if request == nil {
        request = NewUpdateWorkspaceGroupsRolesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateWorkspaceGroupsRoles")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateWorkspaceGroupsRoles require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateWorkspaceGroupsRolesResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateWorkspaceGroupsTagsRequest() (request *UpdateWorkspaceGroupsTagsRequest) {
    request = &UpdateWorkspaceGroupsTagsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateWorkspaceGroupsTags")
    
    
    return
}

func NewUpdateWorkspaceGroupsTagsResponse() (response *UpdateWorkspaceGroupsTagsResponse) {
    response = &UpdateWorkspaceGroupsTagsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateWorkspaceGroupsTags
// This API is used to modify the user group tag of a workspace.
//
// error code that may be returned:
//  INVALIDPARAMETERVALUE_GROUPIDSEMPTY = "InvalidParameterValue.GroupIdsEmpty"
//  INVALIDPARAMETERVALUE_INVALIDTAGID = "InvalidParameterValue.InvalidTagId"
//  INVALIDPARAMETERVALUE_INVALIDTAGVALUEID = "InvalidParameterValue.InvalidTagValueId"
//  INVALIDPARAMETERVALUE_TAGNOTEXIST = "InvalidParameterValue.TagNotExist"
//  INVALIDPARAMETERVALUE_TAGVALUENOTEXIST = "InvalidParameterValue.TagValueNotExist"
func (c *Client) UpdateWorkspaceGroupsTags(request *UpdateWorkspaceGroupsTagsRequest) (response *UpdateWorkspaceGroupsTagsResponse, err error) {
    return c.UpdateWorkspaceGroupsTagsWithContext(context.Background(), request)
}

// UpdateWorkspaceGroupsTags
// This API is used to modify the user group tag of a workspace.
//
// error code that may be returned:
//  INVALIDPARAMETERVALUE_GROUPIDSEMPTY = "InvalidParameterValue.GroupIdsEmpty"
//  INVALIDPARAMETERVALUE_INVALIDTAGID = "InvalidParameterValue.InvalidTagId"
//  INVALIDPARAMETERVALUE_INVALIDTAGVALUEID = "InvalidParameterValue.InvalidTagValueId"
//  INVALIDPARAMETERVALUE_TAGNOTEXIST = "InvalidParameterValue.TagNotExist"
//  INVALIDPARAMETERVALUE_TAGVALUENOTEXIST = "InvalidParameterValue.TagValueNotExist"
func (c *Client) UpdateWorkspaceGroupsTagsWithContext(ctx context.Context, request *UpdateWorkspaceGroupsTagsRequest) (response *UpdateWorkspaceGroupsTagsResponse, err error) {
    if request == nil {
        request = NewUpdateWorkspaceGroupsTagsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateWorkspaceGroupsTags")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateWorkspaceGroupsTags require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateWorkspaceGroupsTagsResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateWorkspaceRoleRequest() (request *UpdateWorkspaceRoleRequest) {
    request = &UpdateWorkspaceRoleRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateWorkspaceRole")
    
    
    return
}

func NewUpdateWorkspaceRoleResponse() (response *UpdateWorkspaceRoleResponse) {
    response = &UpdateWorkspaceRoleResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateWorkspaceRole
// Updates a workspace role
//
// error code that may be returned:
//  INVALIDPARAMETERVALUE_GROUPIDSEMPTY = "InvalidParameterValue.GroupIdsEmpty"
//  INVALIDPARAMETERVALUE_INVALIDTAGID = "InvalidParameterValue.InvalidTagId"
//  INVALIDPARAMETERVALUE_INVALIDTAGVALUEID = "InvalidParameterValue.InvalidTagValueId"
//  INVALIDPARAMETERVALUE_TAGNOTEXIST = "InvalidParameterValue.TagNotExist"
//  INVALIDPARAMETERVALUE_TAGVALUENOTEXIST = "InvalidParameterValue.TagValueNotExist"
func (c *Client) UpdateWorkspaceRole(request *UpdateWorkspaceRoleRequest) (response *UpdateWorkspaceRoleResponse, err error) {
    return c.UpdateWorkspaceRoleWithContext(context.Background(), request)
}

// UpdateWorkspaceRole
// Updates a workspace role
//
// error code that may be returned:
//  INVALIDPARAMETERVALUE_GROUPIDSEMPTY = "InvalidParameterValue.GroupIdsEmpty"
//  INVALIDPARAMETERVALUE_INVALIDTAGID = "InvalidParameterValue.InvalidTagId"
//  INVALIDPARAMETERVALUE_INVALIDTAGVALUEID = "InvalidParameterValue.InvalidTagValueId"
//  INVALIDPARAMETERVALUE_TAGNOTEXIST = "InvalidParameterValue.TagNotExist"
//  INVALIDPARAMETERVALUE_TAGVALUENOTEXIST = "InvalidParameterValue.TagValueNotExist"
func (c *Client) UpdateWorkspaceRoleWithContext(ctx context.Context, request *UpdateWorkspaceRoleRequest) (response *UpdateWorkspaceRoleResponse, err error) {
    if request == nil {
        request = NewUpdateWorkspaceRoleRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateWorkspaceRole")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateWorkspaceRole require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateWorkspaceRoleResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateWorkspaceUsersRolesRequest() (request *UpdateWorkspaceUsersRolesRequest) {
    request = &UpdateWorkspaceUsersRolesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateWorkspaceUsersRoles")
    
    
    return
}

func NewUpdateWorkspaceUsersRolesResponse() (response *UpdateWorkspaceUsersRolesResponse) {
    response = &UpdateWorkspaceUsersRolesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateWorkspaceUsersRoles
// This API is used to modify the role of a user in a workspace.
//
// error code that may be returned:
//  INVALIDPARAMETERVALUE_GROUPIDSEMPTY = "InvalidParameterValue.GroupIdsEmpty"
//  INVALIDPARAMETERVALUE_INVALIDTAGID = "InvalidParameterValue.InvalidTagId"
//  INVALIDPARAMETERVALUE_INVALIDTAGVALUEID = "InvalidParameterValue.InvalidTagValueId"
//  INVALIDPARAMETERVALUE_TAGNOTEXIST = "InvalidParameterValue.TagNotExist"
//  INVALIDPARAMETERVALUE_TAGVALUENOTEXIST = "InvalidParameterValue.TagValueNotExist"
func (c *Client) UpdateWorkspaceUsersRoles(request *UpdateWorkspaceUsersRolesRequest) (response *UpdateWorkspaceUsersRolesResponse, err error) {
    return c.UpdateWorkspaceUsersRolesWithContext(context.Background(), request)
}

// UpdateWorkspaceUsersRoles
// This API is used to modify the role of a user in a workspace.
//
// error code that may be returned:
//  INVALIDPARAMETERVALUE_GROUPIDSEMPTY = "InvalidParameterValue.GroupIdsEmpty"
//  INVALIDPARAMETERVALUE_INVALIDTAGID = "InvalidParameterValue.InvalidTagId"
//  INVALIDPARAMETERVALUE_INVALIDTAGVALUEID = "InvalidParameterValue.InvalidTagValueId"
//  INVALIDPARAMETERVALUE_TAGNOTEXIST = "InvalidParameterValue.TagNotExist"
//  INVALIDPARAMETERVALUE_TAGVALUENOTEXIST = "InvalidParameterValue.TagValueNotExist"
func (c *Client) UpdateWorkspaceUsersRolesWithContext(ctx context.Context, request *UpdateWorkspaceUsersRolesRequest) (response *UpdateWorkspaceUsersRolesResponse, err error) {
    if request == nil {
        request = NewUpdateWorkspaceUsersRolesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateWorkspaceUsersRoles")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateWorkspaceUsersRoles require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateWorkspaceUsersRolesResponse()
    err = c.Send(request, response)
    return
}

func NewUpdateWorkspaceUsersTagsRequest() (request *UpdateWorkspaceUsersTagsRequest) {
    request = &UpdateWorkspaceUsersTagsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("databuddy", APIVersion, "UpdateWorkspaceUsersTags")
    
    
    return
}

func NewUpdateWorkspaceUsersTagsResponse() (response *UpdateWorkspaceUsersTagsResponse) {
    response = &UpdateWorkspaceUsersTagsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// UpdateWorkspaceUsersTags
// This API is used to modify the user tag of a workspace.
//
// This API performs a full overwrite modification: each call replaces all directly bound tags of the specified user with the Tags in the request, rather than appending incrementally.
//
// 1. If Tags (including TagId/TagValueId) are passed in: replace with this batch of tags
//
// 2. If Tags is not passed in or an empty array is passed in ("Tags": []): all directly bound tags of all users in UserUins will be cleared. This operation is irreversible, so call it with caution.
//
// 3. Multiple users will share the same batch of Tags. To modify only a single user, pass only that user in UserUins.
//
// 4. Only tags directly bound to users (Source=1) are cleared. Tags inherited from user groups (Source=2) are not affected.
//
// error code that may be returned:
//  INVALIDPARAMETERVALUE_INVALIDTAGID = "InvalidParameterValue.InvalidTagId"
//  INVALIDPARAMETERVALUE_INVALIDTAGVALUEID = "InvalidParameterValue.InvalidTagValueId"
//  INVALIDPARAMETERVALUE_TAGNOTEXIST = "InvalidParameterValue.TagNotExist"
//  INVALIDPARAMETERVALUE_TAGVALUENOTEXIST = "InvalidParameterValue.TagValueNotExist"
//  INVALIDPARAMETERVALUE_USERUINSEMPTY = "InvalidParameterValue.UserUinsEmpty"
func (c *Client) UpdateWorkspaceUsersTags(request *UpdateWorkspaceUsersTagsRequest) (response *UpdateWorkspaceUsersTagsResponse, err error) {
    return c.UpdateWorkspaceUsersTagsWithContext(context.Background(), request)
}

// UpdateWorkspaceUsersTags
// This API is used to modify the user tag of a workspace.
//
// This API performs a full overwrite modification: each call replaces all directly bound tags of the specified user with the Tags in the request, rather than appending incrementally.
//
// 1. If Tags (including TagId/TagValueId) are passed in: replace with this batch of tags
//
// 2. If Tags is not passed in or an empty array is passed in ("Tags": []): all directly bound tags of all users in UserUins will be cleared. This operation is irreversible, so call it with caution.
//
// 3. Multiple users will share the same batch of Tags. To modify only a single user, pass only that user in UserUins.
//
// 4. Only tags directly bound to users (Source=1) are cleared. Tags inherited from user groups (Source=2) are not affected.
//
// error code that may be returned:
//  INVALIDPARAMETERVALUE_INVALIDTAGID = "InvalidParameterValue.InvalidTagId"
//  INVALIDPARAMETERVALUE_INVALIDTAGVALUEID = "InvalidParameterValue.InvalidTagValueId"
//  INVALIDPARAMETERVALUE_TAGNOTEXIST = "InvalidParameterValue.TagNotExist"
//  INVALIDPARAMETERVALUE_TAGVALUENOTEXIST = "InvalidParameterValue.TagValueNotExist"
//  INVALIDPARAMETERVALUE_USERUINSEMPTY = "InvalidParameterValue.UserUinsEmpty"
func (c *Client) UpdateWorkspaceUsersTagsWithContext(ctx context.Context, request *UpdateWorkspaceUsersTagsRequest) (response *UpdateWorkspaceUsersTagsResponse, err error) {
    if request == nil {
        request = NewUpdateWorkspaceUsersTagsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "databuddy", APIVersion, "UpdateWorkspaceUsersTags")
    
    if c.GetCredential() == nil {
        return nil, errors.New("UpdateWorkspaceUsersTags require credential")
    }

    request.SetContext(ctx)
    
    response = NewUpdateWorkspaceUsersTagsResponse()
    err = c.Send(request, response)
    return
}
