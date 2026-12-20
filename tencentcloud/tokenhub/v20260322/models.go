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
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/json"
)

type ApiKeyDetail struct {
	// API Key ID.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// Name
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// API key value. The API returns a masked value.
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// Remarks.
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// Platform type. Currently supported value: maas
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// Root account.
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// Sub-account.
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// Status. Valid values: enable, disable.
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// Binding type. Valid values: all (all models and services), model_all_endpoint_custom (all models + custom services), model_custom_endpoint_all (custom models + all services), model_custom_endpoint_custom (custom models + custom services).
	BindType *string `json:"BindType,omitnil,omitempty" name:"BindType"`

	// Creation time. Format: YYYY-MM-DD HH:mm:ss.
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// Update time. Format: YYYY-MM-DD HH:mm:ss.
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// Application ID.
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// Whether it is editable. true means editable, false means non-editable.
	Editable *bool `json:"Editable,omitnil,omitempty" name:"Editable"`

	// List of bound resources. Distinguishes between endpoint and model types.
	BindingItems []*BindingItem `json:"BindingItems,omitnil,omitempty" name:"BindingItems"`

	// IP allowlist. IPv4 and CIDR formats are supported. An empty array indicates no IP restriction.
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// When Platform is maas, this field is empty.
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// Token quota information in multiple dimensions. This field is not returned if no quota is configured.
	QuotaSet []*QuotaInfo `json:"QuotaSet,omitnil,omitempty" name:"QuotaSet"`

	// Token quota status. An empty string means no quota package is configured. `active` means configured and currently available. `inactive` means configured but quota exhausted.
	QuotaStatus *string `json:"QuotaStatus,omitnil,omitempty" name:"QuotaStatus"`
}

type BatchCreateFailedItem struct {
	// Serial number of the failed item (starting from 1, corresponding to the suffix number).
	Index *int64 `json:"Index,omitnil,omitempty" name:"Index"`

	// Name of the failed item.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// Failure reason.
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`
}

type BindingItem struct {
	// <p>Resource ID (model ID or service ID).</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Resource type. Value: endpoint (inference service), model. It is recommended to bind endpoint. Binding model is about to go offline. API keys already bound to model are still usable, but the console will not show the model bound list.</p><p>Enumeration values:</p><ul><li>endpoint: bind to endpoint (default inference service or custom inference service)</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Resource status</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type CreateApiKeyRequestParams struct {
	// <p>API key name. It cannot be modified after creation.</p>
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`

	// <p>Platform type. Value: maas</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>Binding type. Value: all (all models and access points), model_custom_endpoint_custom (custom model + custom access point).</p><p>Enumeration values:</p><ul><li>all: All models and access points</li><li>model_custom_endpoint_custom: Custom model + custom access point</li></ul>
	BindType *string `json:"BindType,omitnil,omitempty" name:"BindType"`

	// <p>Remark information.</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>Initial status. Valid values: enable, disable. Default if not passed: enable.</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Resource bound list (mix of model and endpoint). Each item requires explicitly specifying ResourceType. Leave it empty when BindType is all; required when BindType is model_custom_endpoint_custom.</p>
	Bindings []*BindingItem `json:"Bindings,omitnil,omitempty" name:"Bindings"`

	// <p>IP allowlist. Supports IPv4 (for example, 1.2.3.4) and CIDR (for example, 10.0.0.0/24) formats. IPv6 is not currently supported. Up to 50 entries, duplicates not supported. Passing no value or an empty array indicates no IP restriction.</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// <p>Token quota configuration dimension list. Optional. If not passed, quota is disabled.</p>
	Quotas []*QuotaCreateItem `json:"Quotas,omitnil,omitempty" name:"Quotas"`
}

