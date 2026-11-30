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

package v20190923

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/json"
)

// Predefined struct for user
type CreateProductSecretRequestParams struct {
	// <p>Credential name, which must be unique within the same region and can contain up to 128 bytes. It can contain only letters, digits, hyphens (-), and underscores (_), and must start with a letter or digit.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Prefix of the user account name, specified by the user. It can contain up to 8 characters.<br>Valid characters:<br>Digits: [0, 9]<br>Lowercase letters: [a, z]<br>Uppercase letters: [A, Z]<br>Special characters (English symbols): Underscore (_)<br>The prefix must start with an uppercase or lowercase letter.</p>
	UserNamePrefix *string `json:"UserNamePrefix,omitnil,omitempty" name:"UserNamePrefix"`

	// <p>Name of the cloud service bound to the credential, such as Mysql. You can call the DescribeSupportedProducts API to obtain the supported cloud service names.</p>
	ProductName *string `json:"ProductName,omitnil,omitempty" name:"ProductName"`

	// <p>Cloud service instance ID.</p>
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// <p>Domain name of the account, in IP format. % is supported.</p>
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// <p>List of permissions to grant when binding the credential to a cloud service instance.</p>
	PrivilegesList []*ProductPrivilegeUnit `json:"PrivilegesList,omitnil,omitempty" name:"PrivilegesList"`

	// <p>Description used to describe the purpose in detail, up to 2048 bytes.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Specifies the KMS CMK used to encrypt the credential.<br>If this parameter is empty, the CMK created by Secrets Manager by default is used for encryption.<br>You can also specify a KMS CMK created in the same region for encryption.</p>
	KmsKeyId *string `json:"KmsKeyId,omitnil,omitempty" name:"KmsKeyId"`

	// <p>Tag list.</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>User-defined rotation start time in the format of 2006-01-02 15:04:05.<br>This parameter is required when EnableRotation is True.</p>
	RotationBeginTime *string `json:"RotationBeginTime,omitnil,omitempty" name:"RotationBeginTime"`

	// <p>Specifies whether to enable rotation.<br>True: Enable<br>False: Disable<br>If this parameter is not specified, False is used by default.</p>
	EnableRotation *bool `json:"EnableRotation,omitnil,omitempty" name:"EnableRotation"`

	// <p>Rotation period in days. Default value: 1.</p>
	RotationFrequency *int64 `json:"RotationFrequency,omitnil,omitempty" name:"RotationFrequency"`

	// <p>ID of the dedicated KMS cluster. This parameter is valid when KmsKeyId is empty and a valid HsmClusterId exists in the user's KMS.</p>
	KmsHsmClusterId *string `json:"KmsHsmClusterId,omitnil,omitempty" name:"KmsHsmClusterId"`

	// <p>Account remarks</p>
	AccountRemark *string `json:"AccountRemark,omitnil,omitempty" name:"AccountRemark"`

	// <p>Database account type. This parameter is used only when creating SQL Server credentials. Only L3 is supported.</p><p>Valid values:</p><ul><li>L3: Account with regular permissions</li></ul>
	AccountType *string `json:"AccountType,omitnil,omitempty" name:"AccountType"`

	// <p>Credential encryption type</p><p>Valid values:</p><ul><li>0: KMS key</li><li>1: Software key</li></ul><p>Default value: 0</p>
	EncryptType *uint64 `json:"EncryptType,omitnil,omitempty" name:"EncryptType"`
}