type CreateApiKeyRequest struct {
	*tchttp.BaseRequest
	
	// <p>API key name. It cannot be modified after creation.</p>
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`

	// <p>Platform type. Value: maas</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>Binding type. Value: all (all models and access points), model_custom_endpoint_custom (custom model + custom access point).</p><p>Enumeration values:</p><ul><li>all: All models and access points</li><li>model_custom_endpoint_custom: Custom model + custom access point</li></ul>
	BindType *string `json:"BindType,omitnil,omitempty" name:"BindType"`

	// <p>Remark information.</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>Initial status. Valid values: enable, disable. Default if not passed: enable.</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Resource bound list (mix of model and endpoint). Each item requires explicitly specifying ResourceType. Leave it empty when BindType is all; required when BindType is model_custom_endpoint_custom.</p>
	Bindings []*BindingItem `json:"Bindings,omitnil,omitempty" name:"Bindings"`

	// <p>IP allowlist. Supports IPv4 (for example, 1.2.3.4) and CIDR (for example, 10.0.0.0/24) formats. IPv6 is not currently supported. Up to 50 entries, duplicates not supported. Passing no value or an empty array indicates no IP restriction.</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// <p>Token quota configuration dimension list. Optional. If not passed, quota is disabled.</p>
	Quotas []*QuotaCreateItem `json:"Quotas,omitnil,omitempty" name:"Quotas"`
}

func (r *CreateApiKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateApiKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyName")
	delete(f, "Platform")
	delete(f, "BindType")
	delete(f, "Remark")
	delete(f, "Status")
	delete(f, "Bindings")
	delete(f, "IpWhitelist")
	delete(f, "Quotas")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateApiKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateApiKeyResponseParams struct {
	// <p>apikey id</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *CreateApiKeyResponseParams `json:"Response"`
}

func (r *CreateApiKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateApiKeysResultItem struct {
	// APIKey ID.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

// Predefined struct for user
type CreateGlossaryEntriesRequestParams struct {
	// Termbase ID. You can obtain it through the DescribeGlossaries API.
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// Terminology entry list. Up to 100 at a time.
	Entries []*GlossaryEntryInput `json:"Entries,omitnil,omitempty" name:"Entries"`
}

type CreateGlossaryEntriesRequest struct {
	*tchttp.BaseRequest
	
	// Termbase ID. You can obtain it through the DescribeGlossaries API.
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// Terminology entry list. Up to 100 at a time.
	Entries []*GlossaryEntryInput `json:"Entries,omitnil,omitempty" name:"Entries"`
}

func (r *CreateGlossaryEntriesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlossaryEntriesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlossaryId")
	delete(f, "Entries")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateGlossaryEntriesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGlossaryEntriesResponseParams struct {
	// Entry list of successfully created terminology.
	Entries []*GlossaryEntryItem `json:"Entries,omitnil,omitempty" name:"Entries"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateGlossaryEntriesResponse struct {
	*tchttp.BaseResponse
	Response *CreateGlossaryEntriesResponseParams `json:"Response"`
}

func (r *CreateGlossaryEntriesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlossaryEntriesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGlossaryRequestParams struct {
	// Terminology library name. Maximum 50 characters.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// Source language code. Maximum 16 characters. For example: zh (Chinese), en (English).
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// Code of the target language. Maximum 16 characters. For example: zh (Chinese), en (English).
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// Terminology repository description. Maximum length: 255 characters.
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type CreateGlossaryRequest struct {
	*tchttp.BaseRequest
	
	// Terminology library name. Maximum 50 characters.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// Source language code. Maximum 16 characters. For example: zh (Chinese), en (English).
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// Code of the target language. Maximum 16 characters. For example: zh (Chinese), en (English).
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// Terminology repository description. Maximum length: 255 characters.
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *CreateGlossaryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlossaryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Source")
	delete(f, "Target")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateGlossaryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGlossaryResponseParams struct {
	// Termbase ID.
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// Termbase name.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// Creation time. Unix timestamp (ms).
	CreatedAt *int64 `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateGlossaryResponse struct {
	*tchttp.BaseResponse
	Response *CreateGlossaryResponseParams `json:"Response"`
}

func (r *CreateGlossaryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlossaryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTokenPlanApiKeysRequestParams struct {
	// <p>Package ID. You can obtain it through the DescribeTokenPlanList API.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>API key name, up to 128 characters. If the number of API keys created exceeds 1, the actual name format is {ApiKeyName}-{serial number} (for example, mykey-1, mykey-2).</p>
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`

	// <p>Number of creations. Value range: 1–10.</p>
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>List of available models. If the package type is the enterprise edition professional package, this field is required. You can specify a Model or pass in "all". "all" means all models supported by the package are available for use. To specify specific models, pass in Model IDs. "all" and specific Model IDs cannot be specified at the same time. If the package type is the enterprise edition lite package, this field will be force overwritten to ["auto"] regardless of whether it is provided and what value is passed in.</p>
	AllowedModels []*string `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`

	// <p>Exclusive reserved quota. If not passed in, the value is `0`, which means no exclusive reserved quota is assigned to the API Key. Measurement units are as follows:</p><ul><li>If the package type is professional, the unit is point;</li><li>If the package type is lite, the unit is token.</li></ul>
	ExclusiveQuota *int64 `json:"ExclusiveQuota,omitnil,omitempty" name:"ExclusiveQuota"`

	// <p>Total credit limit. -1 means unlimited. It must be -1 or greater than or equal to the current ExclusiveQuota of the API Key. If not passed, no upper limit is set. The units are as follows:</p><ul><li>For the professional package type, the unit is points;</li><li>For the lite package type, the unit is tokens.</li></ul>
	TotalQuota *int64 `json:"TotalQuota,omitnil,omitempty" name:"TotalQuota"`

	// <p>TPM (Tokens Per Minute) limit. If not passed, the plan-level TPM is used. Must be >= 0 and <= the package TPM.</p>
	TPM *int64 `json:"TPM,omitnil,omitempty" name:"TPM"`

	// <p>IP allowlist. Supports IPv4 single address (for example, 1.2.3.4) and IPv4 CIDR (for example, 10.0.0.0/24) formats. Up to 50 entries, duplicates not allowed; IPv6 and IP range are not supported. If not passed or an empty array is passed, no restriction is applied. During batch creation, all APIKeys share the same allowlist.</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// <p>Whether to enable excess pay-as-you-go billing. The default value is false. Once enabled, if the APIKey usage reaches the total credit limit and the used model has pay-as-you-go billing enabled, it will automatically switch to pay-as-you-go billing mode. This part will be billed additionally based on the pay-as-you-go price of the used model. If not enabled, calls will report an error after the usage reaches the limit.</p>
	OverageEnabled *bool `json:"OverageEnabled,omitnil,omitempty" name:"OverageEnabled"`
}

type CreateTokenPlanApiKeysRequest struct {
	*tchttp.BaseRequest
	
	// <p>Package ID. You can obtain it through the DescribeTokenPlanList API.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>API key name, up to 128 characters. If the number of API keys created exceeds 1, the actual name format is {ApiKeyName}-{serial number} (for example, mykey-1, mykey-2).</p>
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`

	// <p>Number of creations. Value range: 1–10.</p>
	Count *int64 `json:"Count,omitnil,omitempty" name:"Count"`

	// <p>List of available models. If the package type is the enterprise edition professional package, this field is required. You can specify a Model or pass in "all". "all" means all models supported by the package are available for use. To specify specific models, pass in Model IDs. "all" and specific Model IDs cannot be specified at the same time. If the package type is the enterprise edition lite package, this field will be force overwritten to ["auto"] regardless of whether it is provided and what value is passed in.</p>
	AllowedModels []*string `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`

	// <p>Exclusive reserved quota. If not passed in, the value is `0`, which means no exclusive reserved quota is assigned to the API Key. Measurement units are as follows:</p><ul><li>If the package type is professional, the unit is point;</li><li>If the package type is lite, the unit is token.</li></ul>
	ExclusiveQuota *int64 `json:"ExclusiveQuota,omitnil,omitempty" name:"ExclusiveQuota"`

	// <p>Total credit limit. -1 means unlimited. It must be -1 or greater than or equal to the current ExclusiveQuota of the API Key. If not passed, no upper limit is set. The units are as follows:</p><ul><li>For the professional package type, the unit is points;</li><li>For the lite package type, the unit is tokens.</li></ul>
	TotalQuota *int64 `json:"TotalQuota,omitnil,omitempty" name:"TotalQuota"`

	// <p>TPM (Tokens Per Minute) limit. If not passed, the plan-level TPM is used. Must be >= 0 and <= the package TPM.</p>
	TPM *int64 `json:"TPM,omitnil,omitempty" name:"TPM"`

	// <p>IP allowlist. Supports IPv4 single address (for example, 1.2.3.4) and IPv4 CIDR (for example, 10.0.0.0/24) formats. Up to 50 entries, duplicates not allowed; IPv6 and IP range are not supported. If not passed or an empty array is passed, no restriction is applied. During batch creation, all APIKeys share the same allowlist.</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// <p>Whether to enable excess pay-as-you-go billing. The default value is false. Once enabled, if the APIKey usage reaches the total credit limit and the used model has pay-as-you-go billing enabled, it will automatically switch to pay-as-you-go billing mode. This part will be billed additionally based on the pay-as-you-go price of the used model. If not enabled, calls will report an error after the usage reaches the limit.</p>
	OverageEnabled *bool `json:"OverageEnabled,omitnil,omitempty" name:"OverageEnabled"`
}

func (r *CreateTokenPlanApiKeysRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTokenPlanApiKeysRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamId")
	delete(f, "ApiKeyName")
	delete(f, "Count")
	delete(f, "AllowedModels")
	delete(f, "ExclusiveQuota")
	delete(f, "TotalQuota")
	delete(f, "TPM")
	delete(f, "IpWhitelist")
	delete(f, "OverageEnabled")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateTokenPlanApiKeysRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTokenPlanApiKeysResponseParams struct {
	// <p>List of successfully created items.</p>
	Items []*CreateApiKeysResultItem `json:"Items,omitnil,omitempty" name:"Items"`

	// <p>Item list that failed to be created.</p>
	FailedItems []*BatchCreateFailedItem `json:"FailedItems,omitnil,omitempty" name:"FailedItems"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateTokenPlanApiKeysResponse struct {
	*tchttp.BaseResponse
	Response *CreateTokenPlanApiKeysResponseParams `json:"Response"`
}

func (r *CreateTokenPlanApiKeysResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTokenPlanApiKeysResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTokenPlanTeamOrderAndBuyRequestParams struct {
	// <p>Package type. Value: enterprise (enterprise edition professional package), enterprise-auto (enterprise edition lite package).</p>
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`

	// <p>Package name. It can only contain Chinese, letters, digits, underscores, and hyphens. It must start with a Chinese character or a letter and end with a Chinese character, letter, or digit. The length should be 2-50 characters.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// <p>Purchase duration. Unit: Month. It must be greater than 0, supporting 1 to 12 months.</p>
	TimeSpan *int64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// <p>Specification of the purchased package. If the package type is enterprise, the measurement unit is point; if the package type is enterprise-auto, the measurement unit is tokens.</p>
	CreditOrToken *int64 `json:"CreditOrToken,omitnil,omitempty" name:"CreditOrToken"`

	// <p>Whether to enable auto-renewal. Not enabled by default.</p>
	EnableAutoRenew *bool `json:"EnableAutoRenew,omitnil,omitempty" name:"EnableAutoRenew"`

	// <p>Existing package ID (if not empty, the renewal process is performed; if empty, a new purchase is performed)</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

type CreateTokenPlanTeamOrderAndBuyRequest struct {
	*tchttp.BaseRequest
	
	// <p>Package type. Value: enterprise (enterprise edition professional package), enterprise-auto (enterprise edition lite package).</p>
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`

	// <p>Package name. It can only contain Chinese, letters, digits, underscores, and hyphens. It must start with a Chinese character or a letter and end with a Chinese character, letter, or digit. The length should be 2-50 characters.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// <p>Purchase duration. Unit: Month. It must be greater than 0, supporting 1 to 12 months.</p>
	TimeSpan *int64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// <p>Specification of the purchased package. If the package type is enterprise, the measurement unit is point; if the package type is enterprise-auto, the measurement unit is tokens.</p>
	CreditOrToken *int64 `json:"CreditOrToken,omitnil,omitempty" name:"CreditOrToken"`

	// <p>Whether to enable auto-renewal. Not enabled by default.</p>
	EnableAutoRenew *bool `json:"EnableAutoRenew,omitnil,omitempty" name:"EnableAutoRenew"`

	// <p>Existing package ID (if not empty, the renewal process is performed; if empty, a new purchase is performed)</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

func (r *CreateTokenPlanTeamOrderAndBuyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTokenPlanTeamOrderAndBuyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProductType")
	delete(f, "TeamName")
	delete(f, "TimeSpan")
	delete(f, "CreditOrToken")
	delete(f, "EnableAutoRenew")
	delete(f, "TeamId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateTokenPlanTeamOrderAndBuyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTokenPlanTeamOrderAndBuyResponseParams struct {
	// <p>Tencent Cloud order ID. Used to associate all sub-orders under a purchase operation.</p>
	BigOrderId *string `json:"BigOrderId,omitnil,omitempty" name:"BigOrderId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateTokenPlanTeamOrderAndBuyResponse struct {
	*tchttp.BaseResponse
	Response *CreateTokenPlanTeamOrderAndBuyResponseParams `json:"Response"`
}

func (r *CreateTokenPlanTeamOrderAndBuyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTokenPlanTeamOrderAndBuyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteApiKeyRequestParams struct {
	// <p>API Key ID.</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>Platform type. Value: maas.</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`
}

type DeleteApiKeyRequest struct {
	*tchttp.BaseRequest
	
	// <p>API Key ID.</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>Platform type. Value: maas.</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`
}

func (r *DeleteApiKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteApiKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	delete(f, "Platform")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteApiKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteApiKeyResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *DeleteApiKeyResponseParams `json:"Response"`
}

func (r *DeleteApiKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEndpointRequestParams struct {

}

type DeleteEndpointRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DeleteEndpointRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEndpointRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteEndpointRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEndpointResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteEndpointResponse struct {
	*tchttp.BaseResponse
	Response *DeleteEndpointResponseParams `json:"Response"`
}

func (r *DeleteEndpointResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEndpointResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGlossaryEntriesRequestParams struct {
	// Termbase ID. You can obtain it through the DescribeGlossaries API.
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// Terminology entry list to be deleted. Up to 200 at a time.
	Entries []*DeleteGlossaryEntryInput `json:"Entries,omitnil,omitempty" name:"Entries"`
}

type DeleteGlossaryEntriesRequest struct {
	*tchttp.BaseRequest
	
	// Termbase ID. You can obtain it through the DescribeGlossaries API.
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// Terminology entry list to be deleted. Up to 200 at a time.
	Entries []*DeleteGlossaryEntryInput `json:"Entries,omitnil,omitempty" name:"Entries"`
}

func (r *DeleteGlossaryEntriesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlossaryEntriesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlossaryId")
	delete(f, "Entries")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGlossaryEntriesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGlossaryEntriesResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGlossaryEntriesResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGlossaryEntriesResponseParams `json:"Response"`
}

func (r *DeleteGlossaryEntriesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlossaryEntriesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteGlossaryEntryInput struct {
	// Term entry ID. You can obtain it through the DescribeGlossaryEntries API.
	EntryId *string `json:"EntryId,omitnil,omitempty" name:"EntryId"`
}

// Predefined struct for user
type DeleteGlossaryRequestParams struct {
	// Termbase ID. You can obtain it through the DescribeGlossaries API.
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`
}

type DeleteGlossaryRequest struct {
	*tchttp.BaseRequest
	
	// Termbase ID. You can obtain it through the DescribeGlossaries API.
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`
}

func (r *DeleteGlossaryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlossaryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlossaryId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGlossaryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGlossaryResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGlossaryResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGlossaryResponseParams `json:"Response"`
}

func (r *DeleteGlossaryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlossaryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTokenPlanApiKeyRequestParams struct {
	// API Key ID. You can obtain it through the DescribeTokenPlanApiKeyList API.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

type DeleteTokenPlanApiKeyRequest struct {
	*tchttp.BaseRequest
	
	// API Key ID. You can obtain it through the DescribeTokenPlanApiKeyList API.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

func (r *DeleteTokenPlanApiKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTokenPlanApiKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteTokenPlanApiKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTokenPlanApiKeyResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteTokenPlanApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *DeleteTokenPlanApiKeyResponseParams `json:"Response"`
}

func (r *DeleteTokenPlanApiKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTokenPlanApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiKeyListRequestParams struct {
	// Platform type. Currently supported value: maas.
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// Number of returned results. Default value: 20. Maximum value: 100.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Offset. Default value: 0.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Filter criteria list. Supported filter fields: apikeyId (API Key ID), apiKeyName (name), platform (platform type), status (status), bindType (binding type).
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// List of sorting conditions. Supported sorting fields: apiKeyName.
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

type DescribeApiKeyListRequest struct {
	*tchttp.BaseRequest
	
	// Platform type. Currently supported value: maas.
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// Number of returned results. Default value: 20. Maximum value: 100.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Offset. Default value: 0.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Filter criteria list. Supported filter fields: apikeyId (API Key ID), apiKeyName (name), platform (platform type), status (status), bindType (binding type).
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// List of sorting conditions. Supported sorting fields: apiKeyName.
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

func (r *DescribeApiKeyListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiKeyListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Platform")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	delete(f, "Sorts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApiKeyListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiKeyListResponseParams struct {
	// API key list.
	ApiKeySet []*ApiKeyDetail `json:"ApiKeySet,omitnil,omitempty" name:"ApiKeySet"`

	// Total number of eligible API keys.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApiKeyListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApiKeyListResponseParams `json:"Response"`
}

func (r *DescribeApiKeyListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiKeyListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiKeyRequestParams struct {
	// Platform type. Currently supported value: maas
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// API Key ID. Either this or ApiKey must be imported, with ApiKeyId prioritized.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// API key plaintext. Either this parameter or ApiKeyId must be passed in.
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`
}

type DescribeApiKeyRequest struct {
	*tchttp.BaseRequest
	
	// Platform type. Currently supported value: maas
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// API Key ID. Either this or ApiKey must be imported, with ApiKeyId prioritized.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// API key plaintext. Either this parameter or ApiKeyId must be passed in.
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`
}

func (r *DescribeApiKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Platform")
	delete(f, "ApiKeyId")
	delete(f, "ApiKey")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApiKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApiKeyResponseParams struct {
	// API Key ID.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// Name
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// API key value (plaintext).
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// Remarks.
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// Platform type. Enumerated values: maas
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// Root account.
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// Sub-account.
	SubUin *string `json:"SubUin,omitnil,omitempty" name:"SubUin"`

	// Status. Valid values: enable, disable.
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// Binding type. Valid values: all (all models and access points), model_all_endpoint_custom (all models + custom access points), model_custom_endpoint_all (custom models + all access points), model_custom_endpoint_custom (custom models + custom access points).
	BindType *string `json:"BindType,omitnil,omitempty" name:"BindType"`

	// Creation time. Format: YYYY-MM-DD HH:mm:ss.
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// Update time. Format: YYYY-MM-DD HH:mm:ss.
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// Application ID.
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// Whether it is editable. true means editable, false means non-editable.
	Editable *bool `json:"Editable,omitnil,omitempty" name:"Editable"`

	// List of bound resources. Distinguishes between endpoint and model types.
	BindingItems []*BindingItem `json:"BindingItems,omitnil,omitempty" name:"BindingItems"`

	// IP allowlist. IPv4 and CIDR formats are supported. An empty array indicates no IP restriction.
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// This field is empty when Platform is maas.
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// Token quota multidimensional information. This field is not returned if no quota is configured.
	QuotaSet []*QuotaInfo `json:"QuotaSet,omitnil,omitempty" name:"QuotaSet"`

	// Token quota status. An empty string means no quota package is configured. `active` means configured and currently available. `inactive` means configured but quota exhausted.
	QuotaStatus *string `json:"QuotaStatus,omitnil,omitempty" name:"QuotaStatus"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApiKeyResponseParams `json:"Response"`
}

func (r *DescribeApiKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEndpointRequestParams struct {
	// <p>Inference service ID. You can obtain it through the DescribeEndpointList API.</p>
	EndpointId *string `json:"EndpointId,omitnil,omitempty" name:"EndpointId"`
}

type DescribeEndpointRequest struct {
	*tchttp.BaseRequest
	
	// <p>Inference service ID. You can obtain it through the DescribeEndpointList API.</p>
	EndpointId *string `json:"EndpointId,omitnil,omitempty" name:"EndpointId"`
}

func (r *DescribeEndpointRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEndpointRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "EndpointId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEndpointRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEndpointResponseParams struct {
	// <p>Inference service detail.</p>
	Endpoint *EndpointDetail `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEndpointResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEndpointResponseParams `json:"Response"`
}

func (r *DescribeEndpointResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEndpointResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlossariesRequestParams struct {
	// Number of returned results. Default value: 20. Maximum value: 100.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Offset. Default value: 0.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Filter criteria list. Supported filter fields: GlossaryId (Termbase ID), Name (name), Source (source language code), Target (target language code).
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// List of sorting criteria. Supported sorting fields: CreatedTime (creation time) and UpdatedTime (update time).
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

type DescribeGlossariesRequest struct {
	*tchttp.BaseRequest
	
	// Number of returned results. Default value: 20. Maximum value: 100.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Offset. Default value: 0.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Filter criteria list. Supported filter fields: GlossaryId (Termbase ID), Name (name), Source (source language code), Target (target language code).
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// List of sorting criteria. Supported sorting fields: CreatedTime (creation time) and UpdatedTime (update time).
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

func (r *DescribeGlossariesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlossariesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	delete(f, "Sorts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGlossariesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlossariesResponseParams struct {
	// Terminology repository list.
	Items []*GlossaryItem `json:"Items,omitnil,omitempty" name:"Items"`

	// Total number of eligible terminology databases.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// Current page.
	Current *int64 `json:"Current,omitnil,omitempty" name:"Current"`

	// Size per page.
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGlossariesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGlossariesResponseParams `json:"Response"`
}

func (r *DescribeGlossariesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlossariesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlossaryEntriesRequestParams struct {
	// Termbase ID. You can obtain it through the DescribeGlossaries API.
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// Page number. Default value: 1.
	Page *int64 `json:"Page,omitnil,omitempty" name:"Page"`

	// Size per page. Default value: 20. Maximum value: 200.
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

type DescribeGlossaryEntriesRequest struct {
	*tchttp.BaseRequest
	
	// Termbase ID. You can obtain it through the DescribeGlossaries API.
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// Page number. Default value: 1.
	Page *int64 `json:"Page,omitnil,omitempty" name:"Page"`

	// Size per page. Default value: 20. Maximum value: 200.
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`
}

func (r *DescribeGlossaryEntriesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlossaryEntriesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlossaryId")
	delete(f, "Page")
	delete(f, "PageSize")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGlossaryEntriesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlossaryEntriesResponseParams struct {
	// Terminology entry list.
	Entries []*GlossaryEntryItem `json:"Entries,omitnil,omitempty" name:"Entries"`

	// Total number of eligible terminology entries.
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// Current page.
	Page *int64 `json:"Page,omitnil,omitempty" name:"Page"`

	// Size per page.
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGlossaryEntriesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGlossaryEntriesResponseParams `json:"Response"`
}

func (r *DescribeGlossaryEntriesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlossaryEntriesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelCapabilityListRequestParams struct {
	// <p>API source. Value: Model (model plaza), ApiKey (inference service). Default value: Model.</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>Model ID. If not passed, query all capabilities. If passed, query the capability of the specified model. You can obtain it through the DescribeModelList API.</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>Number of returned results. Default value: 20. Maximum value: 100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Offset. Default value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Filter criteria list. Supported filter field: CapabilityName.</p>
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Sorting criteria list.</p>
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

type DescribeModelCapabilityListRequest struct {
	*tchttp.BaseRequest
	
	// <p>API source. Value: Model (model plaza), ApiKey (inference service). Default value: Model.</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>Model ID. If not passed, query all capabilities. If passed, query the capability of the specified model. You can obtain it through the DescribeModelList API.</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>Number of returned results. Default value: 20. Maximum value: 100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Offset. Default value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Filter criteria list. Supported filter field: CapabilityName.</p>
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Sorting criteria list.</p>
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

func (r *DescribeModelCapabilityListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelCapabilityListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Source")
	delete(f, "ModelId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	delete(f, "Sorts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeModelCapabilityListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelCapabilityListResponseParams struct {
	// <p>Ability list.</p>
	CapabilitySet []*ModelCapability `json:"CapabilitySet,omitnil,omitempty" name:"CapabilitySet"`

	// <p>Total number of eligible capacities.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeModelCapabilityListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeModelCapabilityListResponseParams `json:"Response"`
}

func (r *DescribeModelCapabilityListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelCapabilityListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelEndpointListRequestParams struct {
	// <p>Offset, starts from 0. Default value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Number of results per page. Default value: 20. Maximum value: 100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Filter criteria list. Supported filter fields: Status (status, parameter value ACTIVE/INACTIVE), ChargeType (billing mode, parameter value FREE/TOKEN), RequestSource (create source, parameter value MC/GW), ModelName (model name), ModelId (model ID), PaymentEnabled (whether postpaid mode is enabled, parameter value true/false).</p>
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>List of sorting conditions. Supported sorting fields: CreatedTime, UpdatedTime. The default sorting rule is used when not specified.</p>
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

type DescribeModelEndpointListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Offset, starts from 0. Default value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Number of results per page. Default value: 20. Maximum value: 100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Filter criteria list. Supported filter fields: Status (status, parameter value ACTIVE/INACTIVE), ChargeType (billing mode, parameter value FREE/TOKEN), RequestSource (create source, parameter value MC/GW), ModelName (model name), ModelId (model ID), PaymentEnabled (whether postpaid mode is enabled, parameter value true/false).</p>
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>List of sorting conditions. Supported sorting fields: CreatedTime, UpdatedTime. The default sorting rule is used when not specified.</p>
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

func (r *DescribeModelEndpointListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelEndpointListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "Sorts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeModelEndpointListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelEndpointListResponseParams struct {
	// <p>Model access point list.</p>
	ModelEndpointSet []*ModelEndpointView `json:"ModelEndpointSet,omitnil,omitempty" name:"ModelEndpointSet"`

	// <p>Total number of qualified instances.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeModelEndpointListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeModelEndpointListResponseParams `json:"Response"`
}

func (r *DescribeModelEndpointListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelEndpointListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelListRequestParams struct {
	// <p>Model ID list. Supports up to 10, duplicates not supported.</p>
	ModelIds []*string `json:"ModelIds,omitnil,omitempty" name:"ModelIds"`

	// <p>Model name list. A maximum of 10, duplicates not supported.</p>
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// <p>Model type list, filter models of the specified type. A maximum of 10, no support for duplicates. Values: Text, Vision, Multimodal, Speech, Embedding.</p>
	ModelTypes []*string `json:"ModelTypes,omitnil,omitempty" name:"ModelTypes"`

	// <p>Model tag</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>Number of returned results. Default value: 20. Maximum value: 100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Offset. Default value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeModelListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Model ID list. Supports up to 10, duplicates not supported.</p>
	ModelIds []*string `json:"ModelIds,omitnil,omitempty" name:"ModelIds"`

	// <p>Model name list. A maximum of 10, duplicates not supported.</p>
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// <p>Model type list, filter models of the specified type. A maximum of 10, no support for duplicates. Values: Text, Vision, Multimodal, Speech, Embedding.</p>
	ModelTypes []*string `json:"ModelTypes,omitnil,omitempty" name:"ModelTypes"`

	// <p>Model tag</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>Number of returned results. Default value: 20. Maximum value: 100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Offset. Default value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeModelListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ModelIds")
	delete(f, "ModelNames")
	delete(f, "ModelTypes")
	delete(f, "Tags")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeModelListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelListResponseParams struct {
	// <p>Model list.</p>
	ModelSet []*Model `json:"ModelSet,omitnil,omitempty" name:"ModelSet"`

	// <p>Total number of eligible models.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeModelListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeModelListResponseParams `json:"Response"`
}

func (r *DescribeModelListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelQuotaRequestParams struct {
	// <p>Model ID. You can obtain it through DescribeModelList.</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`
}

type DescribeModelQuotaRequest struct {
	*tchttp.BaseRequest
	
	// <p>Model ID. You can obtain it through DescribeModelList.</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`
}

func (r *DescribeModelQuotaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelQuotaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ModelId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeModelQuotaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeModelQuotaResponseParams struct {
	// <p>Model ID.</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>TPM limit (Tokens Per Minute). This field will not be returned if the model has no quota configured.</p>
	TPMLimit *int64 `json:"TPMLimit,omitnil,omitempty" name:"TPMLimit"`

	// <p>RPM limit (Request Per Minute). This field will not be returned if the model has no quota configured.</p>
	RPMLimit *int64 `json:"RPMLimit,omitnil,omitempty" name:"RPMLimit"`

	// <p>TPM assurance package input quota</p>
	TPMInputQuotaLimit *int64 `json:"TPMInputQuotaLimit,omitnil,omitempty" name:"TPMInputQuotaLimit"`

	// <p>TPM assurance package output quota</p>
	TPMOutputQuotaLimit *int64 `json:"TPMOutputQuotaLimit,omitnil,omitempty" name:"TPMOutputQuotaLimit"`

	// <p>TPM reserved input quota</p>
	TPMInputReserveLimit *int64 `json:"TPMInputReserveLimit,omitnil,omitempty" name:"TPMInputReserveLimit"`

	// <p>TPM reservation output quota</p>
	TPMOutputReserveLimit *int64 `json:"TPMOutputReserveLimit,omitnil,omitempty" name:"TPMOutputReserveLimit"`

	// <p>TPM reservation postpaid input quota</p>
	TPMInputReservePostPaidLimit *int64 `json:"TPMInputReservePostPaidLimit,omitnil,omitempty" name:"TPMInputReservePostPaidLimit"`

	// <p>TPM reservation postpaid output quota</p>
	TPMOutputReservePostPaidLimit *int64 `json:"TPMOutputReservePostPaidLimit,omitnil,omitempty" name:"TPMOutputReservePostPaidLimit"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeModelQuotaResponse struct {
	*tchttp.BaseResponse
	Response *DescribeModelQuotaResponseParams `json:"Response"`
}

func (r *DescribeModelQuotaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeModelQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanApiKeyListRequestParams struct {
	// Package ID. You can obtain it through the DescribeTokenPlanList API.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Offset of paginated query. Default value: 0.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of results returned by paging query. Default value: 20. Maximum value: 100.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Paginate the list of query filter criteria. Supported filter fields: ApiKeyId (API Key ID), Name (API Key name), Status (whether the API Key is available), StopReason (reason for disabling the API Key), UseStatus (API Key user-side switch).
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// Paginate the list of sorting criteria. Supported sorting fields: CreatedAt (creation time) and UpdatedAt (update time). By default, results are sorted by CreatedAt in descending order.
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

type DescribeTokenPlanApiKeyListRequest struct {
	*tchttp.BaseRequest
	
	// Package ID. You can obtain it through the DescribeTokenPlanList API.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Offset of paginated query. Default value: 0.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of results returned by paging query. Default value: 20. Maximum value: 100.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Paginate the list of query filter criteria. Supported filter fields: ApiKeyId (API Key ID), Name (API Key name), Status (whether the API Key is available), StopReason (reason for disabling the API Key), UseStatus (API Key user-side switch).
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// Paginate the list of sorting criteria. Supported sorting fields: CreatedAt (creation time) and UpdatedAt (update time). By default, results are sorted by CreatedAt in descending order.
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

func (r *DescribeTokenPlanApiKeyListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanApiKeyListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "Sorts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTokenPlanApiKeyListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanApiKeyListResponseParams struct {
	// API Key list.
	ApiKeySet []*TokenPlanApiKeyListItem `json:"ApiKeySet,omitnil,omitempty" name:"ApiKeySet"`

	// Total number of API Keys.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTokenPlanApiKeyListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTokenPlanApiKeyListResponseParams `json:"Response"`
}

func (r *DescribeTokenPlanApiKeyListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanApiKeyListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanApiKeyRequestParams struct {
	// API Key ID. You can obtain it through the DescribeTokenPlanApiKeyList API.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

type DescribeTokenPlanApiKeyRequest struct {
	*tchttp.BaseRequest
	
	// API Key ID. You can obtain it through the DescribeTokenPlanApiKeyList API.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

func (r *DescribeTokenPlanApiKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanApiKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTokenPlanApiKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanApiKeyResponseParams struct {
	// API Key details.
	ApiKey *TokenPlanApiKeyInfo `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// API Key limit and usage information.
	Balance *SubPackageBalance `json:"Balance,omitnil,omitempty" name:"Balance"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTokenPlanApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTokenPlanApiKeyResponseParams `json:"Response"`
}

func (r *DescribeTokenPlanApiKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanApiKeySecretRequestParams struct {
	// API Key ID. You can obtain it through the DescribeTokenPlanApiKeyList API.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

type DescribeTokenPlanApiKeySecretRequest struct {
	*tchttp.BaseRequest
	
	// API Key ID. You can obtain it through the DescribeTokenPlanApiKeyList API.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

func (r *DescribeTokenPlanApiKeySecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanApiKeySecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTokenPlanApiKeySecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanApiKeySecretResponseParams struct {
	// APIKey ID.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// APIKey key value (plaintext). Keep it safe.
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTokenPlanApiKeySecretResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTokenPlanApiKeySecretResponseParams `json:"Response"`
}

func (r *DescribeTokenPlanApiKeySecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanApiKeySecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanApiKeyUsageDetailRequestParams struct {

}

type DescribeTokenPlanApiKeyUsageDetailRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeTokenPlanApiKeyUsageDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanApiKeyUsageDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTokenPlanApiKeyUsageDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanApiKeyUsageDetailResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTokenPlanApiKeyUsageDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTokenPlanApiKeyUsageDetailResponseParams `json:"Response"`
}

func (r *DescribeTokenPlanApiKeyUsageDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanApiKeyUsageDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanListRequestParams struct {
	// Offset of paginated query. Default value: 0.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of results returned by paging query. Default value: 20. Maximum value: 100.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Paginate the query filter criteria list. Supported filter fields: TeamId (Package ID), Name (package name), StopReason (disable reason), ProductType (package type).
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// List of sorting criteria. Supported sorting fields: CreatedAt (creation time) and UpdatedAt (update time). By default, results are sorted by CreatedAt in descending order.
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

type DescribeTokenPlanListRequest struct {
	*tchttp.BaseRequest
	
	// Offset of paginated query. Default value: 0.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of results returned by paging query. Default value: 20. Maximum value: 100.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Paginate the query filter criteria list. Supported filter fields: TeamId (Package ID), Name (package name), StopReason (disable reason), ProductType (package type).
	Filters []*RequestFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// List of sorting criteria. Supported sorting fields: CreatedAt (creation time) and UpdatedAt (update time). By default, results are sorted by CreatedAt in descending order.
	Sorts []*RequestSort `json:"Sorts,omitnil,omitempty" name:"Sorts"`
}

func (r *DescribeTokenPlanListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "Sorts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTokenPlanListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanListResponseParams struct {
	// List of package options.
	TokenPlanSet []*TokenPlanListItem `json:"TokenPlanSet,omitnil,omitempty" name:"TokenPlanSet"`

	// Total number of packages.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTokenPlanListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTokenPlanListResponseParams `json:"Response"`
}

func (r *DescribeTokenPlanListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanPersonalPackageRequestParams struct {
	// <p>Product type. Parameter values: personal (personal edition), personal-hunyuan (personal edition Hunyuan).</p>
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`
}

type DescribeTokenPlanPersonalPackageRequest struct {
	*tchttp.BaseRequest
	
	// <p>Product type. Parameter values: personal (personal edition), personal-hunyuan (personal edition Hunyuan).</p>
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`
}

func (r *DescribeTokenPlanPersonalPackageRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanPersonalPackageRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProductType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTokenPlanPersonalPackageRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanPersonalPackageResponseParams struct {
	// <p>Product type.</p>
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`

	// <p>Package status. Valid values: active, processing, failed, isolated, destroyed, used_up, stopped, unpurchased.</p>
	PackageStatus *string `json:"PackageStatus,omitnil,omitempty" name:"PackageStatus"`

	// <p>Billing resource ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Total quota.</p>
	TotalCredits *string `json:"TotalCredits,omitnil,omitempty" name:"TotalCredits"`

	// <p>Used quota.</p>
	TotalUsed *string `json:"TotalUsed,omitnil,omitempty" name:"TotalUsed"`

	// <p>Single period limit.</p>
	CycleCredits *string `json:"CycleCredits,omitnil,omitempty" name:"CycleCredits"`

	// <p>Total number of periods.</p>
	TotalCycles *int64 `json:"TotalCycles,omitnil,omitempty" name:"TotalCycles"`

	// <p>Serial number in the current cycle.</p>
	CurrentCycle *int64 `json:"CurrentCycle,omitnil,omitempty" name:"CurrentCycle"`

	// <p>Remaining cycles.</p>
	RemainCycles *int64 `json:"RemainCycles,omitnil,omitempty" name:"RemainCycles"`

	// <p>Package activation time in ISO 8601 format.</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Package expiration time in ISO 8601 format.</p>
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>Expiration date in the current cycle, in ISO 8601 format.</p>
	PeriodEndDate *string `json:"PeriodEndDate,omitnil,omitempty" name:"PeriodEndDate"`

	// <p>Auto-renewal flag. Value: 0 (not enabled), 1 (enabled).</p>
	AutoRenewFlag *int64 `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`

	// <p>Number of output tokens</p><p>Unit: tokens</p>
	OutputToken *int64 `json:"OutputToken,omitnil,omitempty" name:"OutputToken"`

	// <p>Number of input tokens</p><p>Unit: token</p>
	InputToken *int64 `json:"InputToken,omitnil,omitempty" name:"InputToken"`

	// <p>Cache hit token count</p><p>Unit: token</p>
	CacheToken *int64 `json:"CacheToken,omitnil,omitempty" name:"CacheToken"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTokenPlanPersonalPackageResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTokenPlanPersonalPackageResponseParams `json:"Response"`
}

func (r *DescribeTokenPlanPersonalPackageResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanPersonalPackageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanRequestParams struct {
	// Package ID. You can obtain it through the DescribeTokenPlanList API.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

type DescribeTokenPlanRequest struct {
	*tchttp.BaseRequest
	
	// Package ID. You can obtain it through the DescribeTokenPlanList API.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

func (r *DescribeTokenPlanRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTokenPlanRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTokenPlanResponseParams struct {
	// Package ID
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Package name.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// Root account APP ID.
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// Main account UIN.
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// Status. Valid values: enable, disable.
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// Disablement reason. Value: NORMAL, ISOLATED, FROZEN, EXHAUSTED, DESTROYED.
	StopReason *string `json:"StopReason,omitnil,omitempty" name:"StopReason"`

	// Maximum number of API Keys that can be created.
	ApiKeyMax *int64 `json:"ApiKeyMax,omitnil,omitempty" name:"ApiKeyMax"`

	// Cloud billing prepaid resource package ID.
	PrepayResourceID *string `json:"PrepayResourceID,omitnil,omitempty" name:"PrepayResourceID"`

	// Creator. Packages created by a sub-account show the sub-account UIN.
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// Creation time.
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// Update time.
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`

	// Basic information of the package.
	PackageInfo *TokenPlanPackageInfo `json:"PackageInfo,omitnil,omitempty" name:"PackageInfo"`

	// Auto-renewal flag. Value: 0 (manual renewal), 1 (auto renewal), 2 (no automatic renewal). It is not returned if not bound to a prepaid resource.
	AutoRenewFlag *int64 `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`

	// Current number of created API Keys.
	ApiKeyCount *int64 `json:"ApiKeyCount,omitnil,omitempty" name:"ApiKeyCount"`

	// Token usage details in the current cycle
	TokenSummary *TokenSummary `json:"TokenSummary,omitnil,omitempty" name:"TokenSummary"`

	// Package type. Values: enterprise (Enterprise Professional package), enterprise-auto (Enterprise Light package)
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTokenPlanResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTokenPlanResponseParams `json:"Response"`
}

func (r *DescribeTokenPlanResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTokenPlanResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUsageRankListRequestParams struct {
	// <p>Statistical dimension. Values: apikey (statistics by APIKey), endpoint (statistics by access point), model (statistics by model).</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// <p>Start time (inclusive interval), in RFC3339 format.</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time (open interval) in RFC3339 format. The maximum span from StartTime is 90 days.</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Metric family switch field.</p><ul><li>tokens (default): Token consumption (statistics=sum), supports Dimension = apikey/endpoint/model</li><li>search: Online search call count (statistics=sum), only supports Dimension = model</li><li>apikey_usage: APIKey anchored usage statistics (unfolded by model or access point under an APIKey) (statistics=sum), supports Dimension = endpoint/model</li><li>Other values return InvalidParameter.</li></ul>
	MetricType *string `json:"MetricType,omitnil,omitempty" name:"MetricType"`

	// <p>Anchor object, used to narrow down the statistical scope "within which specific object". Required when MetricType is apikey_usage.<br>For whether/how to use Anchor for each MetricType, see the MetricType field description.</p>
	Anchor *string `json:"Anchor,omitnil,omitempty" name:"Anchor"`

	// <p>Dimension filtering value. An empty string indicates querying all objects; a non-empty string indicates querying only the specified single object (for example, a designated APIKey ID). Maximum 256 characters.</p>
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// <p>Statistical granularity (seconds). Value: 60, 300, 3600, 86400. Must not be less than the lower limit corresponding to the span: span ≤ 1 day → 60; 1–5 days → 300; 5–10 days → 3600; &gt; 10 days → 86400. Used only when ShowAll=false.</p>
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>Pagination starting point, starting from 0, default 0. Ignore timing when ShowAll=true. Page size fixed as 10.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Whether to return full result.</p><ul><li>false (default): Return TopList in pages by Offset (10 items per page). Each object contains <br>Series time series points for drawing curves.</li><li>true: Ignore Offset and return the full object list without Series (CSV export scenario).</li></ul>
	ShowAll *bool `json:"ShowAll,omitnil,omitempty" name:"ShowAll"`

	// <p>Sorting index key (selectable). For specific values, see MetricKeys in the response. If empty, sort in descending order by <code>MetricKeys[0]</code> (TotalToken for tokens/apikey_usage family, SearchRequestCount for search family). Illegal value returns InvalidParameter.</p>
	SortKey *string `json:"SortKey,omitnil,omitempty" name:"SortKey"`
}

type DescribeUsageRankListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Statistical dimension. Values: apikey (statistics by APIKey), endpoint (statistics by access point), model (statistics by model).</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// <p>Start time (inclusive interval), in RFC3339 format.</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time (open interval) in RFC3339 format. The maximum span from StartTime is 90 days.</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Metric family switch field.</p><ul><li>tokens (default): Token consumption (statistics=sum), supports Dimension = apikey/endpoint/model</li><li>search: Online search call count (statistics=sum), only supports Dimension = model</li><li>apikey_usage: APIKey anchored usage statistics (unfolded by model or access point under an APIKey) (statistics=sum), supports Dimension = endpoint/model</li><li>Other values return InvalidParameter.</li></ul>
	MetricType *string `json:"MetricType,omitnil,omitempty" name:"MetricType"`

	// <p>Anchor object, used to narrow down the statistical scope "within which specific object". Required when MetricType is apikey_usage.<br>For whether/how to use Anchor for each MetricType, see the MetricType field description.</p>
	Anchor *string `json:"Anchor,omitnil,omitempty" name:"Anchor"`

	// <p>Dimension filtering value. An empty string indicates querying all objects; a non-empty string indicates querying only the specified single object (for example, a designated APIKey ID). Maximum 256 characters.</p>
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// <p>Statistical granularity (seconds). Value: 60, 300, 3600, 86400. Must not be less than the lower limit corresponding to the span: span ≤ 1 day → 60; 1–5 days → 300; 5–10 days → 3600; &gt; 10 days → 86400. Used only when ShowAll=false.</p>
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>Pagination starting point, starting from 0, default 0. Ignore timing when ShowAll=true. Page size fixed as 10.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Whether to return full result.</p><ul><li>false (default): Return TopList in pages by Offset (10 items per page). Each object contains <br>Series time series points for drawing curves.</li><li>true: Ignore Offset and return the full object list without Series (CSV export scenario).</li></ul>
	ShowAll *bool `json:"ShowAll,omitnil,omitempty" name:"ShowAll"`

	// <p>Sorting index key (selectable). For specific values, see MetricKeys in the response. If empty, sort in descending order by <code>MetricKeys[0]</code> (TotalToken for tokens/apikey_usage family, SearchRequestCount for search family). Illegal value returns InvalidParameter.</p>
	SortKey *string `json:"SortKey,omitnil,omitempty" name:"SortKey"`
}

func (r *DescribeUsageRankListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUsageRankListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Dimension")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "MetricType")
	delete(f, "Anchor")
	delete(f, "Target")
	delete(f, "Period")
	delete(f, "Offset")
	delete(f, "ShowAll")
	delete(f, "SortKey")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUsageRankListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUsageRankListResponseParams struct {
	// <p>Statistical dimension of the backfill request.</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// <p>Metrics family of the backfill request: The value is the same as the input parameter MetricType (tokens / search / apikey_usage)</p><p>Enumeration values:</p><ul><li>tokens: tokens</li></ul>
	MetricType *string `json:"MetricType,omitnil,omitempty" name:"MetricType"`

	// <p>List of metric keys actually included in Stats / Series / PageStats / TotalStats in this response, case-sensitive by MetricType:<br>tokens=[TotalToken, InputTotalToken, OutputTotalToken, CacheTotalToken]<br>search=[SearchRequestCount,SearchCount]<br>apikey_usage=[TotalToken, InputTotalToken, OutputTotalToken, CacheTotalToken, RequestCount, RequestFailCount]</p>
	MetricKeys []*string `json:"MetricKeys,omitnil,omitempty" name:"MetricKeys"`

	// <p>View (data source)</p>
	ViewName *string `json:"ViewName,omitnil,omitempty" name:"ViewName"`

	// <p>Statistical granularity (in seconds) of the backfill request. It is 0 when ShowAll=true.</p>
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// <p>Backfill the start time of the request.</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time of the backfill request.</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Total number of objects.</p>
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>Backfill the pagination starting point of the request. It is 0 when ShowAll=true.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Page size. It is always 10. When ShowAll=true, it is Total.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Timestamp sequence corresponding to the Series array (Unix seconds). Empty array when ShowAll=true.</p>
	Timestamps []*int64 `json:"Timestamps,omitnil,omitempty" name:"Timestamps"`

	// <p>Object ranking list, sorted by SortKey in descending order. When ShowAll=false, it shows 10 objects on the current page (including Series); when ShowAll=true, it shows all objects (excluding Series, for CSV export).</p>
	TopList []*UsageRankItem `json:"TopList,omitnil,omitempty" name:"TopList"`

	// <p>Pagination statistics result</p>
	PageStats *UsageStats `json:"PageStats,omitnil,omitempty" name:"PageStats"`

	// <p>Total statistics result</p>
	TotalStats *UsageStats `json:"TotalStats,omitnil,omitempty" name:"TotalStats"`

	// <p>Sorting index key</p>
	SortKey *string `json:"SortKey,omitnil,omitempty" name:"SortKey"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUsageRankListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUsageRankListResponseParams `json:"Response"`
}

func (r *DescribeUsageRankListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUsageRankListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EndpointDetail struct {
	// <p>Inference service ID.</p>
	EndpointId *string `json:"EndpointId,omitnil,omitempty" name:"EndpointId"`

	// <p>Affiliated enterprise Space ID.</p>
	WorkspaceId *string `json:"WorkspaceId,omitnil,omitempty" name:"WorkspaceId"`

	// <p>Original inference service ID when unfolded across spaces; same as EndpointId when not unfolded.</p>
	OriginEndpointId *string `json:"OriginEndpointId,omitnil,omitempty" name:"OriginEndpointId"`

	// <p>Service name.</p>
	EndpointName *string `json:"EndpointName,omitnil,omitempty" name:"EndpointName"`

	// <p>Model name.</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>Model ID.</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>Status. Valid values: ACTIVE (in use), INACTIVE (stopping).</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Service type. Parameter Value: TEXT_GENERATION (text generation), IMAGE_GENERATION (image generation), VIDEO_GENERATION (video generation).</p>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>Billing mode. Value: FREE (FREE trial), TOKEN (billing by TOKEN)</p><p>Enumeration values:</p><ul><li>FREE: FREE trial</li><li>TOKEN: billing by TOKEN</li></ul>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>Whether paid billing is enabled. true means the paid resource package is enabled, and false means use only the free quota.</p>
	PaymentEnabled *bool `json:"PaymentEnabled,omitnil,omitempty" name:"PaymentEnabled"`

	// <p>Billing detail info, JSON format string. Different ChargeType corresponds to different JSON structures:</p><ul><li>Free quota info (may be included in all types): {&quot;FreeQuota&quot;: {&quot;TotalQuota&quot;: 200, &quot;UsedQuota&quot;: 56, &quot;UsagePercent&quot;: 28, &quot;ExpireTime&quot;: &quot;2026-06-15T00:00:00Z&quot;}}</li><li>TPM type additionally includes: {&quot;Tpm&quot;: {&quot;TpmInputLimit&quot;: 1000, &quot;TpmOutputLimit&quot;: 1000}}</li><li>Other types: reserved for expansion.</li></ul>
	ChargeDetail *string `json:"ChargeDetail,omitnil,omitempty" name:"ChargeDetail"`

	// <p>Stop reason. It is returned when the status is INACTIVE. Value: FREE_QUOTA_EXHAUSTED (free quota exhausted), NO_FREE_PACKAGE (no available free package), INSUFFICIENT_BALANCE (insufficient balance, format: INSUFFICIENT_BALANCE:&lt;resource ID to be paid&gt;), BILLING_ISOLATED (account arrears isolation), INTERNAL_ERROR (internal error). When the value is INSUFFICIENT_BALANCE, the TPM package resource ID to be paid is attached after the colon. The frontend can guide users to go to the corresponding order page to complete payment.</p>
	StopReason *string `json:"StopReason,omitnil,omitempty" name:"StopReason"`

	// <p>TPM (tokens per minute traffic throttling). If not set individually for the inference service, falls back to the default TPM value of the associated model.</p>
	TPM *int64 `json:"TPM,omitnil,omitempty" name:"TPM"`

	// <p>Automatic quota adjustment</p>
	AutoAdjustQuota *int64 `json:"AutoAdjustQuota,omitnil,omitempty" name:"AutoAdjustQuota"`

	// <p>RPM (traffic throttling by request count per minute). If no individual setting is configured for the inference service, the default RPM value of the associated model is used.</p>
	RPM *int64 `json:"RPM,omitnil,omitempty" name:"RPM"`

	// <p>Model status</p><p>Enumeration values:</p><ul><li>online: online</li><li>pre-offline: pre-offline</li><li>discontinued: stop new purchases</li><li>maintenance: maintenance</li><li>offline: offline</li></ul>
	ModelStatus *string `json:"ModelStatus,omitnil,omitempty" name:"ModelStatus"`

	// <p>Whether to participate in nighttime discounts. true means the access point participates in nighttime period discount pricing, and false means it does not.</p>
	NightDiscountEnabled *bool `json:"NightDiscountEnabled,omitnil,omitempty" name:"NightDiscountEnabled"`
}

type GlossaryEntryInput struct {
	// Terminology of the source language. Maximum length: 1000 characters.
	SourceTerm *string `json:"SourceTerm,omitnil,omitempty" name:"SourceTerm"`

	// Terminology of the target language. Maximum length: 1000 characters.
	TargetTerm *string `json:"TargetTerm,omitnil,omitempty" name:"TargetTerm"`
}

type GlossaryEntryItem struct {
	// Terminology entry ID.
	EntryId *string `json:"EntryId,omitnil,omitempty" name:"EntryId"`

	// Terminology in the source language.
	SourceTerm *string `json:"SourceTerm,omitnil,omitempty" name:"SourceTerm"`

	// Terminology in the target language.
	TargetTerm *string `json:"TargetTerm,omitnil,omitempty" name:"TargetTerm"`

	// Update time. Unix timestamp (ms).
	UpdatedAt *int64 `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`
}

type GlossaryItem struct {
	// Termbase ID.
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// Termbase name.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// Terminology repository description.
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// Source language code.
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// Target language code.
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// Creation time.
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// Update time.
	UpdatedTime *string `json:"UpdatedTime,omitnil,omitempty" name:"UpdatedTime"`
}

type Model struct {
	// <p>Model name.</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>Model ID.</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>Model id alias list</p>
	ExtraModelIds []*string `json:"ExtraModelIds,omitnil,omitempty" name:"ExtraModelIds"`

	// <p>Model display name.</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>Model description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Model overview.</p>
	Summary *string `json:"Summary,omitnil,omitempty" name:"Summary"`

	// <p>Model type. Parameter values: Text, Vision, Multimodal, Speech, Embedding.</p><p>Enumeration values:</p><ul><li>Text: language model</li><li>Vision: vision model</li><li>Multimodal: multimodal model</li></ul>
	ModelType *string `json:"ModelType,omitnil,omitempty" name:"ModelType"`

	// <p>Model brand.</p>
	Brand *string `json:"Brand,omitnil,omitempty" name:"Brand"`

	// <p>Model icon.</p>
	ModelImage *ModelImage `json:"ModelImage,omitnil,omitempty" name:"ModelImage"`

	// <p>Model provider.</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Model provider details of markdown native content</p>
	ProviderIntroduction *string `json:"ProviderIntroduction,omitnil,omitempty" name:"ProviderIntroduction"`

	// <p>Model status. Value: online, offline.</p><p>Enumeration values:</p><ul><li>online: online</li><li>pre-offline: pre-offline</li><li>discontinued: stop new purchases</li><li>maintenance: maintaining</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Tag list.</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>Billing information list.</p>
	ModelChargingInfo []*ModelChargingInfo `json:"ModelChargingInfo,omitnil,omitempty" name:"ModelChargingInfo"`

	// <p>Model specification.</p>
	ModelSpec *ModelSpec `json:"ModelSpec,omitnil,omitempty" name:"ModelSpec"`

	// <p>Release time.</p>
	ReleaseAt *string `json:"ReleaseAt,omitnil,omitempty" name:"ReleaseAt"`

	// <p>Recommended sequence. A smaller value indicates a higher position.</p>
	RecommendWeight *int64 `json:"RecommendWeight,omitnil,omitempty" name:"RecommendWeight"`

	// <p>Model access information, including the availability configuration of the model in each site and region. If empty, it means no regional information is configured and the model is unavailable.</p>
	ModelAccessInfo *ModelAccessInfo `json:"ModelAccessInfo,omitnil,omitempty" name:"ModelAccessInfo"`

	// <p>Trial package information.</p>
	FreeTrialInfo *ModelFreeTrialInfo `json:"FreeTrialInfo,omitnil,omitempty" name:"FreeTrialInfo"`

	// <p>Model decommissioning time. When Status=pre-offline, the model decommissioning time will be configured.</p>
	OfflineAt *string `json:"OfflineAt,omitnil,omitempty" name:"OfflineAt"`

	// <p>Cessation of purchase time</p>
	DiscontinuedAt *string `json:"DiscontinuedAt,omitnil,omitempty" name:"DiscontinuedAt"`
}

type ModelAccessInfo struct {
	// List of regional availability for each site. If empty, it means no regional information is configured and the model is unavailable.
	ModelSiteRegions []*ModelSiteRegion `json:"ModelSiteRegions,omitnil,omitempty" name:"ModelSiteRegions"`
}

type ModelCapability struct {
	// <p>Capability flag.</p><p>Enumeration values:</p><ul><li>DeepThink: Deep thinking</li><li>StructOutput: Structured output</li><li>WebSearch: Online search</li><li>FunctionCall: Function Calling</li><li>InputText: Text input</li><li>InputImage: Image input</li><li>InputVideo: Video input</li><li>InputAudio: Audio input</li><li>Input3DModelFile: 3D model file input</li><li>InputFile: File input</li><li>OutputText: Text output</li><li>OutputImage: Image output</li><li>OutputVideo: Video output</li><li>OutputAudio: Audio output</li><li>Output3DModelFile: 3D model file output</li><li>CompletionsAPI: Completions API</li><li>AnthropicAPI: Anthropic API</li><li>ResponsesAPI: Response API</li></ul>
	CapabilityName *string `json:"CapabilityName,omitnil,omitempty" name:"CapabilityName"`

	// <p>Capacity value.</p><p>Enumeration values:</p><ul><li>true: support</li></ul>
	CapabilityValue *string `json:"CapabilityValue,omitnil,omitempty" name:"CapabilityValue"`

	// <p>Capacity display name.</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>Capability description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type ModelChargingInfo struct {
	// Billing type. Valid values: Uniform (unified billing), Tiered (tiered billing).
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// Billing item name. For tiered billing, it indicates the interval flag. For unified billing, it is empty.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// Billing scenario, used to distinguish billing for different features of the same product.
	Scenario *string `json:"Scenario,omitnil,omitempty" name:"Scenario"`

	// Billing entry list. The sequence is the frontend display order.
	ChargingItems []*ModelChargingItem `json:"ChargingItems,omitnil,omitempty" name:"ChargingItems"`

	// Billing unit. Values: TOKEN, COUNT, CREDIT, PICTURE.
	ChargeUnit *string `json:"ChargeUnit,omitnil,omitempty" name:"ChargeUnit"`

	// Billing reference link.
	Reference *string `json:"Reference,omitnil,omitempty" name:"Reference"`
}

type ModelChargingItem struct {
	// <p>Price dimension flag. Values: Input, Output, Cache, Thinking, BatchInput, BatchOutput, BatchCache, ImageInput, ImageOutput, Search.</p>
	PriceName *string `json:"PriceName,omitnil,omitempty" name:"PriceName"`


	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>Price value.</p>
	Price *string `json:"Price,omitnil,omitempty" name:"Price"`

	// <p>Price unit. The backend directly provides text in the current language (for example, CNY/million tokens, CNY/image, points/time).</p>
	PriceUnit *string `json:"PriceUnit,omitnil,omitempty" name:"PriceUnit"`

	// <p>Peak price. Being empty indicates no peak pricing</p>
	PeakPrice *string `json:"PeakPrice,omitnil,omitempty" name:"PeakPrice"`

	// <p>Specifications description. For example, vision/speech models have values (such as with reference video 540P, image-to-video first frame 720P, action control 1080P, audio - unspecified timbre). Other models are empty.</p>
	Specification *string `json:"Specification,omitnil,omitempty" name:"Specification"`

	// <p>Token amount description. For example, vision/speech models have a value (such as 62,500 Tokens for the first second, and 15,625 Tokens per second subsequently), while other models are empty.</p>
	Usage *string `json:"Usage,omitnil,omitempty" name:"Usage"`

	// <p>Reference/estimated charge description. For example, vision/speech models have values (such as 0.625 CNY for the first second, 0.15625 CNY for each subsequent second). Other models are empty.</p>
	ReferencePrice *string `json:"ReferencePrice,omitnil,omitempty" name:"ReferencePrice"`
}

type ModelEndpointView struct {
	// <p>Inference service ID. The default gateway creation ID is identical to the model ID; console custom inference services start with ep-.</p>
	EndpointId *string `json:"EndpointId,omitnil,omitempty" name:"EndpointId"`

	// <p>Inference service name. It is the same as ModelId when inactive.</p>
	EndpointName *string `json:"EndpointName,omitnil,omitempty" name:"EndpointName"`

	// <p>Model ID.</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>Model id alias list</p>
	ExtraModelIds []*string `json:"ExtraModelIds,omitnil,omitempty" name:"ExtraModelIds"`

	// <p>Model name.</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>Status. Valid values: ACTIVE (running), INACTIVE (stopped).</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Model status</p><p>Enumeration values:</p><ul><li>online: online</li><li>pre-offline: pre-offline</li><li>discontinued: stop new purchases</li><li>maintenance: maintaining</li><li>offline: offline</li></ul>
	ModelStatus *string `json:"ModelStatus,omitnil,omitempty" name:"ModelStatus"`

	// <p>Model billing unit (model dimension attribute, different from billing mode ChargeType). Values: TOKEN, COUNT, CREDIT, PICTURE. Empty when inactive.</p>
	ModelChargeUnit *string `json:"ModelChargeUnit,omitnil,omitempty" name:"ModelChargeUnit"`

	// <p>Service type. Fixed as TEXT_GENERATION (text generation).</p>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>Billing mode. Parameter Value: FREE (FREE trial), TOKEN (billing by TOKEN). Empty when inactive.</p>
	ChargeType *string `json:"ChargeType,omitnil,omitempty" name:"ChargeType"`

	// <p>Whether postpaid mode is enabled. true means enabled, and false means not enabled. false when inactive.</p>
	PaymentEnabled *bool `json:"PaymentEnabled,omitnil,omitempty" name:"PaymentEnabled"`

	// <p>Billing detailed information, JSON format string, including free quota amount and other information. Empty when inactive.</p>
	ChargeDetail *string `json:"ChargeDetail,omitnil,omitempty" name:"ChargeDetail"`

	// <p>Stop reason. Returned when the status is INACTIVE. Values: FREE_QUOTA_EXHAUSTED (free quota exhausted), NO_FREE_PACKAGE (no available free package), INSUFFICIENT_BALANCE (insufficient balance), BILLING_ISOLATED (account arrears isolation), INTERNAL_ERROR (internal error).</p>
	StopReason *string `json:"StopReason,omitnil,omitempty" name:"StopReason"`

	// <p>rpm limit of the inference service. If not set, it is shown based on the model-dimensional rpm limit.</p>
	RPM *int64 `json:"RPM,omitnil,omitempty" name:"RPM"`

	// <p>tpm limit of the inference service. If not set, it is shown based on the model dimension tpm limit.</p>
	TPM *int64 `json:"TPM,omitnil,omitempty" name:"TPM"`

	// <p>Model icon.</p>
	ModelImage *ModelImage `json:"ModelImage,omitnil,omitempty" name:"ModelImage"`

	// <p>Model decommissioning time. When Status=pre-offline, the model decommissioning time will be configured.</p>
	OfflineAt *string `json:"OfflineAt,omitnil,omitempty" name:"OfflineAt"`

	// <p>Cessation of purchase time</p>
	DiscontinuedAt *string `json:"DiscontinuedAt,omitnil,omitempty" name:"DiscontinuedAt"`

	// <p>Whether to participate in nighttime discounts. true means the access point participates in nighttime period discount pricing, and false means it does not.</p>
	NightDiscountEnabled *bool `json:"NightDiscountEnabled,omitnil,omitempty" name:"NightDiscountEnabled"`
}

type ModelFreeTrialInfo struct {
	// Recommended sequence. A smaller value indicates a higher position. If empty, the default model weight is used.
	RecommendWeight *int64 `json:"RecommendWeight,omitnil,omitempty" name:"RecommendWeight"`

	// Experience package capacity.
	CapacitySize *int64 `json:"CapacitySize,omitnil,omitempty" name:"CapacitySize"`

	// Capacity unit. Value: token.
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// Validity period in days (for example, 90 days). Being empty indicates no deadline.
	ValidityDays *int64 `json:"ValidityDays,omitnil,omitempty" name:"ValidityDays"`
}

type ModelImage struct {
	// Icon URL.
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`
}

type ModelSiteRegion struct {
	// Site identifier. Values: domestic (domestic site), international (international site).
	Site *string `json:"Site,omitnil,omitempty" name:"Site"`

	// List of available regions under this site, following Tencent Cloud standard region codes (for example, ap-guangzhou, ap-beijing, ap-singapore, na-siliconvalley). An empty array means no available regions for this site.
	Regions []*string `json:"Regions,omitnil,omitempty" name:"Regions"`
}

type ModelSpec struct {
	// Tokens processed Per Minute.
	TPM *string `json:"TPM,omitnil,omitempty" name:"TPM"`

	// Queries Per Minute.
	QPM *string `json:"QPM,omitnil,omitempty" name:"QPM"`

	// Maximum input Token length.
	MaxInputToken *string `json:"MaxInputToken,omitnil,omitempty" name:"MaxInputToken"`

	// Maximum output Token length.
	MaxOutputToken *string `json:"MaxOutputToken,omitnil,omitempty" name:"MaxOutputToken"`

	// Context window length.
	ContextLength *string `json:"ContextLength,omitnil,omitempty" name:"ContextLength"`

	// Number of concurrencies.
	Concurrency *string `json:"Concurrency,omitnil,omitempty" name:"Concurrency"`

	// Input requirement description.
	InputDescription *string `json:"InputDescription,omitnil,omitempty" name:"InputDescription"`
}

// Predefined struct for user
type ModifyApiKeyBindingsRequestParams struct {
	// API Key ID.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// Platform type. Value: maas.
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// Binding type. Valid values: all (all models and access points), model_all_endpoint_custom (all models + custom access points), model_custom_endpoint_all (custom models + all access points), model_custom_endpoint_custom (custom models + custom access points).
	BindType *string `json:"BindType,omitnil,omitempty" name:"BindType"`

	// List of models or service bindings of the API key after modification
	Bindings []*BindingItem `json:"Bindings,omitnil,omitempty" name:"Bindings"`
}

type ModifyApiKeyBindingsRequest struct {
	*tchttp.BaseRequest
	
	// API Key ID.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// Platform type. Value: maas.
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// Binding type. Valid values: all (all models and access points), model_all_endpoint_custom (all models + custom access points), model_custom_endpoint_all (custom models + all access points), model_custom_endpoint_custom (custom models + custom access points).
	BindType *string `json:"BindType,omitnil,omitempty" name:"BindType"`

	// List of models or service bindings of the API key after modification
	Bindings []*BindingItem `json:"Bindings,omitnil,omitempty" name:"Bindings"`
}

func (r *ModifyApiKeyBindingsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiKeyBindingsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	delete(f, "Platform")
	delete(f, "BindType")
	delete(f, "Bindings")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyApiKeyBindingsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApiKeyBindingsResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyApiKeyBindingsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyApiKeyBindingsResponseParams `json:"Response"`
}

func (r *ModifyApiKeyBindingsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiKeyBindingsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApiKeyInfoRequestParams struct {
	// <p>API Key ID.</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>Platform type. Value: maas.</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>API key name. Maximum 128 characters. Not passing it means no modification.</p>
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`

	// <p>Remarks.</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>IP allowlist. Supports IPv4 (for example, 1.2.3.4) and CIDR (for example, 10.0.0.0/24) formats. IPv6 is not currently supported. Up to 50 entries, duplicates not supported. Pass an empty array to clear the allowlist (no IP limit). If not passed, no modification is made.</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// <p>[To modify the quota, the QuotaDesired parameter is recommended] Desired state of Token quota. Optional. If not passed, no modification is made. Passing an empty array means clearing. It is mutually exclusive with the Quotas (Token quota configuration) field and cannot be passed at the same time.</p>
	QuotasDesired []*QuotasDesired `json:"QuotasDesired,omitnil,omitempty" name:"QuotasDesired"`
}

type ModifyApiKeyInfoRequest struct {
	*tchttp.BaseRequest
	
	// <p>API Key ID.</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>Platform type. Value: maas.</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>API key name. Maximum 128 characters. Not passing it means no modification.</p>
	ApiKeyName *string `json:"ApiKeyName,omitnil,omitempty" name:"ApiKeyName"`

	// <p>Remarks.</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>IP allowlist. Supports IPv4 (for example, 1.2.3.4) and CIDR (for example, 10.0.0.0/24) formats. IPv6 is not currently supported. Up to 50 entries, duplicates not supported. Pass an empty array to clear the allowlist (no IP limit). If not passed, no modification is made.</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`

	// <p>[To modify the quota, the QuotaDesired parameter is recommended] Desired state of Token quota. Optional. If not passed, no modification is made. Passing an empty array means clearing. It is mutually exclusive with the Quotas (Token quota configuration) field and cannot be passed at the same time.</p>
	QuotasDesired []*QuotasDesired `json:"QuotasDesired,omitnil,omitempty" name:"QuotasDesired"`
}

func (r *ModifyApiKeyInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiKeyInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	delete(f, "Platform")
	delete(f, "ApiKeyName")
	delete(f, "Remark")
	delete(f, "IpWhitelist")
	delete(f, "QuotasDesired")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyApiKeyInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApiKeyInfoResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyApiKeyInfoResponse struct {
	*tchttp.BaseResponse
	Response *ModifyApiKeyInfoResponseParams `json:"Response"`
}

func (r *ModifyApiKeyInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiKeyInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApiKeyStatusRequestParams struct {
	// <p>API Key ID.</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>Platform type. Value: maas.</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>Status. Valid values: enable, disable.</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyApiKeyStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>API Key ID.</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>Platform type. Value: maas.</p>
	Platform *string `json:"Platform,omitnil,omitempty" name:"Platform"`

	// <p>Status. Valid values: enable, disable.</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyApiKeyStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiKeyStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	delete(f, "Platform")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyApiKeyStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApiKeyStatusResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyApiKeyStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyApiKeyStatusResponseParams `json:"Response"`
}

func (r *ModifyApiKeyStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApiKeyStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGlossaryEntriesRequestParams struct {
	// Termbase ID. You can obtain it through the DescribeGlossaries API.
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// Terminology entry list. Up to 200 at a time.
	Entries []*ModifyGlossaryEntryInput `json:"Entries,omitnil,omitempty" name:"Entries"`
}

type ModifyGlossaryEntriesRequest struct {
	*tchttp.BaseRequest
	
	// Termbase ID. You can obtain it through the DescribeGlossaries API.
	GlossaryId *string `json:"GlossaryId,omitnil,omitempty" name:"GlossaryId"`

	// Terminology entry list. Up to 200 at a time.
	Entries []*ModifyGlossaryEntryInput `json:"Entries,omitnil,omitempty" name:"Entries"`
}

func (r *ModifyGlossaryEntriesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGlossaryEntriesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GlossaryId")
	delete(f, "Entries")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyGlossaryEntriesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGlossaryEntriesResponseParams struct {
	// List of terminology entries after modification.
	Entries []*GlossaryEntryItem `json:"Entries,omitnil,omitempty" name:"Entries"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyGlossaryEntriesResponse struct {
	*tchttp.BaseResponse
	Response *ModifyGlossaryEntriesResponseParams `json:"Response"`
}

func (r *ModifyGlossaryEntriesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGlossaryEntriesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyGlossaryEntryInput struct {
	// Term entry ID. You can obtain it through the DescribeGlossaryEntries API.
	EntryId *string `json:"EntryId,omitnil,omitempty" name:"EntryId"`

	// Terminology of the source language. Maximum length: 1000 characters. If not specified, it remains unchanged.
	SourceTerm *string `json:"SourceTerm,omitnil,omitempty" name:"SourceTerm"`

	// Terminology of the target language. Maximum length: 1000 characters. If not passed, it remains unchanged.
	TargetTerm *string `json:"TargetTerm,omitnil,omitempty" name:"TargetTerm"`
}

// Predefined struct for user
type ModifyTokenPlanApiKeyRequestParams struct {
	// <p>API Key ID.</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>List of available models. If not provided, no modification is made.</p><ul><li><p>If the package type is the enterprise edition professional package:<br>1) Pass in "all": use all models supported by the package.<br>2) Pass in a Model ID: specify a specific model. "all" and specific Model IDs cannot be specified at the same time.</p></li><li><p>If the package type is the enterprise edition lite package, this parameter is not allowed.</p></li></ul>
	AllowedModels []*string `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`

	// <p>Exclusive limit. If not passed, no modification will be made. Measurement units:</p><ul><li>If the package type is professional, the measurement unit is point;</li><li>If the package type is enterprise-auto, the measurement unit is token.</li></ul>
	ExclusiveQuota *int64 `json:"ExclusiveQuota,omitnil,omitempty" name:"ExclusiveQuota"`

	// <p>Total credit limit. -1 means unlimited. It must be -1 or greater than or equal to the current ExclusiveQuota of the API Key. If not passed, no modification is made. Measurement units are as follows:</p><ul><li>If the package type is professional, the measurement unit is point;</li><li>If the package type is enterprise-auto, the measurement unit is token.</li></ul>
	TotalQuota *int64 `json:"TotalQuota,omitnil,omitempty" name:"TotalQuota"`

	// <p>Whether to enable the API Key. Values: enable (enable), disable (disable). If not passed, no modification is made.</p>
	UseStatus *string `json:"UseStatus,omitnil,omitempty" name:"UseStatus"`

	// <p>TPM (Tokens Per Minute) limit. If not passed, no modification will be made. Must be >= 0 and <= the package TPM.</p>
	TPM *int64 `json:"TPM,omitnil,omitempty" name:"TPM"`

	// <p>IP allowlist. If not passed, no modification is made. An empty array means clearing (no IP restriction). A non-empty array means overwriting. IPv4 single addresses (for example, 1.2.3.4) and IPv4 CIDR (for example, 10.0.0.0/24) formats are supported, with up to 50 entries. The name must be unique. IPv6 and IP ranges are not supported.</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`
}

type ModifyTokenPlanApiKeyRequest struct {
	*tchttp.BaseRequest
	
	// <p>API Key ID.</p>
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// <p>List of available models. If not provided, no modification is made.</p><ul><li><p>If the package type is the enterprise edition professional package:<br>1) Pass in "all": use all models supported by the package.<br>2) Pass in a Model ID: specify a specific model. "all" and specific Model IDs cannot be specified at the same time.</p></li><li><p>If the package type is the enterprise edition lite package, this parameter is not allowed.</p></li></ul>
	AllowedModels []*string `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`

	// <p>Exclusive limit. If not passed, no modification will be made. Measurement units:</p><ul><li>If the package type is professional, the measurement unit is point;</li><li>If the package type is enterprise-auto, the measurement unit is token.</li></ul>
	ExclusiveQuota *int64 `json:"ExclusiveQuota,omitnil,omitempty" name:"ExclusiveQuota"`

	// <p>Total credit limit. -1 means unlimited. It must be -1 or greater than or equal to the current ExclusiveQuota of the API Key. If not passed, no modification is made. Measurement units are as follows:</p><ul><li>If the package type is professional, the measurement unit is point;</li><li>If the package type is enterprise-auto, the measurement unit is token.</li></ul>
	TotalQuota *int64 `json:"TotalQuota,omitnil,omitempty" name:"TotalQuota"`

	// <p>Whether to enable the API Key. Values: enable (enable), disable (disable). If not passed, no modification is made.</p>
	UseStatus *string `json:"UseStatus,omitnil,omitempty" name:"UseStatus"`

	// <p>TPM (Tokens Per Minute) limit. If not passed, no modification will be made. Must be >= 0 and <= the package TPM.</p>
	TPM *int64 `json:"TPM,omitnil,omitempty" name:"TPM"`

	// <p>IP allowlist. If not passed, no modification is made. An empty array means clearing (no IP restriction). A non-empty array means overwriting. IPv4 single addresses (for example, 1.2.3.4) and IPv4 CIDR (for example, 10.0.0.0/24) formats are supported, with up to 50 entries. The name must be unique. IPv6 and IP ranges are not supported.</p>
	IpWhitelist []*string `json:"IpWhitelist,omitnil,omitempty" name:"IpWhitelist"`
}

func (r *ModifyTokenPlanApiKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyTokenPlanApiKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	delete(f, "AllowedModels")
	delete(f, "ExclusiveQuota")
	delete(f, "TotalQuota")
	delete(f, "UseStatus")
	delete(f, "TPM")
	delete(f, "IpWhitelist")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyTokenPlanApiKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyTokenPlanApiKeyResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyTokenPlanApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *ModifyTokenPlanApiKeyResponseParams `json:"Response"`
}

func (r *ModifyTokenPlanApiKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyTokenPlanApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyTokenPlanApiKeySecretRequestParams struct {
	// API Key ID. You can obtain it through the DescribeTokenPlanApiKeyList API.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

type ModifyTokenPlanApiKeySecretRequest struct {
	*tchttp.BaseRequest
	
	// API Key ID. You can obtain it through the DescribeTokenPlanApiKeyList API.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`
}

func (r *ModifyTokenPlanApiKeySecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyTokenPlanApiKeySecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApiKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyTokenPlanApiKeySecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyTokenPlanApiKeySecretResponseParams struct {
	// API Key ID.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// Key version after resetting.
	KeyVersion *int64 `json:"KeyVersion,omitnil,omitempty" name:"KeyVersion"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyTokenPlanApiKeySecretResponse struct {
	*tchttp.BaseResponse
	Response *ModifyTokenPlanApiKeySecretResponseParams `json:"Response"`
}

func (r *ModifyTokenPlanApiKeySecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyTokenPlanApiKeySecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type QuotaCreateItem struct {
	// <p>Quota cycle. Value: d (by day), m (by month), lifetime (total quota, no reset).</p>
	CycleUnit *string `json:"CycleUnit,omitnil,omitempty" name:"CycleUnit"`

	// <p>Dimensional current quota total amount (number of tokens) cannot be greater than 10 trillion. Use a string to avoid precision loss for large numbers.</p>
	CycleCredits *string `json:"CycleCredits,omitnil,omitempty" name:"CycleCredits"`

	// <p>Monthly quota start date. Selectable when CycleUnit is m. Value range: 1-31. Default: 1. For shorter months (for example, February), the downstream automatically uses the last day of the month.</p>
	MonthStartDay *int64 `json:"MonthStartDay,omitnil,omitempty" name:"MonthStartDay"`
}

type QuotaInfo struct {
	// Quota package ID.
	PkgId *string `json:"PkgId,omitnil,omitempty" name:"PkgId"`

	// Quota package status. Value: 1 (normal), 3 (exhausted), 4 (terminated).
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// Quota cycle. Value: d (by day), m (by month), lifetime (total quota, no reset).
	CycleUnit *string `json:"CycleUnit,omitnil,omitempty" name:"CycleUnit"`

	// Dimensional quota for the current period (total number of tokens). Use a string to avoid precision loss for large numbers.
	CycleCredits *string `json:"CycleCredits,omitnil,omitempty" name:"CycleCredits"`

	// Used amount in the current period for the dimension (number of tokens). Use a string to avoid precision loss for large numbers.
	CycleUsed *string `json:"CycleUsed,omitnil,omitempty" name:"CycleUsed"`

	// Quota effective start time.
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// Quota expiration time.
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`
}

type QuotasDesired struct {
	// <p>Quota cycle, required. Value: d (by day), m (by month), lifetime (total quota).</p>
	CycleUnit *string `json:"CycleUnit,omitnil,omitempty" name:"CycleUnit"`

	// <p>Single period limit (number of tokens), required, cannot be greater than 10 trillion. Use a string to avoid precision loss for large numbers. If the same dimension is different from the current one, it is deemed as an upgrade/downgrade.</p>
	CycleCredits *string `json:"CycleCredits,omitnil,omitempty" name:"CycleCredits"`

	// <p>Monthly quota start date. Selectable when CycleUnit=m, 1-31, default 1. For shorter months (for example, February), the downstream automatically uses the last day of the month. If a monthly quota package already exists, updating the monthly start date is deemed as a period window switch. The old package will be deleted and a new package added, and the cumulative quota will reset</p>
	MonthStartDay *int64 `json:"MonthStartDay,omitnil,omitempty" name:"MonthStartDay"`
}

// Predefined struct for user
type RenewTokenPlanTeamOrderRequestParams struct {
	// Package ID. You can obtain it through the DescribeTokenPlanList API.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Renewal duration. Unit: month. Must be greater than 0.
	TimeSpan *int64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`
}

type RenewTokenPlanTeamOrderRequest struct {
	*tchttp.BaseRequest
	
	// Package ID. You can obtain it through the DescribeTokenPlanList API.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Renewal duration. Unit: month. Must be greater than 0.
	TimeSpan *int64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`
}

func (r *RenewTokenPlanTeamOrderRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RenewTokenPlanTeamOrderRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamId")
	delete(f, "TimeSpan")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RenewTokenPlanTeamOrderRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RenewTokenPlanTeamOrderResponseParams struct {
	// Tencent Cloud order ID. Used to associate all sub-orders under a renewal operation.
	BigOrderId *string `json:"BigOrderId,omitnil,omitempty" name:"BigOrderId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RenewTokenPlanTeamOrderResponse struct {
	*tchttp.BaseResponse
	Response *RenewTokenPlanTeamOrderResponseParams `json:"Response"`
}

func (r *RenewTokenPlanTeamOrderResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RenewTokenPlanTeamOrderResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RequestFilter struct {
	// Filter field name.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// Filter operator. Values: EXACT (exact match), FUZZY (fuzzy matching), NOT (exclusion).
	Op *string `json:"Op,omitnil,omitempty" name:"Op"`

	// Filter value list. A maximum of 10 supported.
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type RequestSort struct {
	// Sorting field name.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// Sorting order. Value: `ASC` (ascending) or `DESC` (descending).
	Order *string `json:"Order,omitnil,omitempty" name:"Order"`
}

type SubPackageBalance struct {
	// <p>Exclusive limit. Measurement units are as follows:</p><ul><li>If the package type is professional, the measurement unit is point;</li><li>If the package type is enterprise-auto, the measurement unit is token.</li></ul>
	ExclusiveQuota *string `json:"ExclusiveQuota,omitnil,omitempty" name:"ExclusiveQuota"`

	// <p>Used amount of the dedicated limit. The measurement units are as follows:</p><ul><li>If the package type is professional, the measurement unit is point;</li><li>If the package type is lite, the measurement unit is token.</li></ul>
	ExclusiveUsed *string `json:"ExclusiveUsed,omitnil,omitempty" name:"ExclusiveUsed"`

	// <p>Remaining exclusive quota. Units are as follows:</p><ul><li>For the Professional package type, the unit is points;</li><li>For the Light package type, the unit is tokens.</li></ul>
	ExclusiveRemain *string `json:"ExclusiveRemain,omitnil,omitempty" name:"ExclusiveRemain"`

	// <p>Shared quota limit. -1 means unlimited. Measurement units are as follows:</p><ul><li>If the package type is professional, the measurement unit is point;</li><li>If the package type is enterprise-auto, the measurement unit is token.</li></ul>
	SharedQuota *string `json:"SharedQuota,omitnil,omitempty" name:"SharedQuota"`

	// <p>Used amount of the shared quota. The measurement units are as follows:</p><ul><li>If the package type is professional, the measurement unit is point;</li><li>If the package type is lite, the measurement unit is token.</li></ul>
	SharedUsed *string `json:"SharedUsed,omitnil,omitempty" name:"SharedUsed"`

	// <p>Remaining shared quota. Units are as follows:</p><ul><li>For the Professional package type, the unit is points;</li><li>For the Light package type, the unit is tokens.</li></ul>
	SharedRemain *string `json:"SharedRemain,omitnil,omitempty" name:"SharedRemain"`

	// <p>Total used capacity in the current cycle: exclusive_used + shared_used + overflow_used</p>
	TotalUsed *string `json:"TotalUsed,omitnil,omitempty" name:"TotalUsed"`

	// <p>API Key quota package status. Value: 0 (normal), 1 (exhausted).</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type TokenPlanApiKeyInfo struct {
	// API Key ID.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// API Key secret key value (masked).
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// API Key name.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// Bundle ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Account APP ID.
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// Main account UIN.
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// API Key available model list (JSON array string).
	AllowedModels *string `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`

	// Whether the API Key is available. Values: enable (enable), disable (disable).
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// Reason for disabling the API Key. Valid values: NORMAL (normal, default value), QUOTA_EXHAUSTED (API Key quota package exhausted), ABNORMAL (exception, human intervention required)
	StopReason *string `json:"StopReason,omitnil,omitempty" name:"StopReason"`

	// User-side switch. Valid values: enable, disable.
	UseStatus *string `json:"UseStatus,omitnil,omitempty" name:"UseStatus"`

	// Key version.
	KeyVersion *int64 `json:"KeyVersion,omitnil,omitempty" name:"KeyVersion"`

	// Last reset time (ISO 8601).
	LastRotatedAt *string `json:"LastRotatedAt,omitnil,omitempty" name:"LastRotatedAt"`

	// Creator. If it is created by a sub-account, this value is the sub-account UIN.
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// Creation time.
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// Update time.
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`

	// TPM limit (Tokens Per Minute).
	TPM *int64 `json:"TPM,omitnil,omitempty" name:"TPM"`

	// Package type. Values: enterprise (Enterprise Professional package), enterprise-auto (Enterprise Light package)
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`
}

type TokenPlanApiKeyListItem struct {
	// API Key ID.
	ApiKeyId *string `json:"ApiKeyId,omitnil,omitempty" name:"ApiKeyId"`

	// API Key secret key value (masking).
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// API Key name.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// Bundle ID
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Account APP ID.
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// Main account UIN. Maximum 128 characters.
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// API Key available model list (JSON array string).
	AllowedModels *string `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`

	// Whether the API Key is available. Values: enable (enable), disable (disable).
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// Reason for disabling the API Key. Value: NORMAL (normal, default value), QUOTA_EXHAUSTED (API Key quota package exhausted), ABNORMAL (abnormal, requires human intervention)
	StopReason *string `json:"StopReason,omitnil,omitempty" name:"StopReason"`

	// User-side switch. Valid values: enable, disable.
	UseStatus *string `json:"UseStatus,omitnil,omitempty" name:"UseStatus"`

	// Key version.
	KeyVersion *int64 `json:"KeyVersion,omitnil,omitempty" name:"KeyVersion"`

	// Last reset time (ISO 8601).
	LastRotatedAt *string `json:"LastRotatedAt,omitnil,omitempty" name:"LastRotatedAt"`

	// Creator. If it is created by a sub-account, this value is the sub-account UIN.
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// Creation time.
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// Update time.
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`

	// API Key limit usage information
	Balance *SubPackageBalance `json:"Balance,omitnil,omitempty" name:"Balance"`

	// Package type. Values: enterprise (Enterprise Professional package), enterprise-auto (Enterprise Light package).
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`
}

type TokenPlanListItem struct {
	// <p>Package ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Package type. Values: enterprise (Enterprise Professional package), enterprise-auto (Enterprise Light package)</p>
	ProductType *string `json:"ProductType,omitnil,omitempty" name:"ProductType"`

	// <p>Package name. Maximum 128 characters.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Account APP ID.</p>
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>Main account UIN.</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>Package status. Valid values: enable, disable.</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Reason for package disablement. Value: NORMAL, ISOLATED, FROZEN, EXHAUSTED, DESTROYED</p>
	StopReason *string `json:"StopReason,omitnil,omitempty" name:"StopReason"`

	// <p>Maximum number of API Keys that can be created.</p>
	ApiKeyMax *int64 `json:"ApiKeyMax,omitnil,omitempty" name:"ApiKeyMax"`

	// <p>Number of API Keys currently created</p>
	ApiKeyCount *int64 `json:"ApiKeyCount,omitnil,omitempty" name:"ApiKeyCount"`

	// <p>Cloud billing prepaid resource package ID.</p>
	PrepayResourceID *string `json:"PrepayResourceID,omitnil,omitempty" name:"PrepayResourceID"`

	// <p>Creator. If the package is created by a sub-account, this value is the sub-account UIN.</p>
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>Creation time.</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>Update time.</p>
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`

	// <p>Basic information of the package.</p>
	PackageInfo *TokenPlanPackageInfo `json:"PackageInfo,omitnil,omitempty" name:"PackageInfo"`

	// <p>Whether to enable auto-renewal. Value: 0 (not enabled), 1 (enabled)</p>
	AutoRenewFlag *int64 `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`
}

type TokenPlanPackageInfo struct {
	// Total quota. The unit varies by package type: credits (Enterprise Edition Professional), tokens (Enterprise Edition auto).
	TotalQuota *string `json:"TotalQuota,omitnil,omitempty" name:"TotalQuota"`

	// Total used quota. The unit varies by package type: credits (enterprise edition professional package), tokens (enterprise edition auto package)
	TotalUsed *string `json:"TotalUsed,omitnil,omitempty" name:"TotalUsed"`

	// Total number of periods.
	TotalCycles *int64 `json:"TotalCycles,omitnil,omitempty" name:"TotalCycles"`

	// Period unit. Value: month
	CycleUnit *string `json:"CycleUnit,omitnil,omitempty" name:"CycleUnit"`

	// Package effective time.
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// Package expiration time.
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// Allocated quota for dedicated pool. The unit varies by package type: credits (enterprise edition professional package), tokens (enterprise edition auto package)
	ExclusiveAllocated *string `json:"ExclusiveAllocated,omitnil,omitempty" name:"ExclusiveAllocated"`

	// Used credit of the dedicated pool. The unit varies based on the package type: credits for the enterprise professional package, and tokens for the enterprise auto package.
	ExclusiveUsed *string `json:"ExclusiveUsed,omitnil,omitempty" name:"ExclusiveUsed"`

	// Total shared pool quota. The measurement unit varies based on the package type: credits (enterprise edition professional package), tokens (enterprise edition auto package).
	SharedPool *string `json:"SharedPool,omitnil,omitempty" name:"SharedPool"`

	// Shared used credit. The unit varies by package type: credits (enterprise edition professional package), tokens (enterprise edition auto package)
	SharedUsed *string `json:"SharedUsed,omitnil,omitempty" name:"SharedUsed"`

	// Current quota. The unit is determined by the package type: credits for the Enterprise Professional package and tokens for the Enterprise auto package.
	CycleQuota *string `json:"CycleQuota,omitnil,omitempty" name:"CycleQuota"`

	// Current cycle.
	CurrentCycle *int64 `json:"CurrentCycle,omitnil,omitempty" name:"CurrentCycle"`

	// Remaining cycle.
	RemainCycles *int64 `json:"RemainCycles,omitnil,omitempty" name:"RemainCycles"`
}

type TokenSummary struct {
	// Package serial number of the current billing cycle
	CycleSeq *int64 `json:"CycleSeq,omitnil,omitempty" name:"CycleSeq"`

	// Package billing cycle start time (RFC3339)
	CycleStartTime *string `json:"CycleStartTime,omitnil,omitempty" name:"CycleStartTime"`

	// Package billing cycle end time (RFC3339)
	CycleEndTime *string `json:"CycleEndTime,omitnil,omitempty" name:"CycleEndTime"`

	// Summary list of tokens grouped by billing item
	BillingItems []*TokenSummaryBillingItem `json:"BillingItems,omitnil,omitempty" name:"BillingItems"`
}

type TokenSummaryBillingItem struct {
	// Billing item. Values: input (input Token), output (output Token), cache (cache Token), call_count (call count).
	BillingItem *string `json:"BillingItem,omitnil,omitempty" name:"BillingItem"`

	// Aggregated raw usage of this billing item during a period. Unit: tokens.
	TotalQty *int64 `json:"TotalQty,omitnil,omitempty" name:"TotalQty"`
}

// Predefined struct for user
type UpgradeTokenPlanTeamOrderRequestParams struct {
	// Package ID. You can obtain it through the DescribeTokenPlanList API.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Limit of the new specification after upgrade. For the enterprise package type, it refers to the point limit. For the enterprise-auto package type, it refers to the Token count. Must be greater than the current limit.
	NewCreditOrToken *int64 `json:"NewCreditOrToken,omitnil,omitempty" name:"NewCreditOrToken"`
}

type UpgradeTokenPlanTeamOrderRequest struct {
	*tchttp.BaseRequest
	
	// Package ID. You can obtain it through the DescribeTokenPlanList API.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Limit of the new specification after upgrade. For the enterprise package type, it refers to the point limit. For the enterprise-auto package type, it refers to the Token count. Must be greater than the current limit.
	NewCreditOrToken *int64 `json:"NewCreditOrToken,omitnil,omitempty" name:"NewCreditOrToken"`
}

func (r *UpgradeTokenPlanTeamOrderRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpgradeTokenPlanTeamOrderRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamId")
	delete(f, "NewCreditOrToken")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpgradeTokenPlanTeamOrderRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpgradeTokenPlanTeamOrderResponseParams struct {
	// Tencent Cloud order ID. Used to associate all sub-orders under an upgrade operation.
	BigOrderId *string `json:"BigOrderId,omitnil,omitempty" name:"BigOrderId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpgradeTokenPlanTeamOrderResponse struct {
	*tchttp.BaseResponse
	Response *UpgradeTokenPlanTeamOrderResponseParams `json:"Response"`
}

func (r *UpgradeTokenPlanTeamOrderResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpgradeTokenPlanTeamOrderResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UsageRankItem struct {
	// Global ranking (starting from 1). In pagination scenarios, this is still the position in the full sorting order, not the serial number within the page.
	Rank *int64 `json:"Rank,omitnil,omitempty" name:"Rank"`

	// Object identifier. The apikey dimension is the APIKey ID; the endpoint dimension is the access point; the model dimension is the model name.
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// Display name of the object. In the apikey dimension, return the APIKey name (deleted APIKeys retain their original names);
	// Key whose endpoint and model dimensions are equal.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// Statistical value within a time period
	Stats *UsageStats `json:"Stats,omitnil,omitempty" name:"Stats"`

	// List of time series points within a time period
	Series *UsageSeries `json:"Series,omitnil,omitempty" name:"Series"`
}

type UsageSeries struct {
	// <p>[tokens / apikey_usage family] Total token amount within a time period in JSON string form, for example <code>&quot;[12,null,15]&quot;</code>.</p>
	TotalToken *string `json:"TotalToken,omitnil,omitempty" name:"TotalToken"`

	// <p>[tokens / apikey_usage family] Token input amount within a time period in JSON string form, for example <code>&quot;[7,null,9]&quot;</code>.</p>
	InputTotalToken *string `json:"InputTotalToken,omitnil,omitempty" name:"InputTotalToken"`

	// <p>[tokens / apikey_usage family] Output token amount within a time period in JSON string form, for example <code>&quot;[5,null,6]&quot;</code>.</p>
	OutputTotalToken *string `json:"OutputTotalToken,omitnil,omitempty" name:"OutputTotalToken"`

	// <p>[tokens / apikey_usage family] Read cache token amount within a time period in JSON string form, for example <code>&quot;[5,null,6]&quot;</code>.</p>
	CacheTotalToken *string `json:"CacheTotalToken,omitnil,omitempty" name:"CacheTotalToken"`

	// <p>Usage of search requests in JSON string form within a time period, for example, <code>&quot;[5,null,6]&quot;</code>.</p>
	SearchRequestCount *string `json:"SearchRequestCount,omitnil,omitempty" name:"SearchRequestCount"`

	// <p>Usage of search engine call count in JSON string form within a time period, for example, <code>&quot;[5,null,6]&quot;</code>.</p>
	SearchCount *string `json:"SearchCount,omitnil,omitempty" name:"SearchCount"`

	// <p>[apikey_usage family] Request count within a time period in JSON string form, for example <code>&quot;[12,null,15]&quot;</code>.</p>
	RequestCount *string `json:"RequestCount,omitnil,omitempty" name:"RequestCount"`

	// <p>[apikey_usage family] Failed requests within a time period in JSON string form, for example &quot;[12,null,15]&quot;.</p>
	RequestFailCount *string `json:"RequestFailCount,omitnil,omitempty" name:"RequestFailCount"`
}

type UsageStats struct {
	// <p>[tokens / apikey_usage family] Total tokens within a time period.</p>
	TotalToken *int64 `json:"TotalToken,omitnil,omitempty" name:"TotalToken"`

	// <p>[tokens / apikey_usage family] Total input tokens within a time period.</p>
	InputTotalToken *int64 `json:"InputTotalToken,omitnil,omitempty" name:"InputTotalToken"`

	// <p>[tokens / apikey_usage family] Total output tokens within a time period.</p>
	OutputTotalToken *int64 `json:"OutputTotalToken,omitnil,omitempty" name:"OutputTotalToken"`

	// <p>[tokens / apikey_usage family] Cumulative read cache tokens within a time period (cache hit part). Note: CacheTotalToken is a subset of InputTotalToken (included).</p>
	CacheTotalToken *int64 `json:"CacheTotalToken,omitnil,omitempty" name:"CacheTotalToken"`

	// <p>Cumulative online search requests within a time period [search family]</p>
	SearchRequestCount *int64 `json:"SearchRequestCount,omitnil,omitempty" name:"SearchRequestCount"`

	// <p>Cumulative search engine call count within a time period</p>
	SearchCount *int64 `json:"SearchCount,omitnil,omitempty" name:"SearchCount"`

	// <p>Cumulative request count within a time period [apikey_usage family]</p>
	RequestCount *int64 `json:"RequestCount,omitnil,omitempty" name:"RequestCount"`

	// <p>Cumulative failed requests within a time period [apikey_usage family]</p>
	RequestFailCount *int64 `json:"RequestFailCount,omitnil,omitempty" name:"RequestFailCount"`
}