type CreateProductSecretRequest struct {
	*tchttp.BaseRequest
	
	// <p>Credential name, which must be unique within the same region and can contain up to 128 bytes. It can contain only letters, digits, hyphens (-), and underscores (_), and must start with a letter or digit.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Prefix of the user account name, specified by the user. It can contain up to 8 characters.<br>Valid characters:<br>Digits: [0, 9]<br>Lowercase letters: [a, z]<br>Uppercase letters: [A, Z]<br>Special characters (English symbols): Underscore (_)<br>The prefix must start with an uppercase or lowercase letter.</p>
	UserNamePrefix *string `json:"UserNamePrefix,omitnil,omitempty" name:"UserNamePrefix"`

	// <p>Name of the cloud service bound to the credential, such as Mysql. You can call the DescribeSupportedProducts API to obtain the supported cloud service names.</p>
	ProductName *string `json:"ProductName,omitnil,omitempty" name:"ProductName"`

	// <p>Cloud service instance ID.</p>
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// <p>Domain name of the account, in IP format. % is supported.</p>
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`

	// <p>List of permissions to grant when binding the credential to a cloud service instance.</p>
	PrivilegesList []*ProductPrivilegeUnit `json:"PrivilegesList,omitnil,omitempty" name:"PrivilegesList"`

	// <p>Description used to describe the purpose in detail, up to 2048 bytes.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Specifies the KMS CMK used to encrypt the credential.<br>If this parameter is empty, the CMK created by Secrets Manager by default is used for encryption.<br>You can also specify a KMS CMK created in the same region for encryption.</p>
	KmsKeyId *string `json:"KmsKeyId,omitnil,omitempty" name:"KmsKeyId"`

	// <p>Tag list.</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>User-defined rotation start time in the format of 2006-01-02 15:04:05.<br>This parameter is required when EnableRotation is True.</p>
	RotationBeginTime *string `json:"RotationBeginTime,omitnil,omitempty" name:"RotationBeginTime"`

	// <p>Specifies whether to enable rotation.<br>True: Enable<br>False: Disable<br>If this parameter is not specified, False is used by default.</p>
	EnableRotation *bool `json:"EnableRotation,omitnil,omitempty" name:"EnableRotation"`

	// <p>Rotation period in days. Default value: 1.</p>
	RotationFrequency *int64 `json:"RotationFrequency,omitnil,omitempty" name:"RotationFrequency"`

	// <p>ID of the dedicated KMS cluster. This parameter is valid when KmsKeyId is empty and a valid HsmClusterId exists in the user's KMS.</p>
	KmsHsmClusterId *string `json:"KmsHsmClusterId,omitnil,omitempty" name:"KmsHsmClusterId"`

	// <p>Account remarks</p>
	AccountRemark *string `json:"AccountRemark,omitnil,omitempty" name:"AccountRemark"`

	// <p>Database account type. This parameter is used only when creating SQL Server credentials. Only L3 is supported.</p><p>Valid values:</p><ul><li>L3: Account with regular permissions</li></ul>
	AccountType *string `json:"AccountType,omitnil,omitempty" name:"AccountType"`

	// <p>Credential encryption type</p><p>Valid values:</p><ul><li>0: KMS key</li><li>1: Software key</li></ul><p>Default value: 0</p>
	EncryptType *uint64 `json:"EncryptType,omitnil,omitempty" name:"EncryptType"`
}

func (r *CreateProductSecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateProductSecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	delete(f, "UserNamePrefix")
	delete(f, "ProductName")
	delete(f, "InstanceID")
	delete(f, "Domains")
	delete(f, "PrivilegesList")
	delete(f, "Description")
	delete(f, "KmsKeyId")
	delete(f, "Tags")
	delete(f, "RotationBeginTime")
	delete(f, "EnableRotation")
	delete(f, "RotationFrequency")
	delete(f, "KmsHsmClusterId")
	delete(f, "AccountRemark")
	delete(f, "AccountType")
	delete(f, "EncryptType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateProductSecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateProductSecretResponseParams struct {
	// <p>Name of the created secret.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Return code of the tag operation. 0: success; 1: internal error; 2: business processing error.</p>
	TagCode *uint64 `json:"TagCode,omitnil,omitempty" name:"TagCode"`

	// <p>Return message of the tag operation.</p>
	TagMsg *string `json:"TagMsg,omitnil,omitempty" name:"TagMsg"`

	// <p>ID of the asynchronous task for creating the cloud product secret.</p>
	FlowID *int64 `json:"FlowID,omitnil,omitempty" name:"FlowID"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateProductSecretResponse struct {
	*tchttp.BaseResponse
	Response *CreateProductSecretResponseParams `json:"Response"`
}

func (r *CreateProductSecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateProductSecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSSHKeyPairSecretRequestParams struct {
	// <p>Credential name. It must be unique within the same region and can contain up to 128 bytes. It can contain only letters, digits, hyphens (-), and underscores (_), and must start with a letter or digit.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>ID of the project to which the SSH key pair belongs after creation.</p>
	ProjectId *int64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Description used to describe the purpose and other details. It can contain up to 2,048 bytes.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Specifies the KMS CMK used to encrypt the credential.<br>If this parameter is empty, the CMK created by Secrets Manager by default is used for encryption.<br>You can also specify a KMS CMK created in the same region for encryption.</p>
	KmsKeyId *string `json:"KmsKeyId,omitnil,omitempty" name:"KmsKeyId"`

	// <p>Tag list.</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>User-defined name of the SSH key pair. It can contain digits, letters, and underscores (_), must start with a digit or letter, and can contain up to 25 characters.</p>
	SSHKeyName *string `json:"SSHKeyName,omitnil,omitempty" name:"SSHKeyName"`

	// <p>ID of the dedicated KMS cluster. This parameter is valid only when KmsKeyId is empty and a valid HsmClusterId exists in KMS.</p>
	KmsHsmClusterId *string `json:"KmsHsmClusterId,omitnil,omitempty" name:"KmsHsmClusterId"`

	// <p>Credential encryption type</p><p>Valid values:</p><ul><li>0: KMS key</li><li>1: Software key</li></ul><p>Default value: 0</p>
	EncryptType *uint64 `json:"EncryptType,omitnil,omitempty" name:"EncryptType"`
}

type CreateSSHKeyPairSecretRequest struct {
	*tchttp.BaseRequest
	
	// <p>Credential name. It must be unique within the same region and can contain up to 128 bytes. It can contain only letters, digits, hyphens (-), and underscores (_), and must start with a letter or digit.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>ID of the project to which the SSH key pair belongs after creation.</p>
	ProjectId *int64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Description used to describe the purpose and other details. It can contain up to 2,048 bytes.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Specifies the KMS CMK used to encrypt the credential.<br>If this parameter is empty, the CMK created by Secrets Manager by default is used for encryption.<br>You can also specify a KMS CMK created in the same region for encryption.</p>
	KmsKeyId *string `json:"KmsKeyId,omitnil,omitempty" name:"KmsKeyId"`

	// <p>Tag list.</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>User-defined name of the SSH key pair. It can contain digits, letters, and underscores (_), must start with a digit or letter, and can contain up to 25 characters.</p>
	SSHKeyName *string `json:"SSHKeyName,omitnil,omitempty" name:"SSHKeyName"`

	// <p>ID of the dedicated KMS cluster. This parameter is valid only when KmsKeyId is empty and a valid HsmClusterId exists in KMS.</p>
	KmsHsmClusterId *string `json:"KmsHsmClusterId,omitnil,omitempty" name:"KmsHsmClusterId"`

	// <p>Credential encryption type</p><p>Valid values:</p><ul><li>0: KMS key</li><li>1: Software key</li></ul><p>Default value: 0</p>
	EncryptType *uint64 `json:"EncryptType,omitnil,omitempty" name:"EncryptType"`
}

func (r *CreateSSHKeyPairSecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSSHKeyPairSecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	delete(f, "ProjectId")
	delete(f, "Description")
	delete(f, "KmsKeyId")
	delete(f, "Tags")
	delete(f, "SSHKeyName")
	delete(f, "KmsHsmClusterId")
	delete(f, "EncryptType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateSSHKeyPairSecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSSHKeyPairSecretResponseParams struct {
	// <p>Name of the created credential.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>ID of the created SSH key.</p>
	SSHKeyID *string `json:"SSHKeyID,omitnil,omitempty" name:"SSHKeyID"`

	// <p>Name of the created SSH key.</p>
	SSHKeyName *string `json:"SSHKeyName,omitnil,omitempty" name:"SSHKeyName"`

	// <p>Return code for tag operation. 0: Success; 1: Internal error; 2: Business processing error</p>
	TagCode *uint64 `json:"TagCode,omitnil,omitempty" name:"TagCode"`

	// <p>Return message for tag operation.</p>
	TagMsg *string `json:"TagMsg,omitnil,omitempty" name:"TagMsg"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateSSHKeyPairSecretResponse struct {
	*tchttp.BaseResponse
	Response *CreateSSHKeyPairSecretResponseParams `json:"Response"`
}

func (r *CreateSSHKeyPairSecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSSHKeyPairSecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSecretRequestParams struct {
	// <p>Credential name, which must be unique within the same region and can contain up to 128 bytes. It can contain only letters, digits, hyphens (-), and underscores (_), and the first character must be a letter or digit. Once created, it cannot be modified.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Credential version, which is used together with SecretName to query credential information. It can contain up to 64 bytes and can contain only letters, digits, hyphens (-), underscores (_), and periods (.), and must start with a letter or digit. If it is empty, the default initial credential version is used. This parameter is optional. If it is empty or the credential is a cloud product credential, the version defaults to SSM_Current.</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>Description, which is used to describe the purpose in detail. It can contain up to 2048 bytes.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Specifies the KMS CMK used to encrypt the credential. If it is empty, the CMK created by Secrets Manager by default is used for encryption. You can also specify a KMS CMK created by yourself in the same region for encryption.</p>
	KmsKeyId *string `json:"KmsKeyId,omitnil,omitempty" name:"KmsKeyId"`

	// <p>Credential type. The default value is 0, which indicates a custom credential.</p>
	SecretType *uint64 `json:"SecretType,omitnil,omitempty" name:"SecretType"`

	// <p>Plaintext of the binary credential after base64 encoding. You must set either SecretBinary or SecretString, but not both. The maximum size is 32 KB.</p>
	SecretBinary *string `json:"SecretBinary,omitnil,omitempty" name:"SecretBinary"`

	// <p>Plaintext of the text credential, which does not need to be base64 encoded. You must set either SecretBinary or SecretString, but not both. The maximum size is 32 KB.</p>
	SecretString *string `json:"SecretString,omitnil,omitempty" name:"SecretString"`

	// <p>JSON string used to specify additional configuration for a specific credential type.</p>
	AdditionalConfig *string `json:"AdditionalConfig,omitnil,omitempty" name:"AdditionalConfig"`

	// <p>Tag list.</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>ID of the dedicated KMS cluster. This parameter is valid only when KmsKeyId is empty and the user's KMS has a valid HsmClusterId.</p>
	KmsHsmClusterId *string `json:"KmsHsmClusterId,omitnil,omitempty" name:"KmsHsmClusterId"`

	// <p>Credential encryption type.</p><p>Valid values:</p><ul><li>0: KMS key encryption</li><li>1: Software key encryption</li></ul>
	EncryptType *uint64 `json:"EncryptType,omitnil,omitempty" name:"EncryptType"`
}

type CreateSecretRequest struct {
	*tchttp.BaseRequest
	
	// <p>Credential name, which must be unique within the same region and can contain up to 128 bytes. It can contain only letters, digits, hyphens (-), and underscores (_), and the first character must be a letter or digit. Once created, it cannot be modified.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Credential version, which is used together with SecretName to query credential information. It can contain up to 64 bytes and can contain only letters, digits, hyphens (-), underscores (_), and periods (.), and must start with a letter or digit. If it is empty, the default initial credential version is used. This parameter is optional. If it is empty or the credential is a cloud product credential, the version defaults to SSM_Current.</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>Description, which is used to describe the purpose in detail. It can contain up to 2048 bytes.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Specifies the KMS CMK used to encrypt the credential. If it is empty, the CMK created by Secrets Manager by default is used for encryption. You can also specify a KMS CMK created by yourself in the same region for encryption.</p>
	KmsKeyId *string `json:"KmsKeyId,omitnil,omitempty" name:"KmsKeyId"`

	// <p>Credential type. The default value is 0, which indicates a custom credential.</p>
	SecretType *uint64 `json:"SecretType,omitnil,omitempty" name:"SecretType"`

	// <p>Plaintext of the binary credential after base64 encoding. You must set either SecretBinary or SecretString, but not both. The maximum size is 32 KB.</p>
	SecretBinary *string `json:"SecretBinary,omitnil,omitempty" name:"SecretBinary"`

	// <p>Plaintext of the text credential, which does not need to be base64 encoded. You must set either SecretBinary or SecretString, but not both. The maximum size is 32 KB.</p>
	SecretString *string `json:"SecretString,omitnil,omitempty" name:"SecretString"`

	// <p>JSON string used to specify additional configuration for a specific credential type.</p>
	AdditionalConfig *string `json:"AdditionalConfig,omitnil,omitempty" name:"AdditionalConfig"`

	// <p>Tag list.</p>
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>ID of the dedicated KMS cluster. This parameter is valid only when KmsKeyId is empty and the user's KMS has a valid HsmClusterId.</p>
	KmsHsmClusterId *string `json:"KmsHsmClusterId,omitnil,omitempty" name:"KmsHsmClusterId"`

	// <p>Credential encryption type.</p><p>Valid values:</p><ul><li>0: KMS key encryption</li><li>1: Software key encryption</li></ul>
	EncryptType *uint64 `json:"EncryptType,omitnil,omitempty" name:"EncryptType"`
}

func (r *CreateSecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	delete(f, "VersionId")
	delete(f, "Description")
	delete(f, "KmsKeyId")
	delete(f, "SecretType")
	delete(f, "SecretBinary")
	delete(f, "SecretString")
	delete(f, "AdditionalConfig")
	delete(f, "Tags")
	delete(f, "KmsHsmClusterId")
	delete(f, "EncryptType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateSecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateSecretResponseParams struct {
	// <p>Name of the newly created credential.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Newly created credential version.</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>Return code of the tag operation. 0: success; 1: internal error; 2: business processing error</p>
	TagCode *uint64 `json:"TagCode,omitnil,omitempty" name:"TagCode"`

	// <p>Return message of the tag operation</p>
	TagMsg *string `json:"TagMsg,omitnil,omitempty" name:"TagMsg"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateSecretResponse struct {
	*tchttp.BaseResponse
	Response *CreateSecretResponseParams `json:"Response"`
}

func (r *CreateSecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateSecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateServiceRequestParams struct {
	// <p>Only PostPay is supported. It is case-sensitive.</p><p>Valid values:</p><ul><li>PostPay: Postpaid pay-as-you-go billing mode</li></ul><p>Only PostPay is supported. It is case-sensitive.</p>
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>Creation request identifier generated by the client. The same value must be used when retrying the same logical creation.</p><p>Parameter format: 1 to 64 visible ASCII characters (from ! to ~).</p><p>Input restrictions: required. It cannot contain spaces, Chinese characters, or control characters. It is recommended to use ssm-&lt;UUID&gt; and not to include keys or personal information.</p><p>Default value: Leave it empty. It is generated by the caller. Do not set a fixed default value.</p><p>SSM passes it through to the billing side and does not store or return it. If the order status is unknown, verify the order first before deciding whether to retry with the original value.</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`
}

type CreateServiceRequest struct {
	*tchttp.BaseRequest
	
	// <p>Only PostPay is supported. It is case-sensitive.</p><p>Valid values:</p><ul><li>PostPay: Postpaid pay-as-you-go billing mode</li></ul><p>Only PostPay is supported. It is case-sensitive.</p>
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>Creation request identifier generated by the client. The same value must be used when retrying the same logical creation.</p><p>Parameter format: 1 to 64 visible ASCII characters (from ! to ~).</p><p>Input restrictions: required. It cannot contain spaces, Chinese characters, or control characters. It is recommended to use ssm-&lt;UUID&gt; and not to include keys or personal information.</p><p>Default value: Leave it empty. It is generated by the caller. Do not set a fixed default value.</p><p>SSM passes it through to the billing side and does not store or return it. If the order status is unknown, verify the order first before deciding whether to retry with the original value.</p>
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`
}

func (r *CreateServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PayMode")
	delete(f, "ClientToken")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateServiceResponseParams struct {
	// <p>SSM service resource ID, which is saved by the caller to identify the service resource.</p><p>Parameter format: For postpaid services in phase 1, the ID is ssm_ plus AppId, for example, ssm_1250000000.</p><p>Default value: Leave it empty.</p><p>When returned, the resource may still be being provisioned, which does not mean that the service is available.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Billing transaction order number, which is used to verify the activation order.</p><p>Parameter format: Leave it empty. No fixed length or pure numeric format is guaranteed.</p><p>Default value: Leave it empty.</p><p>Order number returned by the billing system. The formation of an order does not mean that the provisioning is complete.</p>
	OrderId *string `json:"OrderId,omitnil,omitempty" name:"OrderId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateServiceResponse struct {
	*tchttp.BaseResponse
	Response *CreateServiceResponseParams `json:"Response"`
}

func (r *CreateServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSecretRequestParams struct {
	// <p>Specifies the name of the credential to delete.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Specifies the scheduled deletion date, in days. 0 (default) indicates immediate deletion, and 1-30 indicates the number of days to retain before permanent deletion.<br>When the credential type is SSH key pair credential, this field can only be set to 0.</p>
	RecoveryWindowInDays *uint64 `json:"RecoveryWindowInDays,omitnil,omitempty" name:"RecoveryWindowInDays"`

	// <p>This field is valid when the credential type is SSH key pair credential. Valid values:<br>True -- Cleans up not only the SSH key information stored in this credential, but also the SSH key pair on the CVM side. Note that if the SSH key is bound to a CVM instance at this time, the cleanup will fail.<br>False -- Cleans up only the SSH key information stored in this credential, and does not clean up on the CVM side.</p>
	CleanSSHKey *bool `json:"CleanSSHKey,omitnil,omitempty" name:"CleanSSHKey"`

	// <p>Deletion mode</p><p>Valid values:</p><ul><li>0: Deletes only the credential.</li><li>1: Deletes both the credential and the account.</li></ul>
	DeleteMode *uint64 `json:"DeleteMode,omitnil,omitempty" name:"DeleteMode"`
}

type DeleteSecretRequest struct {
	*tchttp.BaseRequest
	
	// <p>Specifies the name of the credential to delete.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Specifies the scheduled deletion date, in days. 0 (default) indicates immediate deletion, and 1-30 indicates the number of days to retain before permanent deletion.<br>When the credential type is SSH key pair credential, this field can only be set to 0.</p>
	RecoveryWindowInDays *uint64 `json:"RecoveryWindowInDays,omitnil,omitempty" name:"RecoveryWindowInDays"`

	// <p>This field is valid when the credential type is SSH key pair credential. Valid values:<br>True -- Cleans up not only the SSH key information stored in this credential, but also the SSH key pair on the CVM side. Note that if the SSH key is bound to a CVM instance at this time, the cleanup will fail.<br>False -- Cleans up only the SSH key information stored in this credential, and does not clean up on the CVM side.</p>
	CleanSSHKey *bool `json:"CleanSSHKey,omitnil,omitempty" name:"CleanSSHKey"`

	// <p>Deletion mode</p><p>Valid values:</p><ul><li>0: Deletes only the credential.</li><li>1: Deletes both the credential and the account.</li></ul>
	DeleteMode *uint64 `json:"DeleteMode,omitnil,omitempty" name:"DeleteMode"`
}

func (r *DeleteSecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	delete(f, "RecoveryWindowInDays")
	delete(f, "CleanSSHKey")
	delete(f, "DeleteMode")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteSecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSecretResponseParams struct {
	// <p>Specifies the name of the secret to delete.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Date when the secret is deleted, in unix timestamp.</p>
	DeleteTime *int64 `json:"DeleteTime,omitnil,omitempty" name:"DeleteTime"`

	// <p>Asynchronous deletion task ID.</p>
	FlowID *int64 `json:"FlowID,omitnil,omitempty" name:"FlowID"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteSecretResponse struct {
	*tchttp.BaseResponse
	Response *DeleteSecretResponseParams `json:"Response"`
}

func (r *DeleteSecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSecretVersionRequestParams struct {
	// <p>Specifies the credential name.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Specifies the version number of the credential to delete under this name.</p><p>Only custom credential versions can be deleted. If the target version holds the Stage_Current label, FailedOperation is returned. You must first migrate the label to another existing version through UpdateSecret. If there are concurrent writes or rotations and the shared write lock is not obtained, OperationDenied is returned.</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`
}

type DeleteSecretVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>Specifies the credential name.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Specifies the version number of the credential to delete under this name.</p><p>Only custom credential versions can be deleted. If the target version holds the Stage_Current label, FailedOperation is returned. You must first migrate the label to another existing version through UpdateSecret. If there are concurrent writes or rotations and the shared write lock is not obtained, OperationDenied is returned.</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`
}

func (r *DeleteSecretVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSecretVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	delete(f, "VersionId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteSecretVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteSecretVersionResponseParams struct {
	// <p>Secret name.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Secret version number.</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteSecretVersionResponse struct {
	*tchttp.BaseResponse
	Response *DeleteSecretVersionResponseParams `json:"Response"`
}

func (r *DeleteSecretVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteSecretVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAsyncRequestInfoRequestParams struct {
	// Async task ID.
	FlowID *int64 `json:"FlowID,omitnil,omitempty" name:"FlowID"`
}

type DescribeAsyncRequestInfoRequest struct {
	*tchttp.BaseRequest
	
	// Async task ID.
	FlowID *int64 `json:"FlowID,omitnil,omitempty" name:"FlowID"`
}

func (r *DescribeAsyncRequestInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAsyncRequestInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FlowID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAsyncRequestInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAsyncRequestInfoResponseParams struct {
	// 0: Processing, 1: Succeeded, 2: Failed
	TaskStatus *int64 `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// Task description.
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAsyncRequestInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAsyncRequestInfoResponseParams `json:"Response"`
}

func (r *DescribeAsyncRequestInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAsyncRequestInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRotationDetailRequestParams struct {
	// Specifies the name of the credential whose rotation details are to be obtained.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`
}

type DescribeRotationDetailRequest struct {
	*tchttp.BaseRequest
	
	// Specifies the name of the credential whose rotation details are to be obtained.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`
}

func (r *DescribeRotationDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRotationDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRotationDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRotationDetailResponseParams struct {
	// Indicates whether rotation is allowed. true indicates that rotation is enabled, and false indicates that rotation is disabled.
	EnableRotation *bool `json:"EnableRotation,omitnil,omitempty" name:"EnableRotation"`

	// Rotation frequency, in days. Default value: 1 day.
	Frequency *int64 `json:"Frequency,omitnil,omitempty" name:"Frequency"`

	// Time of the latest rotation, displayed as a time string in the format of 2006-01-02 15:04:05.
	LatestRotateTime *string `json:"LatestRotateTime,omitnil,omitempty" name:"LatestRotateTime"`

	// Time when the next rotation starts, displayed as a time string in the format of 2006-01-02 15:04:05.
	NextRotateBeginTime *string `json:"NextRotateBeginTime,omitnil,omitempty" name:"NextRotateBeginTime"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRotationDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRotationDetailResponseParams `json:"Response"`
}

func (r *DescribeRotationDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRotationDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRotationHistoryRequestParams struct {
	// <p>Specifies the name of the credential whose rotation history is to be obtained.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`
}

type DescribeRotationHistoryRequest struct {
	*tchttp.BaseRequest
	
	// <p>Specifies the name of the credential whose rotation history is to be obtained.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`
}

func (r *DescribeRotationHistoryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRotationHistoryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRotationHistoryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRotationHistoryResponseParams struct {
	// <p>List of version numbers</p>
	VersionIDs []*string `json:"VersionIDs,omitnil,omitempty" name:"VersionIDs"`

	// <p>Number of version numbers. The maximum number of version numbers that can be displayed to users is 10.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Information about the account associated with the secret</p>
	AccountInfoList []*SecretAccountInfo `json:"AccountInfoList,omitnil,omitempty" name:"AccountInfoList"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRotationHistoryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRotationHistoryResponseParams `json:"Response"`
}

func (r *DescribeRotationHistoryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRotationHistoryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSecretRequestParams struct {
	// <p>Specifies the name of the credential whose details are to be obtained.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`
}

type DescribeSecretRequest struct {
	*tchttp.BaseRequest
	
	// <p>Specifies the name of the credential whose details are to be obtained.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`
}

func (r *DescribeSecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSecretResponseParams struct {
	// <p>Credential name.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Credential description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>KMS CMK ID used for encryption.</p>
	KmsKeyId *string `json:"KmsKeyId,omitnil,omitempty" name:"KmsKeyId"`

	// <p>Creator UIN.</p>
	CreateUin *uint64 `json:"CreateUin,omitnil,omitempty" name:"CreateUin"`

	// <p>Credential status: Enabled, Disabled, PendingDelete, Creating, Failed.</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Deletion date, Unix timestamp. The value is 0 for credentials not in the pending deletion status.</p>
	DeleteTime *uint64 `json:"DeleteTime,omitnil,omitempty" name:"DeleteTime"`

	// <p>Creation date.</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>0 -- user-defined credential type; 1 -- database credential type; 2 -- SSH key pair credential type; 3 -- cloud API key (AKSK) credential type (to use this feature, contact cloud assistant to enable the allowlist separately); 4 -- Redis credential type.</p>
	SecretType *int64 `json:"SecretType,omitnil,omitempty" name:"SecretType"`

	// <p>Cloud product name.</p>
	ProductName *string `json:"ProductName,omitnil,omitempty" name:"ProductName"`

	// <p>Cloud product instance ID.</p>
	ResourceID *string `json:"ResourceID,omitnil,omitempty" name:"ResourceID"`

	// <p>Whether to enable rotation: True -- enable rotation; False -- disable rotation.</p>
	RotationStatus *bool `json:"RotationStatus,omitnil,omitempty" name:"RotationStatus"`

	// <p>Rotation period, in days by default.</p>
	RotationFrequency *int64 `json:"RotationFrequency,omitnil,omitempty" name:"RotationFrequency"`

	// <p>This field is valid when the credential type is SSH key pair credential, and it indicates the name of the SSH key pair credential.</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>This field is valid when the credential type is SSH key pair credential, and it indicates the project ID to which the SSH key pair belongs.</p>
	ProjectID *int64 `json:"ProjectID,omitnil,omitempty" name:"ProjectID"`

	// <p>This field is valid when the credential type is SSH key pair credential, and it indicates the ID of the CVM instance associated with the SSH key pair.</p>
	AssociatedInstanceIDs []*string `json:"AssociatedInstanceIDs,omitnil,omitempty" name:"AssociatedInstanceIDs"`

	// <p>This field is valid when the credential type is cloud API key pair credential, and it indicates the UIN of the user to which the cloud API key pair belongs.</p>
	TargetUin *uint64 `json:"TargetUin,omitnil,omitempty" name:"TargetUin"`

	// <p>Additional credential configuration</p>
	AdditionalConfig *string `json:"AdditionalConfig,omitnil,omitempty" name:"AdditionalConfig"`

	// <p>Credential encryption type</p><p>Valid values:</p><ul><li>0: KMS key encryption</li><li>1: Soft key encryption</li></ul><p>Default value: 0</p>
	EncryptType *uint64 `json:"EncryptType,omitnil,omitempty" name:"EncryptType"`

	// <p>Credential update status</p>
	EncryptSwitching *bool `json:"EncryptSwitching,omitnil,omitempty" name:"EncryptSwitching"`

	// <p>Creator uin string</p>
	CreateUinString *string `json:"CreateUinString,omitnil,omitempty" name:"CreateUinString"`

	// <p>UIN string of the user</p>
	TargetUinString *string `json:"TargetUinString,omitnil,omitempty" name:"TargetUinString"`

	// <p>Account information of the corresponding cloud product</p>
	AccountInfoList []*SecretAccountInfo `json:"AccountInfoList,omitnil,omitempty" name:"AccountInfoList"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSecretResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSecretResponseParams `json:"Response"`
}

func (r *DescribeSecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSupportedProductsRequestParams struct {

}

type DescribeSupportedProductsRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeSupportedProductsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSupportedProductsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSupportedProductsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSupportedProductsResponseParams struct {
	// List of all supported cloud products.
	// The mapping between each cloud product and credential type is as follows:
	// When SecretType is 1, the supported cloud products include: Mysql, Tdsql-mysql, and Tdsql_C_Mysql;
	// When SecretType is 2, the supported product list is: Cvm;
	// When SecretType is 3, the supported product list is: Cam (to use this feature, contact Cloud Assistant to enable the allowlist separately);
	// When SecretType is 4, the supported product list is: Redis.
	Products []*string `json:"Products,omitnil,omitempty" name:"Products"`

	// Number of supported products
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSupportedProductsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSupportedProductsResponseParams `json:"Response"`
}

func (r *DescribeSupportedProductsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSupportedProductsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DisableSecretRequestParams struct {
	// Specifies the name of the secret to disable.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`
}

type DisableSecretRequest struct {
	*tchttp.BaseRequest
	
	// Specifies the name of the secret to disable.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`
}

func (r *DisableSecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisableSecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DisableSecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DisableSecretResponseParams struct {
	// Name of the disabled credential.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DisableSecretResponse struct {
	*tchttp.BaseResponse
	Response *DisableSecretResponseParams `json:"Response"`
}

func (r *DisableSecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisableSecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EnableSecretRequestParams struct {
	// Specifies the name of the secret to enable.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`
}

type EnableSecretRequest struct {
	*tchttp.BaseRequest
	
	// Specifies the name of the secret to enable.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`
}

func (r *EnableSecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableSecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "EnableSecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EnableSecretResponseParams struct {
	// Name of the enabled credential.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type EnableSecretResponse struct {
	*tchttp.BaseResponse
	Response *EnableSecretResponseParams `json:"Response"`
}

func (r *EnableSecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableSecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetRegionsRequestParams struct {

}

type GetRegionsRequest struct {
	*tchttp.BaseRequest
	
}

func (r *GetRegionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetRegionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetRegionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetRegionsResponseParams struct {
	// List of regions.
	Regions []*string `json:"Regions,omitnil,omitempty" name:"Regions"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetRegionsResponse struct {
	*tchttp.BaseResponse
	Response *GetRegionsResponseParams `json:"Response"`
}

func (r *GetRegionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetRegionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetSSHKeyPairValueRequestParams struct {
	// Secret name. This secret can only be of the SSH key pair secret type.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// SSH key pair ID, which is the unique identifier of the SSH key pair in CVM.
	SSHKeyId *string `json:"SSHKeyId,omitnil,omitempty" name:"SSHKeyId"`
}

type GetSSHKeyPairValueRequest struct {
	*tchttp.BaseRequest
	
	// Secret name. This secret can only be of the SSH key pair secret type.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// SSH key pair ID, which is the unique identifier of the SSH key pair in CVM.
	SSHKeyId *string `json:"SSHKeyId,omitnil,omitempty" name:"SSHKeyId"`
}

func (r *GetSSHKeyPairValueRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetSSHKeyPairValueRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	delete(f, "SSHKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetSSHKeyPairValueRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetSSHKeyPairValueResponseParams struct {
	// SSH key pair ID.
	SSHKeyID *string `json:"SSHKeyID,omitnil,omitempty" name:"SSHKeyID"`

	// Public key in plaintext, encoded in base64.
	PublicKey *string `json:"PublicKey,omitnil,omitempty" name:"PublicKey"`

	// Private key in plaintext, encoded in base64.
	PrivateKey *string `json:"PrivateKey,omitnil,omitempty" name:"PrivateKey"`

	// ID of the project to which the key pair belongs.
	ProjectID *int64 `json:"ProjectID,omitnil,omitempty" name:"ProjectID"`

	// Description of the SSH key pair.
	// Users can modify the description of the key pair in the CVM console.
	SSHKeyDescription *string `json:"SSHKeyDescription,omitnil,omitempty" name:"SSHKeyDescription"`

	// Name of the SSH key pair.
	// Users can modify the name of the key pair in the CVM console.
	SSHKeyName *string `json:"SSHKeyName,omitnil,omitempty" name:"SSHKeyName"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetSSHKeyPairValueResponse struct {
	*tchttp.BaseResponse
	Response *GetSSHKeyPairValueResponseParams `json:"Response"`
}

func (r *GetSSHKeyPairValueResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetSSHKeyPairValueResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetSecretValueRequestParams struct {
	// <p>Specifies the name of the credential.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Specifies the version ID of the credential to read. If only VersionId is passed, the specified version is read. For cloud product credentials and Redis/MongoDB credentials, the current version can be read through SSM_Current.</p><p>Input limits: If VersionStage is also specified, both must point to the same version; Otherwise, ResourceNotFound is returned.</p><p>For custom, cloud product, and Redis/MongoDB credentials, if neither VersionId nor VersionStage is specified, the version pointed to by the Stage_Current tag is read by default. If this tag is not set, InvalidParameterValue is returned, and it does not fall back to SSM_Current.</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>PEM-format public key used to encrypt the returned credential value. RSA 2048 and SM2 are supported. If not specified, the credential value is returned in the original way.</p>
	EncryptionPublicKey *string `json:"EncryptionPublicKey,omitnil,omitempty" name:"EncryptionPublicKey"`

	// <p>Asymmetric encryption algorithm. It takes effect only when EncryptionPublicKey is specified. Supported algorithms: SM2, SM2_C1C3C2_ASN1, RSAES_PKCS1_V1_5, RSAES_OAEP_SHA_1, and RSAES_OAEP_SHA_256. The default value is SM2.</p>
	EncryptionAlgorithm *string `json:"EncryptionAlgorithm,omitnil,omitempty" name:"EncryptionAlgorithm"`

	// <p>Tag used to select the credential version. It supports custom, cloud product, and Redis/MongoDB credentials.</p><p>Valid values:</p><ul><li>Stage_Current: Reads the version bound to the current version tag set by the user. The tag is not set automatically and does not migrate with the account.</li></ul><p>Only Stage_Current is supported, and it is case-sensitive. If only the tag is passed, the value is obtained based on the binding relationship. If it is passed together with VersionId, both must point to the same version. If neither is passed, Stage_Current is resolved by default. If this tag is not set, InvalidParameterValue is returned.</p>
	VersionStage *string `json:"VersionStage,omitnil,omitempty" name:"VersionStage"`
}

type GetSecretValueRequest struct {
	*tchttp.BaseRequest
	
	// <p>Specifies the name of the credential.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Specifies the version ID of the credential to read. If only VersionId is passed, the specified version is read. For cloud product credentials and Redis/MongoDB credentials, the current version can be read through SSM_Current.</p><p>Input limits: If VersionStage is also specified, both must point to the same version; Otherwise, ResourceNotFound is returned.</p><p>For custom, cloud product, and Redis/MongoDB credentials, if neither VersionId nor VersionStage is specified, the version pointed to by the Stage_Current tag is read by default. If this tag is not set, InvalidParameterValue is returned, and it does not fall back to SSM_Current.</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>PEM-format public key used to encrypt the returned credential value. RSA 2048 and SM2 are supported. If not specified, the credential value is returned in the original way.</p>
	EncryptionPublicKey *string `json:"EncryptionPublicKey,omitnil,omitempty" name:"EncryptionPublicKey"`

	// <p>Asymmetric encryption algorithm. It takes effect only when EncryptionPublicKey is specified. Supported algorithms: SM2, SM2_C1C3C2_ASN1, RSAES_PKCS1_V1_5, RSAES_OAEP_SHA_1, and RSAES_OAEP_SHA_256. The default value is SM2.</p>
	EncryptionAlgorithm *string `json:"EncryptionAlgorithm,omitnil,omitempty" name:"EncryptionAlgorithm"`

	// <p>Tag used to select the credential version. It supports custom, cloud product, and Redis/MongoDB credentials.</p><p>Valid values:</p><ul><li>Stage_Current: Reads the version bound to the current version tag set by the user. The tag is not set automatically and does not migrate with the account.</li></ul><p>Only Stage_Current is supported, and it is case-sensitive. If only the tag is passed, the value is obtained based on the binding relationship. If it is passed together with VersionId, both must point to the same version. If neither is passed, Stage_Current is resolved by default. If this tag is not set, InvalidParameterValue is returned.</p>
	VersionStage *string `json:"VersionStage,omitnil,omitempty" name:"VersionStage"`
}

func (r *GetSecretValueRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetSecretValueRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	delete(f, "VersionId")
	delete(f, "EncryptionPublicKey")
	delete(f, "EncryptionAlgorithm")
	delete(f, "VersionStage")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetSecretValueRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetSecretValueResponseParams struct {
	// <p>Credential name.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Version number of the credential.</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>If binary data is specified when creating a credential (CreateSecret), this field is returned and encoded in base64. The application needs to decode the base64 data to obtain the original data.<br>Only one of SecretBinary and SecretString is not empty.</p>
	SecretBinary *string `json:"SecretBinary,omitnil,omitempty" name:"SecretBinary"`

	// <p>If plaintext data is specified when creating a credential (CreateSecret), this field is returned.<br>Only one of SecretBinary and SecretString is not empty.</p>
	SecretString *string `json:"SecretString,omitnil,omitempty" name:"SecretString"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetSecretValueResponse struct {
	*tchttp.BaseResponse
	Response *GetSecretValueResponseParams `json:"Response"`
}

func (r *GetSecretValueResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetSecretValueResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetServiceStatusRequestParams struct {

}

type GetServiceStatusRequest struct {
	*tchttp.BaseRequest
	
}

func (r *GetServiceStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetServiceStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "GetServiceStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type GetServiceStatusResponseParams struct {
	// <p>true indicates that the service is activated, and false indicates that the service is not activated.</p>
	ServiceEnabled *bool `json:"ServiceEnabled,omitnil,omitempty" name:"ServiceEnabled"`

	// <p>Service unavailability type. Valid values: 0 - not purchased; 1 - normal; 2 - service suspended due to overdue payment; 3 - resource released.</p>
	InvalidType *int64 `json:"InvalidType,omitnil,omitempty" name:"InvalidType"`

	// <p>true indicates that the user can use the key escrow feature, and <br>false indicates that the user cannot use the key escrow feature for the time being.</p>
	AccessKeyEscrowEnabled *bool `json:"AccessKeyEscrowEnabled,omitnil,omitempty" name:"AccessKeyEscrowEnabled"`

	// <p>Expiration time.</p>
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>Computing performance limit.</p>
	QPSLimit *int64 `json:"QPSLimit,omitnil,omitempty" name:"QPSLimit"`

	// <p>Credential quantity limit.</p>
	SecretLimit *int64 `json:"SecretLimit,omitnil,omitempty" name:"SecretLimit"`

	// <p>Billing mode.</p>
	PayModel *string `json:"PayModel,omitnil,omitempty" name:"PayModel"`

	// <p>Auto-renewal flag. Valid values: 0 - Manual renewal; 1 - Auto-renewal; 2 - No renewal upon expiration.</p>
	RenewFlag *int64 `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// <p>Resource ID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Number of managed credentials.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Region ID of the prepaid SSM resource.</p>
	ResourceRegion *int64 `json:"ResourceRegion,omitnil,omitempty" name:"ResourceRegion"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type GetServiceStatusResponse struct {
	*tchttp.BaseResponse
	Response *GetServiceStatusResponseParams `json:"Response"`
}

func (r *GetServiceStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *GetServiceStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListSecretVersionIdsRequestParams struct {
	// Credential name
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`
}

type ListSecretVersionIdsRequest struct {
	*tchttp.BaseRequest
	
	// Credential name
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`
}

func (r *ListSecretVersionIdsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListSecretVersionIdsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListSecretVersionIdsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListSecretVersionIdsResponseParams struct {
	// Credential name.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// List of VersionIds.
	Versions []*VersionInfo `json:"Versions,omitnil,omitempty" name:"Versions"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListSecretVersionIdsResponse struct {
	*tchttp.BaseResponse
	Response *ListSecretVersionIdsResponseParams `json:"Response"`
}

func (r *ListSecretVersionIdsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListSecretVersionIdsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListSecretsRequestParams struct {
	// <p>Start position of the query list, starting from 0. The default value is 0 if not set.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Maximum number of results returned for a single query. The default value is 20 if it is set to 0 or not set.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Sorting method by creation time. The default value is 0, which indicates descending order. 1 indicates ascending order.</p>
	OrderType *uint64 `json:"OrderType,omitnil,omitempty" name:"OrderType"`

	// <p>Filters by credential status.<br>The default value is 0, which indicates querying all.<br>1 -- Indicates querying the list of Enabled credentials.<br>2 -- Indicates querying the list of Disabled credentials.<br>3 -- Indicates querying the list of PendingDelete credentials.<br>4 -- Indicates PendingCreate.<br>5 -- Indicates CreateFailed.<br>The PendingCreate and CreateFailed statuses only take effect when SecretType is a cloud product credential.</p>
	State *uint64 `json:"State,omitnil,omitempty" name:"State"`

	// <p>Filters by credential name. An empty value indicates no filtering.</p>
	SearchSecretName *string `json:"SearchSecretName,omitnil,omitempty" name:"SearchSecretName"`

	// <p>Tag filter condition.</p>
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// <p>0 -- Indicates a user-defined credential. The default value is 0.<br>1 -- Indicates a user cloud product credential.<br>2 -- Indicates an SSH key pair credential.<br>3 -- Indicates a cloud API key pair credential.</p>
	SecretType *uint64 `json:"SecretType,omitnil,omitempty" name:"SecretType"`

	// <p>This parameter only takes effect when the SecretType parameter value is 1.<br>When the SecretType value is 1:<br>If the ProductName value is empty, it indicates querying all types of cloud product credentials.<br>If the ProductName value is a specified cloud product value such as Mysql, it indicates querying Mysql database credentials.<br>If the ProductName value contains multiple cloud product values, such as Mysql,Tdsql-mysql,Tdsql_C_Mysql (multiple values separated by commas), it indicates querying credentials of three cloud product types.<br>For the supported cloud product list, call the DescribeSupportedProducts API.</p>
	ProductName *string `json:"ProductName,omitnil,omitempty" name:"ProductName"`

	// <p>Credential encryption type</p><p>Valid values:</p><ul><li>0: KMS key encryption</li><li>1: Soft key encryption</li></ul><p>Default value: 0</p>
	EncryptType *uint64 `json:"EncryptType,omitnil,omitempty" name:"EncryptType"`

	// <p>Cloud product instance ID</p>
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

type ListSecretsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Start position of the query list, starting from 0. The default value is 0 if not set.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Maximum number of results returned for a single query. The default value is 20 if it is set to 0 or not set.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Sorting method by creation time. The default value is 0, which indicates descending order. 1 indicates ascending order.</p>
	OrderType *uint64 `json:"OrderType,omitnil,omitempty" name:"OrderType"`

	// <p>Filters by credential status.<br>The default value is 0, which indicates querying all.<br>1 -- Indicates querying the list of Enabled credentials.<br>2 -- Indicates querying the list of Disabled credentials.<br>3 -- Indicates querying the list of PendingDelete credentials.<br>4 -- Indicates PendingCreate.<br>5 -- Indicates CreateFailed.<br>The PendingCreate and CreateFailed statuses only take effect when SecretType is a cloud product credential.</p>
	State *uint64 `json:"State,omitnil,omitempty" name:"State"`

	// <p>Filters by credential name. An empty value indicates no filtering.</p>
	SearchSecretName *string `json:"SearchSecretName,omitnil,omitempty" name:"SearchSecretName"`

	// <p>Tag filter condition.</p>
	TagFilters []*TagFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// <p>0 -- Indicates a user-defined credential. The default value is 0.<br>1 -- Indicates a user cloud product credential.<br>2 -- Indicates an SSH key pair credential.<br>3 -- Indicates a cloud API key pair credential.</p>
	SecretType *uint64 `json:"SecretType,omitnil,omitempty" name:"SecretType"`

	// <p>This parameter only takes effect when the SecretType parameter value is 1.<br>When the SecretType value is 1:<br>If the ProductName value is empty, it indicates querying all types of cloud product credentials.<br>If the ProductName value is a specified cloud product value such as Mysql, it indicates querying Mysql database credentials.<br>If the ProductName value contains multiple cloud product values, such as Mysql,Tdsql-mysql,Tdsql_C_Mysql (multiple values separated by commas), it indicates querying credentials of three cloud product types.<br>For the supported cloud product list, call the DescribeSupportedProducts API.</p>
	ProductName *string `json:"ProductName,omitnil,omitempty" name:"ProductName"`

	// <p>Credential encryption type</p><p>Valid values:</p><ul><li>0: KMS key encryption</li><li>1: Soft key encryption</li></ul><p>Default value: 0</p>
	EncryptType *uint64 `json:"EncryptType,omitnil,omitempty" name:"EncryptType"`

	// <p>Cloud product instance ID</p>
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

func (r *ListSecretsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListSecretsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderType")
	delete(f, "State")
	delete(f, "SearchSecretName")
	delete(f, "TagFilters")
	delete(f, "SecretType")
	delete(f, "ProductName")
	delete(f, "EncryptType")
	delete(f, "InstanceID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ListSecretsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ListSecretsResponseParams struct {
	// <p>Total number of credentials filtered by State and SearchSecretName.</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Returns the list of credential information.</p>
	SecretMetadatas []*SecretMetadata `json:"SecretMetadatas,omitnil,omitempty" name:"SecretMetadatas"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ListSecretsResponse struct {
	*tchttp.BaseResponse
	Response *ListSecretsResponseParams `json:"Response"`
}

func (r *ListSecretsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ListSecretsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ProductPrivilegeUnit struct {
	// Permission name. Currently supported options:
	// GlobalPrivileges
	// DatabasePrivileges
	// TablePrivileges
	// ColumnPrivileges
	// 
	// When the permission is DatabasePrivileges, the database name must be specified through the Database parameter;
	// 
	// When the permission is TablePrivileges, the database name and the table name in the database must be specified through the Database and TableName parameters;
	// 
	// When the permission is ColumnPrivileges, the database, the table name in the database, and the column name in the table must be specified through the Database, TableName, and CoulmnName parameters.
	PrivilegeName *string `json:"PrivilegeName,omitnil,omitempty" name:"PrivilegeName"`

	// List of permissions.
	// For Mysql, the optional permission values are:
	// 
	// 1. For GlobalPrivileges, the optional permission values are: "SELECT","INSERT","UPDATE","DELETE","CREATE", "PROCESS", "DROP","REFERENCES","INDEX","ALTER","SHOW DATABASES","CREATE TEMPORARY TABLES","LOCK TABLES","EXECUTE","CREATE VIEW","SHOW VIEW","CREATE ROUTINE","ALTER ROUTINE","EVENT","TRIGGER".
	// Note: If this parameter is not passed, the permission will be cleared.
	// 
	// 2. For DatabasePrivileges, the optional permission values are: "SELECT","INSERT","UPDATE","DELETE","CREATE", "DROP","REFERENCES","INDEX","ALTER","CREATE TEMPORARY TABLES","LOCK TABLES","EXECUTE","CREATE VIEW","SHOW VIEW","CREATE ROUTINE","ALTER ROUTINE","EVENT","TRIGGER".
	// Note: If this parameter is not passed, the permission will be cleared.
	// 
	// 3. For TablePrivileges, the optional permission values are: "SELECT","INSERT","UPDATE","DELETE","CREATE", "DROP","REFERENCES","INDEX","ALTER","CREATE VIEW","SHOW VIEW", "TRIGGER".
	// Note: If this parameter is not passed, the permission will be cleared.
	// 
	// 4. For ColumnPrivileges, the optional permission values are: "SELECT","INSERT","UPDATE","REFERENCES".
	// Note: If this parameter is not passed, the permission will be cleared.
	Privileges []*string `json:"Privileges,omitnil,omitempty" name:"Privileges"`

	// This value is valid only when PrivilegeName is DatabasePrivileges.
	Database *string `json:"Database,omitnil,omitempty" name:"Database"`

	// This value is valid only when PrivilegeName is TablePrivileges, and in this case, Database must be filled in to explicitly specify the database instance.
	TableName *string `json:"TableName,omitnil,omitempty" name:"TableName"`

	// This value is valid only when PrivilegeName is ColumnPrivileges, and in this case, the following must be filled in:
	// Database - explicitly specifies the database instance.
	// TableName - explicitly specifies the table.
	ColumnName *string `json:"ColumnName,omitnil,omitempty" name:"ColumnName"`

	// This value is valid only when PrivilegeName is SchemaPrivileges, and in this case, the following must be filled in:
	// Currently required only for PostgreSQL.
	SchemaName *string `json:"SchemaName,omitnil,omitempty" name:"SchemaName"`

	// This value is valid only when PrivilegeName is SequencePrivileges, and in this case, the following must be filled in:
	// Currently required only for PostgreSQL.
	SequenceName *string `json:"SequenceName,omitnil,omitempty" name:"SequenceName"`

	// This value is valid only when PrivilegeName is ProcedurePrivileges, and in this case, the following must be filled in:
	// Currently required only for PostgreSQL.
	ProcedureName *string `json:"ProcedureName,omitnil,omitempty" name:"ProcedureName"`

	// This value is valid only when PrivilegeName is TypePrivileges, and in this case, the following must be filled in:
	// Currently required only for PostgreSQL.
	TypeName *string `json:"TypeName,omitnil,omitempty" name:"TypeName"`

	// This value is valid only when PrivilegeName is FunctionPrivileges, and in this case, the following must be filled in:
	// Currently required only for PostgreSQL.
	FunctionName *string `json:"FunctionName,omitnil,omitempty" name:"FunctionName"`

	// This value is valid only when PrivilegeName is ViewPrivileges, and in this case, the following must be filled in:
	// Currently required only for PostgreSQL.
	ViewName *string `json:"ViewName,omitnil,omitempty" name:"ViewName"`

	// This value is valid only when PrivilegeName is MatviewPrivileges, and in this case, the following must be filled in:
	// Currently required only for PostgreSQL.
	MatviewName *string `json:"MatviewName,omitnil,omitempty" name:"MatviewName"`
}

// Predefined struct for user
type PutSecretValueRequestParams struct {
	// <p>Specifies the name of the secret to which a version is to be added.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Specifies the version number of the new secret version. This parameter is optional. If not specified, the system generates a UUID v4 and returns it through the response field VersionId.</p><p>Format: Up to 64 bytes, consisting of letters, digits, or a combination of - _ . and starting with a letter or digit.</p><p>Each call that omits VersionId generates a new version. To identify the same version or handle retries, the caller should generate and reuse VersionId. If the version number already exists, ResourceInUse.VersionIdExists is returned.</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>Binary secret information, encoded in base64.<br>You must set either SecretBinary or SecretString, but not both.</p>
	SecretBinary *string `json:"SecretBinary,omitnil,omitempty" name:"SecretBinary"`

	// <p>Plaintext of the text secret information (base64 encoding is not required). You must set either SecretBinary or SecretString, but not both.</p>
	SecretString *string `json:"SecretString,omitnil,omitempty" name:"SecretString"`

	// <p>Sets a version tag for the new version. Only Stage_Current is supported, and it is case-sensitive. This API supports custom secrets only.</p><p>Input limits: You must specify a non-empty value for either SecretString or SecretBinary, but not both.</p>
	VersionStage *string `json:"VersionStage,omitnil,omitempty" name:"VersionStage"`
}

type PutSecretValueRequest struct {
	*tchttp.BaseRequest
	
	// <p>Specifies the name of the secret to which a version is to be added.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Specifies the version number of the new secret version. This parameter is optional. If not specified, the system generates a UUID v4 and returns it through the response field VersionId.</p><p>Format: Up to 64 bytes, consisting of letters, digits, or a combination of - _ . and starting with a letter or digit.</p><p>Each call that omits VersionId generates a new version. To identify the same version or handle retries, the caller should generate and reuse VersionId. If the version number already exists, ResourceInUse.VersionIdExists is returned.</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>Binary secret information, encoded in base64.<br>You must set either SecretBinary or SecretString, but not both.</p>
	SecretBinary *string `json:"SecretBinary,omitnil,omitempty" name:"SecretBinary"`

	// <p>Plaintext of the text secret information (base64 encoding is not required). You must set either SecretBinary or SecretString, but not both.</p>
	SecretString *string `json:"SecretString,omitnil,omitempty" name:"SecretString"`

	// <p>Sets a version tag for the new version. Only Stage_Current is supported, and it is case-sensitive. This API supports custom secrets only.</p><p>Input limits: You must specify a non-empty value for either SecretString or SecretBinary, but not both.</p>
	VersionStage *string `json:"VersionStage,omitnil,omitempty" name:"VersionStage"`
}

func (r *PutSecretValueRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PutSecretValueRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	delete(f, "VersionId")
	delete(f, "SecretBinary")
	delete(f, "SecretString")
	delete(f, "VersionStage")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PutSecretValueRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PutSecretValueResponseParams struct {
	// <p>Secret name.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Newly added version number.</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PutSecretValueResponse struct {
	*tchttp.BaseResponse
	Response *PutSecretValueResponseParams `json:"Response"`
}

func (r *PutSecretValueResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PutSecretValueResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RestoreSecretRequestParams struct {
	// Specifies the name of the credential to restore.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`
}

type RestoreSecretRequest struct {
	*tchttp.BaseRequest
	
	// Specifies the name of the credential to restore.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`
}

func (r *RestoreSecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RestoreSecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RestoreSecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RestoreSecretResponseParams struct {
	// Secret name.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RestoreSecretResponse struct {
	*tchttp.BaseResponse
	Response *RestoreSecretResponseParams `json:"Response"`
}

func (r *RestoreSecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RestoreSecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RotateProductSecretRequestParams struct {
	// Name of the credential to rotate.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`
}

type RotateProductSecretRequest struct {
	*tchttp.BaseRequest
	
	// Name of the credential to rotate.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`
}

func (r *RotateProductSecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RotateProductSecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RotateProductSecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RotateProductSecretResponseParams struct {
	// This field is valid when the secret type is a cloud product secret (that is, SecretType is 1, such as MySQL, Tdsql, and other managed secrets). It returns the ID of the asynchronous rotation task.
	FlowID *int64 `json:"FlowID,omitnil,omitempty" name:"FlowID"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RotateProductSecretResponse struct {
	*tchttp.BaseResponse
	Response *RotateProductSecretResponseParams `json:"Response"`
}

func (r *RotateProductSecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RotateProductSecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SecretAccountInfo struct {
	// <p>Account name</p>
	AccountName *string `json:"AccountName,omitnil,omitempty" name:"AccountName"`

	// <p>Host for account login</p>
	Host []*string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>Account status (active/pending rotation)</p>
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>Account rotation time</p>
	RotatedTime *string `json:"RotatedTime,omitnil,omitempty" name:"RotatedTime"`
}

type SecretMetadata struct {
	// <p>Credential name</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Description of the credential</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>KMS KeyId used to encrypt the credential</p>
	KmsKeyId *string `json:"KmsKeyId,omitnil,omitempty" name:"KmsKeyId"`

	// <p>Creator UIN</p>
	CreateUin *uint64 `json:"CreateUin,omitnil,omitempty" name:"CreateUin"`

	// <p>Credential status: Enabled, Disabled, PendingDelete, Creating, Failed</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Deletion date of the credential, valid when the status is PendingDelete, in unix timestamp</p>
	DeleteTime *uint64 `json:"DeleteTime,omitnil,omitempty" name:"DeleteTime"`

	// <p>Creation time of the credential, in unix timestamp</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>KMS CMK type used to encrypt the credential. DEFAULT indicates the default key created by SecretsManager, and CUSTOMER indicates a user-specified key</p>
	KmsKeyType *string `json:"KmsKeyType,omitnil,omitempty" name:"KmsKeyType"`

	// <p>1: -- Rotation enabled; 0: -- Rotation disabled</p>
	RotationStatus *int64 `json:"RotationStatus,omitnil,omitempty" name:"RotationStatus"`

	// <p>Start time of the next rotation, in unix timestamp</p>
	NextRotationTime *uint64 `json:"NextRotationTime,omitnil,omitempty" name:"NextRotationTime"`

	// <p>0: -- User-defined credential; <br>1: -- Cloud product credential; <br>2: -- SSH key pair credential; <br>3: -- Cloud API key pair credential; <br>4: -- Redis credential;</p>
	SecretType *int64 `json:"SecretType,omitnil,omitempty" name:"SecretType"`

	// <p>Cloud product name, effective only when SecretType is 1, that is, the credential type is cloud product credential</p>
	ProductName *string `json:"ProductName,omitnil,omitempty" name:"ProductName"`

	// <p>Effective when the credential type is SSH key pair credential, used to indicate the name of the SSH key pair credential.</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>Effective when the credential type is SSH key pair credential, used to indicate the project ID to which the SSH key pair belongs.</p>
	ProjectID *int64 `json:"ProjectID,omitnil,omitempty" name:"ProjectID"`

	// <p>Effective when the credential type is SSH key pair credential, used to indicate the ID of the CVM instance associated with the SSH key pair.</p>
	AssociatedInstanceIDs []*string `json:"AssociatedInstanceIDs,omitnil,omitempty" name:"AssociatedInstanceIDs"`

	// <p>Effective when the credential type is cloud API key pair credential, used to indicate the UIN of the user to which the cloud API key pair belongs.</p>
	TargetUin *uint64 `json:"TargetUin,omitnil,omitempty" name:"TargetUin"`

	// <p>Rotation frequency, in days, effective when rotation is enabled.</p>
	RotationFrequency *int64 `json:"RotationFrequency,omitnil,omitempty" name:"RotationFrequency"`

	// <p>ID of the cloud product instance corresponding to the cloud product credential.</p>
	ResourceID *string `json:"ResourceID,omitnil,omitempty" name:"ResourceID"`

	// <p>User-specified start time of rotation.</p>
	RotationBeginTime *string `json:"RotationBeginTime,omitnil,omitempty" name:"RotationBeginTime"`

	// <p>Credential encryption type</p><p>Valid values:</p><ul><li>0: KMS key encryption</li><li>1: Soft key encryption</li></ul><p>Default value: 0</p>
	EncryptType *uint64 `json:"EncryptType,omitnil,omitempty" name:"EncryptType"`

	// <p>Credential key encryption switching in progress</p>
	EncryptSwitching *bool `json:"EncryptSwitching,omitnil,omitempty" name:"EncryptSwitching"`

	// <p>Creator UIN string</p>
	CreateUinString *string `json:"CreateUinString,omitnil,omitempty" name:"CreateUinString"`

	// <p>Owner UIN string</p><p>Used for compatibility with uint64 to prevent precision loss</p>
	TargetUinString *string `json:"TargetUinString,omitnil,omitempty" name:"TargetUinString"`
}

type Tag struct {
	// Tag key.
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// Tag value.
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type TagFilter struct {
	// Tag key.
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// Tag value.
	TagValue []*string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

// Predefined struct for user
type UpdateDescriptionRequestParams struct {
	// Specifies the name of the credential whose description is to be updated.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// New description, with a maximum length of 2048 bytes.
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type UpdateDescriptionRequest struct {
	*tchttp.BaseRequest
	
	// Specifies the name of the credential whose description is to be updated.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// New description, with a maximum length of 2048 bytes.
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *UpdateDescriptionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateDescriptionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateDescriptionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateDescriptionResponseParams struct {
	// Secret name.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateDescriptionResponse struct {
	*tchttp.BaseResponse
	Response *UpdateDescriptionResponseParams `json:"Response"`
}

func (r *UpdateDescriptionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateDescriptionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateRotationStatusRequestParams struct {
	// Name of the cloud product credential.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// Indicates whether rotation is enabled.
	// true -- rotation is enabled;
	// false -- rotation is disabled.
	EnableRotation *bool `json:"EnableRotation,omitnil,omitempty" name:"EnableRotation"`

	// Rotation period in days. Valid range: 30 to 365.
	Frequency *int64 `json:"Frequency,omitnil,omitempty" name:"Frequency"`

	// User-defined expected rotation start time in the format of 2006-01-02 15:04:05.
	// If EnableRotation is true and RotationBeginTime is not specified, the current time is used by default.
	RotationBeginTime *string `json:"RotationBeginTime,omitnil,omitempty" name:"RotationBeginTime"`
}

type UpdateRotationStatusRequest struct {
	*tchttp.BaseRequest
	
	// Name of the cloud product credential.
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// Indicates whether rotation is enabled.
	// true -- rotation is enabled;
	// false -- rotation is disabled.
	EnableRotation *bool `json:"EnableRotation,omitnil,omitempty" name:"EnableRotation"`

	// Rotation period in days. Valid range: 30 to 365.
	Frequency *int64 `json:"Frequency,omitnil,omitempty" name:"Frequency"`

	// User-defined expected rotation start time in the format of 2006-01-02 15:04:05.
	// If EnableRotation is true and RotationBeginTime is not specified, the current time is used by default.
	RotationBeginTime *string `json:"RotationBeginTime,omitnil,omitempty" name:"RotationBeginTime"`
}

func (r *UpdateRotationStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRotationStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	delete(f, "EnableRotation")
	delete(f, "Frequency")
	delete(f, "RotationBeginTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateRotationStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateRotationStatusResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateRotationStatusResponse struct {
	*tchttp.BaseResponse
	Response *UpdateRotationStatusResponseParams `json:"Response"`
}

func (r *UpdateRotationStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateRotationStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateSecretRequestParams struct {
	// <p>Specifies the name of the credential content to update.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Specifies the existing version number whose content is to be updated or version label is to be set. This parameter is required.</p><p>If VersionStage is specified, the label is migrated to this version. If the target version does not exist, ResourceNotFound is returned. If the credential is in the PendingCreate or CreateFailed state, FailedOperation is returned.</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>New binary credential content, which must be Base64-encoded. Only custom credentials support content update through this API.</p><p>Input limits: If VersionStage is not specified, one and only one of SecretString and SecretBinary must be non-empty. If VersionStage is specified, both can be omitted to only migrate the label, but they cannot be non-empty at the same time. For cloud product credentials and Redis/MongoDB credentials, both fields must be omitted.</p>
	SecretBinary *string `json:"SecretBinary,omitnil,omitempty" name:"SecretBinary"`

	// <p>New text credential content, which does not need to be Base64-encoded. Only custom credentials support content update through this API.</p><p>Input limits: If VersionStage is not specified, one and only one of SecretString and SecretBinary must be non-empty. If VersionStage is specified, both can be omitted to only migrate the label, but they cannot be non-empty at the same time. For cloud product credentials and Redis/MongoDB credentials, both fields must be omitted.</p>
	SecretString *string `json:"SecretString,omitnil,omitempty" name:"SecretString"`

	// <p>Sets or migrates the Stage_Current label to the existing version specified by VersionId. This parameter is case-sensitive.</p><p>Input limits: This parameter supports custom credentials, cloud product credentials, and Redis/MongoDB credentials. VersionId is required.</p><p>For custom credentials, you can set only the label or update the content at the same time. SecretString and SecretBinary cannot be non-empty at the same time. For cloud product credentials and Redis/MongoDB credentials, only label operations are supported, and both content fields must be omitted. The label is bound to the version number, and the original rotation process remains unchanged. Binding a historical version does not guarantee that the account and password are still valid.</p>
	VersionStage *string `json:"VersionStage,omitnil,omitempty" name:"VersionStage"`
}

type UpdateSecretRequest struct {
	*tchttp.BaseRequest
	
	// <p>Specifies the name of the credential content to update.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Specifies the existing version number whose content is to be updated or version label is to be set. This parameter is required.</p><p>If VersionStage is specified, the label is migrated to this version. If the target version does not exist, ResourceNotFound is returned. If the credential is in the PendingCreate or CreateFailed state, FailedOperation is returned.</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>New binary credential content, which must be Base64-encoded. Only custom credentials support content update through this API.</p><p>Input limits: If VersionStage is not specified, one and only one of SecretString and SecretBinary must be non-empty. If VersionStage is specified, both can be omitted to only migrate the label, but they cannot be non-empty at the same time. For cloud product credentials and Redis/MongoDB credentials, both fields must be omitted.</p>
	SecretBinary *string `json:"SecretBinary,omitnil,omitempty" name:"SecretBinary"`

	// <p>New text credential content, which does not need to be Base64-encoded. Only custom credentials support content update through this API.</p><p>Input limits: If VersionStage is not specified, one and only one of SecretString and SecretBinary must be non-empty. If VersionStage is specified, both can be omitted to only migrate the label, but they cannot be non-empty at the same time. For cloud product credentials and Redis/MongoDB credentials, both fields must be omitted.</p>
	SecretString *string `json:"SecretString,omitnil,omitempty" name:"SecretString"`

	// <p>Sets or migrates the Stage_Current label to the existing version specified by VersionId. This parameter is case-sensitive.</p><p>Input limits: This parameter supports custom credentials, cloud product credentials, and Redis/MongoDB credentials. VersionId is required.</p><p>For custom credentials, you can set only the label or update the content at the same time. SecretString and SecretBinary cannot be non-empty at the same time. For cloud product credentials and Redis/MongoDB credentials, only label operations are supported, and both content fields must be omitted. The label is bound to the version number, and the original rotation process remains unchanged. Binding a historical version does not guarantee that the account and password are still valid.</p>
	VersionStage *string `json:"VersionStage,omitnil,omitempty" name:"VersionStage"`
}

func (r *UpdateSecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateSecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SecretName")
	delete(f, "VersionId")
	delete(f, "SecretBinary")
	delete(f, "SecretString")
	delete(f, "VersionStage")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateSecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateSecretResponseParams struct {
	// <p>Credential name.</p>
	SecretName *string `json:"SecretName,omitnil,omitempty" name:"SecretName"`

	// <p>Credential version number.</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateSecretResponse struct {
	*tchttp.BaseResponse
	Response *UpdateSecretResponseParams `json:"Response"`
}

func (r *UpdateSecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateSecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type VersionInfo struct {
	// <p>Version number</p>
	VersionId *string `json:"VersionId,omitnil,omitempty" name:"VersionId"`

	// <p>Creation time, unix timestamp.</p>
	CreateTime *uint64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>List of public version tags held by this version, used to view tag targets.</p><p>Custom, cloud product, and Redis/MongoDB secrets return this field in the version list, containing only Stage_Current. An empty array [] is returned when there are no tags.</p>
	VersionStages []*string `json:"VersionStages,omitnil,omitempty" name:"VersionStages"`
}