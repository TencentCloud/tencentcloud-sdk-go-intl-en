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
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/json"
)

type AIGWACLSubject struct {
	// <p>Authorization principal ID.</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>Authorization principal name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type AIGWAISourceProbeInfo struct {
	// <p>Detected database server version.</p>
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>Connection time consumed by this probe, in milliseconds.</p>
	LatencyMs *int64 `json:"LatencyMs,omitnil,omitempty" name:"LatencyMs"`
}

type AIGWAKSKCredentialConfig struct {
	// <p>AccessKeyId</p>
	AccessKeyId *string `json:"AccessKeyId,omitnil,omitempty" name:"AccessKeyId"`

	// <p>SecretAccessKey</p>
	SecretAccessKey *string `json:"SecretAccessKey,omitnil,omitempty" name:"SecretAccessKey"`
}

type AIGWAllowedModel struct {
	// <p>Model name.</p>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>Model provider identifier. Fill in as required by the corresponding API. It may be omitted in historical responses.</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`
}

type AIGWAuthModelScopeItem struct {
	// <p>Authorized subject ID, such as consumer group or consumer.</p>
	PrincipalId *string `json:"PrincipalId,omitnil,omitempty" name:"PrincipalId"`

	// <p>Authorized subject name, such as consumer group or consumer.</p>
	PrincipalName *string `json:"PrincipalName,omitnil,omitempty" name:"PrincipalName"`

	// <p>Original configuration of model scope.</p>
	ModelScope *AIGWModelScope `json:"ModelScope,omitnil,omitempty" name:"ModelScope"`

	// <p>List of available model names after MAG expansion and order-preserving deduplication.</p>
	EffectiveModelNames []*string `json:"EffectiveModelNames,omitnil,omitempty" name:"EffectiveModelNames"`

	// <p>Final effective model and provider details.</p>
	EffectiveAllowedModels []*AIGWAllowedModel `json:"EffectiveAllowedModels,omitnil,omitempty" name:"EffectiveAllowedModels"`
}

type AIGWAutoRouteConfig struct {
	// <p>Default ModelService ID that belongs to this instance. Requests are forwarded to this service when no intent is matched, the confidence is below the threshold, or recognition fails.</p>
	DefaultModelServiceId *string `json:"DefaultModelServiceId,omitnil,omitempty" name:"DefaultModelServiceId"`

	// <p>ModelService ID used for intent recognition at runtime. It must belong to the current gateway.</p>
	IntentModelServiceId *string `json:"IntentModelServiceId,omitnil,omitempty" name:"IntentModelServiceId"`

	// <p>At least 2 rules are required. Intents cannot be duplicated, and targets must cover at least 2 different model services. The maximum number of rules is validated against the AutoRouteRuleCount quota of the gateway instance.</p>
	Rules []*AIGWAutoRouteRule `json:"Rules,omitnil,omitempty" name:"Rules"`

	// <p>Required for creation and modification. Valid range: 0–1.</p>
	ConfidenceThreshold *float64 `json:"ConfidenceThreshold,omitnil,omitempty" name:"ConfidenceThreshold"`

	// <p>Name of the default model service. Returned only in query responses and ignored during saving.</p>
	DefaultModelServiceName *string `json:"DefaultModelServiceName,omitnil,omitempty" name:"DefaultModelServiceName"`

	// <p>Name of the intent recognition model service. Returned only in query responses and ignored during saving.</p>
	IntentModelServiceName *string `json:"IntentModelServiceName,omitnil,omitempty" name:"IntentModelServiceName"`

	// <p>Whether to enable intelligent compression. Defaults to false. When enabled, the platform compresses tool result content based on built-in configurations and automatically selects a compressor based on the content type. CCR can retrieve the original text. The instance must be eligible for context compression. Otherwise, OperationDenied.OperationDenied is returned. When modifying the model API, full replacement is used. If this field is not passed, it is equivalent to disabling. When the routing policy is changed to a non-AUTO policy, this feature is automatically disabled. Query returns the current switch. For the effective progress, see CompressionStatus.</p>
	CompressionEnabled *bool `json:"CompressionEnabled,omitnil,omitempty" name:"CompressionEnabled"`

	// <p>Intelligent compression status. Read-only. Returned only in query responses and ignored during submission. Valid values: Disabled: Not enabled. Enabling: Being enabled (resource preparation and configuration delivery are in progress). Enabled: Effective. Disabling: Being disabled. Failed: Failed (see CompressionError for the reason).</p>
	CompressionStatus *string `json:"CompressionStatus,omitnil,omitempty" name:"CompressionStatus"`

	// <p>Reason for intelligent compression failure. Read-only. Returned only in query responses and ignored during submission. When CompressionStatus is Failed, this field contains the desensitized failure reason, up to 256 characters. Otherwise, it is an empty string.</p>
	CompressionError *string `json:"CompressionError,omitnil,omitempty" name:"CompressionError"`
}

type AIGWAutoRouteRule struct {
	// <p>Target model service ID. It must belong to ListModelServiceId of this model API.</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>Built-in intent code. Use either this parameter or IntentId.</p><p>Enumeration values:</p><ul><li>Coder: Code writing</li><li>Math: Mathematical calculation</li><li>Translation: Translation</li><li>Flash: Quick Q&A</li><li>Complex: Complex reasoning</li></ul>
	IntentCode *string `json:"IntentCode,omitnil,omitempty" name:"IntentCode"`

	// <p>Custom intent ID. Use either this parameter or IntentCode.</p>
	IntentId *string `json:"IntentId,omitnil,omitempty" name:"IntentId"`

	// <p>Display name of the intent. Returned only in query responses and ignored during saving.</p>
	IntentName *string `json:"IntentName,omitnil,omitempty" name:"IntentName"`

	// <p>Name of the target model service. Returned only in query responses and ignored during saving.</p>
	ModelServiceName *string `json:"ModelServiceName,omitnil,omitempty" name:"ModelServiceName"`

	// <p>Current specified model name of the target service. Returned only in query responses and ignored during saving.</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>Rule source. If not specified, Manual is saved. Valid values: Recommend (intelligent recommendation) and Manual (manually added).</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`
}

type AIGWBasicCredentialConfig struct {
	// <p>Password.</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>Username.</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`
}

type AIGWBearerTokenCredentialConfig struct {
	// <p>Token credential.</p>
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`
}

type AIGWCAMCredentialConfig struct {
	// <p>SecretId</p>
	SecretId *string `json:"SecretId,omitnil,omitempty" name:"SecretId"`

	// <p>SecretKey</p>
	SecretKey *string `json:"SecretKey,omitnil,omitempty" name:"SecretKey"`
}

type AIGWCacheAwareRouteCandidate struct {
	// <p>ModelService ID.</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>ModelService name.</p>
	ModelServiceName *string `json:"ModelServiceName,omitnil,omitempty" name:"ModelServiceName"`
}

type AIGWCacheAwareRouteConfig struct {
	// <p>List of model services for prefix cache-aware routing.</p>
	Candidates []*AIGWCacheAwareRouteCandidate `json:"Candidates,omitnil,omitempty" name:"Candidates"`
}

type AIGWChangeSummary struct {
	// <p>Number of breaking changes.</p>
	Breaking *uint64 `json:"Breaking,omitnil,omitempty" name:"Breaking"`

	// <p>Number of compatible changes.</p>
	Compatible *uint64 `json:"Compatible,omitnil,omitempty" name:"Compatible"`
}

type AIGWCommonResult struct {
	// <p>Whether it is successful.</p>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`
}

type AIGWConsumerGroupAIQuotaAllocationResult struct {
	// <p>Total of the effective organization quotas of subordinate branches and the enabled quota configurations of all direct members of the current group. Neither custom nor synchronized organizations are filtered by IsPrimary. The total is accumulated based on the first-level effective budget boundary of each branch. If an intermediate node has no effective quota, the expansion continues downward. The same resource rule is counted only once. This does not include the rules of the current group itself and is not the actual usage.</p>
	AllocatedQuota *int64 `json:"AllocatedQuota,omitnil,omitempty" name:"AllocatedQuota"`

	// <p>Recommended total configurable quota. For both custom and synchronized organizations, the nearest effective quota ancestor of the same type and period is searched along all parent paths. After deducting the effective allocations of other branches and direct members of each ancestor, the minimum recommended value among all paths is used. The original occupancy of the current subtree is excluded, and shared resources that can still be reached from other branches continue to be counted and deduplicated. This field is omitted when no effective ancestor quota exists on any parent path, indicating that there is no upper-level quota constraint. 0 indicates that the recommended space is exhausted. This is not the additional amount that can be allocated and is not used for save validation.</p>
	SuggestedQuotaLimit *int64 `json:"SuggestedQuotaLimit,omitnil,omitempty" name:"SuggestedQuotaLimit"`
}

type AIGWConsumerGroupAIQuotaListResult struct {
	// <p>Total number of rules after filtering and before pagination.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Paginated quota details. An empty result is [].</p>
	DataList []*AIGWQuotaRelationListItem `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>Alarm statistics after filtering by relationship scope, QuotaType, and PeriodUnit. This is not affected by AlarmLevels or pagination.</p>
	AlarmStatistics *AIGWQuotaAlarmStatistics `json:"AlarmStatistics,omitnil,omitempty" name:"AlarmStatistics"`

	// <p>Opaque digest of the current organization directory version. It is for diagnostic purposes only and is not a save parameter or concurrency lock.</p>
	OrganizationRevision *string `json:"OrganizationRevision,omitnil,omitempty" name:"OrganizationRevision"`
}

type AIGWConsumerGroupBrief struct {
	// <p>Consumer group name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Consumer group Id.</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>Current display path of the consumer group (organization node). Optional. When the gateway version is 3.9.8 or later, TokenUsageList is populated from the current directory of Kong CP to display the location of the group to which the consumer directly belongs. A deterministic path is used for multiple parent nodes. This parameter can be omitted for earlier versions, when no path is available, or for APIs that do not populate this metadata. The frontend falls back to Name when this parameter is absent.</p>
	ConsumerGroupPath *string `json:"ConsumerGroupPath,omitnil,omitempty" name:"ConsumerGroupPath"`
}

type AIGWConsumerModelScope struct {
	// <p>Effective model scope type of the consumer.</p><p>Enumeration values:</p><ul><li>INHERIT: Inherits the effective model scope of the consumer group.</li><li>ALLOWLIST: Custom allowlist, which must be a subset of the effective model set of the group for this resource.</li></ul>
	ScopeType *string `json:"ScopeType,omitnil,omitempty" name:"ScopeType"`

	// <p>Model authorization allowlist.</p>
	AllowList []*string `json:"AllowList,omitnil,omitempty" name:"AllowList"`

	// <p>Model and provider details.</p>
	AllowedModels []*AIGWAllowedModel `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`
}

type AIGWCreateMCPRouteResult struct {
	// <p>Route ID.</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>Result.</p>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`
}

type AIGWCrossServiceFallbackConfig struct {
	// <p>Trigger condition.</p><p>Enumeration values:</p><ul><li>ServiceUnavailable: service unavailable</li><li>ConnectionTimeout: connection timed out</li><li>RateLimited: rate limited</li></ul>
	TriggerConditions []*string `json:"TriggerConditions,omitnil,omitempty" name:"TriggerConditions"`

	// <p>Fallback service chain.</p>
	FallbackServiceChain []*AIGWFallbackServiceItem `json:"FallbackServiceChain,omitnil,omitempty" name:"FallbackServiceChain"`

	// <p>Quota downgrade trigger configuration.</p>
	QuotaFallbackTrigger *AIGWLLMQuotaFallbackTrigger `json:"QuotaFallbackTrigger,omitnil,omitempty" name:"QuotaFallbackTrigger"`
}

type AIGWCustomDesensitizeRule struct {
	// <p>Rule name, which must be unique within the same configuration. The maximum length is 64 characters.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>RE2-compatible regular expression.</p>
	Pattern *string `json:"Pattern,omitnil,omitempty" name:"Pattern"`

	// <p>Masking format in log scenarios and placeholder in forwarding scenarios. The maximum length is 64 characters.</p>
	MaskFormat *string `json:"MaskFormat,omitnil,omitempty" name:"MaskFormat"`

	// <p>Whether to enable a single custom rule.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`
}

type AIGWCustomHeaderCredentialConfig struct {
	// <p>Header name.</p>
	HeaderName *string `json:"HeaderName,omitnil,omitempty" name:"HeaderName"`

	// <p>Header value.</p>
	HeaderValue *string `json:"HeaderValue,omitnil,omitempty" name:"HeaderValue"`
}

type AIGWDBMappingConfig struct {
	// <p>Mapping mode.</p><p>Enumeration values:</p><ul><li>table: table-level</li><li>database: database-level</li></ul>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>Database service source ID.</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>Bound database name.</p>
	Database *string `json:"Database,omitnil,omitempty" name:"Database"`

	// <p>Source display name.</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`
}

type AIGWESConfig struct {
	// <p>ip address.</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>Port.</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>ES username.</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>ES password.</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>Id of the ES inference model.</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>ES configuration ID.</p>
	ESConfigId *string `json:"ESConfigId,omitnil,omitempty" name:"ESConfigId"`

	// <p>ES configuration name.</p>
	ESConfigName *string `json:"ESConfigName,omitnil,omitempty" name:"ESConfigName"`
}

type AIGWExactCacheConfig struct {
	// <p>Enable precise cache.</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>Cache timeout period.</p>
	TTL *int64 `json:"TTL,omitnil,omitempty" name:"TTL"`

	// <p>Cache policy.</p>
	CacheKeyStrategy *string `json:"CacheKeyStrategy,omitnil,omitempty" name:"CacheKeyStrategy"`

	// <p>Cache dimension.</p><p>Valid values:</p><ul><li>OnlyMessage: Message only</li><li>MessageWithTool: Message and tool</li></ul>
	CacheKeyDimension *string `json:"CacheKeyDimension,omitnil,omitempty" name:"CacheKeyDimension"`

	// <p>Maximum conversation depth.</p>
	MaxChainDepth *int64 `json:"MaxChainDepth,omitnil,omitempty" name:"MaxChainDepth"`

	// <p>redis configuration.</p>
	RedisConfig *AIGWRedisConfig `json:"RedisConfig,omitnil,omitempty" name:"RedisConfig"`
}

type AIGWFallbackServiceItem struct {
	// <p>ModelService ID.</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>ModelService name.</p>
	ModelServiceName *string `json:"ModelServiceName,omitnil,omitempty" name:"ModelServiceName"`
}

type AIGWForwardDesensitizeConfig struct {
	// <p>Master switch for forwarding data masking configuration.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Built-in rule types: Phone, IdCard, BankCard, Email, IP, and Name.</p>
	PredefinedRuleTypes []*string `json:"PredefinedRuleTypes,omitnil,omitempty" name:"PredefinedRuleTypes"`

	// <p>Custom rules. A maximum of 20 rules is allowed.</p>
	CustomRules []*AIGWCustomDesensitizeRule `json:"CustomRules,omitnil,omitempty" name:"CustomRules"`

	// <p>Placeholder format for built-in rules. The maximum length is 32 characters. If this parameter is left empty, the default value is [{type}].</p>
	PlaceholderFormat *string `json:"PlaceholderFormat,omitnil,omitempty" name:"PlaceholderFormat"`

	// <p>Handling of data masking failures: Reject (reject the request) or Skip (skip data masking and forward the request).</p>
	OnFailure *string `json:"OnFailure,omitnil,omitempty" name:"OnFailure"`
}

type AIGWGatewayVerifyConfig struct {
	// <p>Whether to enable gateway signature verification.</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>Gateway signature verification type.</p><p>Valid values:</p><ul><li>OAuth: OAuth2</li></ul>
	VerifyType *string `json:"VerifyType,omitnil,omitempty" name:"VerifyType"`

	// <p>OAuth2 signature verification configuration.</p>
	OAuthConfig *AIGWGatewayVerifyOAuthConfig `json:"OAuthConfig,omitnil,omitempty" name:"OAuthConfig"`
}

type AIGWGatewayVerifyOAuthConfig struct {
	// <p>Token verification method.</p><p>Valid values:</p><ul><li>JWTJWKS: JWTJWKS</li><li>Introspection: Introspection</li></ul><p>After switching the method, fields specific to the other method do not take effect.</p>
	VerifyMethod *string `json:"VerifyMethod,omitnil,omitempty" name:"VerifyMethod"`

	// <p>Token issuer, used to verify iss. Required when VerifyMethod=JWTJWKS.</p>
	Issuer *string `json:"Issuer,omitnil,omitempty" name:"Issuer"`

	// <p>JWKS URL.</p><p>Input restrictions: required when VerifyMethod=JWTJWKS.</p>
	JwksUri *string `json:"JwksUri,omitnil,omitempty" name:"JwksUri"`

	// <p>Verifies aud.</p>
	Audience *string `json:"Audience,omitnil,omitempty" name:"Audience"`

	// <p>JWKS cache duration in seconds. Default value: 3600. Must be greater than 0.</p><p>Default value: 3600</p>
	JwksCacheTtl *uint64 `json:"JwksCacheTtl,omitnil,omitempty" name:"JwksCacheTtl"`

	// <p>Token introspection endpoint.</p><p>Input restrictions: required when VerifyMethod=Introspection.</p>
	IntrospectionEndpoint *string `json:"IntrospectionEndpoint,omitnil,omitempty" name:"IntrospectionEndpoint"`

	// <p>Client ID used to call the introspection endpoint.</p><p>Input restrictions: required when VerifyMethod=Introspection.</p>
	IntrospectionClientId *string `json:"IntrospectionClientId,omitnil,omitempty" name:"IntrospectionClientId"`

	// <p>Client Secret used to call the introspection endpoint.</p><p>Input restrictions: required when VerifyMethod=Introspection.</p><p>Encrypted for storage. Masked in queries regardless of the Enable status.</p>
	IntrospectionClientSecret *string `json:"IntrospectionClientSecret,omitnil,omitempty" name:"IntrospectionClientSecret"`

	// <p>Introspection result cache duration in seconds.</p><p>Default value: 60</p><p>0 indicates no caching.</p>
	IntrospectionCacheTtl *uint64 `json:"IntrospectionCacheTtl,omitnil,omitempty" name:"IntrospectionCacheTtl"`

	// <p>Comma-separated scope allowlist. The token must match one of the scopes; otherwise, 401 is returned.</p>
	ScopeWhitelist *string `json:"ScopeWhitelist,omitnil,omitempty" name:"ScopeWhitelist"`

	// <p>Header name from which the caller token is read.</p><p>Default value: Authorization</p>
	TokenHeader *string `json:"TokenHeader,omitnil,omitempty" name:"TokenHeader"`
}

type AIGWHeaderRule struct {
	// <p>Header Key.</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Header matching rule.</p><p>Enumeration values:</p><ul><li>Exact</li><li>Prefix</li><li>Regex</li></ul>
	MatchType *string `json:"MatchType,omitnil,omitempty" name:"MatchType"`

	// <p>Value to match for the Header.</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type AIGWHealthCheckSetting struct {
	// <p>Health check type.</p><p>Valid values:</p><ul><li>MCP: Standard MCP.</li><li>HTTP: HTTP.</li></ul>
	HealthCheckType *string `json:"HealthCheckType,omitnil,omitempty" name:"HealthCheckType"`

	// <p>Health check interval.</p>
	HealthCheckIntervalSecond *uint64 `json:"HealthCheckIntervalSecond,omitnil,omitempty" name:"HealthCheckIntervalSecond"`

	// <p>Health check timeout period.</p>
	HealthCheckTimeout *uint64 `json:"HealthCheckTimeout,omitnil,omitempty" name:"HealthCheckTimeout"`

	// <p>Failure threshold for health checks.</p>
	HealthCheckFailThreshold *uint64 `json:"HealthCheckFailThreshold,omitnil,omitempty" name:"HealthCheckFailThreshold"`

	// <p>Recovery threshold for health checks.</p>
	HealthCheckRecoverThreshold *uint64 `json:"HealthCheckRecoverThreshold,omitnil,omitempty" name:"HealthCheckRecoverThreshold"`

	// <p>Health check path.</p>
	HealthCheckPath *string `json:"HealthCheckPath,omitnil,omitempty" name:"HealthCheckPath"`

	// <p>Health check method.</p>
	HealthCheckMethod *string `json:"HealthCheckMethod,omitnil,omitempty" name:"HealthCheckMethod"`

	// <p>Custom status code range for health checks. Format of each item: ^\d{3}-\d{3}$. 200 ≤ start ≤ end ≤ 599. Up to 10 items.</p>
	HealthyHttpStatusRanges []*string `json:"HealthyHttpStatusRanges,omitnil,omitempty" name:"HealthyHttpStatusRanges"`

	// <p>Custom status code array for health checks. 200 ≤ code ≤ 599. Up to 20 items.</p>
	HealthyHttpStatuses []*int64 `json:"HealthyHttpStatuses,omitnil,omitempty" name:"HealthyHttpStatuses"`

	// <p>Status code mode.</p><p>Enumeration values:</p><ul><li>default: Built-in default determination (2xx). Non-empty sets are not accepted.</li><li>custom: Custom set. An empty set means no match. If not passed, the existing value is retained.</li></ul>
	HealthyStatusMode *string `json:"HealthyStatusMode,omitnil,omitempty" name:"HealthyStatusMode"`
}

type AIGWIntentRoute struct {
	// <p>ID of the intent recognition model.</p>
	IntentModelServiceId *string `json:"IntentModelServiceId,omitnil,omitempty" name:"IntentModelServiceId"`

	// <p>Confidence.</p>
	ConfidenceThreshold *float64 `json:"ConfidenceThreshold,omitnil,omitempty" name:"ConfidenceThreshold"`

	// <p>Default service ID.</p>
	DefaultModelServiceId *string `json:"DefaultModelServiceId,omitnil,omitempty" name:"DefaultModelServiceId"`

	// <p>Rule.</p>
	Rules []*AIGWIntentRouteRule `json:"Rules,omitnil,omitempty" name:"Rules"`

	// <p>Standard model name corresponding to the default routing target DefaultModelServiceId. An empty value indicates that it is not configured. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.</p>
	DefaultStandardModelName *string `json:"DefaultStandardModelName,omitnil,omitempty" name:"DefaultStandardModelName"`

	// <p>Standard model name corresponding to IntentModelServiceId that performs intent recognition. An empty value indicates that it is not configured. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.</p>
	IntentStandardModelName *string `json:"IntentStandardModelName,omitnil,omitempty" name:"IntentStandardModelName"`
}

type AIGWIntentRouteRule struct {
	// <p>Intent code.</p><p>Enumeration values:</p><ul><li>Coder: code writing</li><li>Math: mathematical calculation</li><li>Translation: translation</li><li>Flash: quick Q&A</li><li>Complex: complex reasoning</li></ul>
	IntentCode *string `json:"IntentCode,omitnil,omitempty" name:"IntentCode"`

	// <p>ModelService ID.</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>Intent ID.</p>
	IntentId *string `json:"IntentId,omitnil,omitempty" name:"IntentId"`

	// <p>Intent name.</p>
	IntentName *string `json:"IntentName,omitnil,omitempty" name:"IntentName"`

	// <p>Standard model name corresponding to the target ModelServiceId in the current intent routing rule. An empty value indicates that it is not configured. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`

	// <p>Secondary routing configuration for intent routing.</p>
	Target *AIGWIntentRouteTarget `json:"Target,omitnil,omitempty" name:"Target"`
}

type AIGWIntentRouteTarget struct {
	// <p>Policy for secondary routing.</p>
	SelectedTypes []*string `json:"SelectedTypes,omitnil,omitempty" name:"SelectedTypes"`

	// <p>Weighted routing configuration.</p>
	WeightedConfig []*CloudNativeAPIGatewayLLMModelServiceRouteWeightedStrategy `json:"WeightedConfig,omitnil,omitempty" name:"WeightedConfig"`

	// <p>Delayed routing configuration.</p>
	LatencyPriorityConfig *AIGWLatencyPriorityConfig `json:"LatencyPriorityConfig,omitnil,omitempty" name:"LatencyPriorityConfig"`
}

type AIGWJWTAuthPluginConfig struct {
	// <p>List of signed header names.</p>
	HeaderNames []*string `json:"HeaderNames,omitnil,omitempty" name:"HeaderNames"`

	// <p>List of signed cookie names.</p>
	CookieNames []*string `json:"CookieNames,omitnil,omitempty" name:"CookieNames"`

	// <p>List of signed URL parameter names.</p>
	URIParamNames []*string `json:"URIParamNames,omitnil,omitempty" name:"URIParamNames"`

	// <p>Consumer identifier.</p>
	KeyClaimName *string `json:"KeyClaimName,omitnil,omitempty" name:"KeyClaimName"`

	// <p>Standard consumer validation.</p><p>Enumeration values:</p><ul><li>exp: exp</li><li>nbf: nbf</li></ul>
	ClaimsToVerify []*string `json:"ClaimsToVerify,omitnil,omitempty" name:"ClaimsToVerify"`

	// <p>Maximum validity period.</p>
	MaximumExpiration *int64 `json:"MaximumExpiration,omitnil,omitempty" name:"MaximumExpiration"`

	// <p>Whether Base64 encoding is used.</p>
	SecretIsBase64 *bool `json:"SecretIsBase64,omitnil,omitempty" name:"SecretIsBase64"`

	// <p>CORS preflight verification.</p>
	RunOnPreFlight *bool `json:"RunOnPreFlight,omitnil,omitempty" name:"RunOnPreFlight"`
}

type AIGWJWTCredentialConfig struct {
	// <p>Signature algorithm. Valid values: HS256, HS384, HS512, RS256, RS384, RS512, ES256, ES384, and ES512.</p>
	Algorithm *string `json:"Algorithm,omitnil,omitempty" name:"Algorithm"`

	// <p>JWT consumer identifier, iss claim.</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Public key in PEM format for RS/ES. Required only when Algorithm is RS256/RS384/RS512/ES256/ES384/ES512. Leave empty for HS*.</p>
	RSAPublicKey *string `json:"RSAPublicKey,omitnil,omitempty" name:"RSAPublicKey"`

	// <p>HS symmetric key. Required only when Algorithm is HS256/HS384/HS512. Leave empty for RS/ES*.</p>
	Secret *string `json:"Secret,omitnil,omitempty" name:"Secret"`
}

type AIGWKVMatch struct {
	// <p>Key.</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Value.</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>Operation type.</p>
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`
}

type AIGWLLMCacheConfig struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>ModelAPI: model API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Resource ID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Resource name.</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>Whether to enable.</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>Precise cache configuration.</p>
	ExactCache *AIGWExactCacheConfig `json:"ExactCache,omitnil,omitempty" name:"ExactCache"`

	// <p>Semantic cache configuration.</p>
	SemanticCache *AIGWSemanticCacheConfig `json:"SemanticCache,omitnil,omitempty" name:"SemanticCache"`

	// <p>Enable cache isolation.</p>
	EnableCacheIsolation *bool `json:"EnableCacheIsolation,omitnil,omitempty" name:"EnableCacheIsolation"`

	// <p>Cache isolation dimension.</p>
	CacheIsolationDimension *string `json:"CacheIsolationDimension,omitnil,omitempty" name:"CacheIsolationDimension"`

	// <p>Cache only successful requests.</p>
	CacheOnlySuccess *bool `json:"CacheOnlySuccess,omitnil,omitempty" name:"CacheOnlySuccess"`

	// <p>Cache header identifier.</p>
	CacheHeaderIndicator *bool `json:"CacheHeaderIndicator,omitnil,omitempty" name:"CacheHeaderIndicator"`

	// <p>List of cache types.</p>
	CacheTypes []*string `json:"CacheTypes,omitnil,omitempty" name:"CacheTypes"`

	// <p>Creation time.</p><p>Format: yyyy-MM-dd HH-mm-ss.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Modification time.</p><p>Format: yyyy-MM-dd HH-mm-ss.</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`
}

type AIGWLLMCacheConfigList struct {
	// <p>Data list.</p>
	DataList []*AIGWLLMCacheConfig `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>Total.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type AIGWLLMCacheConfigStatistics struct {
	// <p>Total number of enabled items.</p>
	EnabledCount *int64 `json:"EnabledCount,omitnil,omitempty" name:"EnabledCount"`

	// <p>Number of precise caches.</p>
	ExactCacheCount *int64 `json:"ExactCacheCount,omitnil,omitempty" name:"ExactCacheCount"`

	// <p>Number of semantic caches.</p>
	SemanticCacheCount *int64 `json:"SemanticCacheCount,omitnil,omitempty" name:"SemanticCacheCount"`

	// <p>Total number of cache configurations.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type AIGWLLMHealthCheckSetting struct {
	// <p>Failure threshold for health checks.</p>
	HealthCheckFailThreshold *uint64 `json:"HealthCheckFailThreshold,omitnil,omitempty" name:"HealthCheckFailThreshold"`

	// <p>Health check interval.</p>
	HealthCheckIntervalSecond *uint64 `json:"HealthCheckIntervalSecond,omitnil,omitempty" name:"HealthCheckIntervalSecond"`

	// <p>Recovery threshold for health checks.</p>
	HealthCheckRecoverThreshold *uint64 `json:"HealthCheckRecoverThreshold,omitnil,omitempty" name:"HealthCheckRecoverThreshold"`

	// <p>Health check timeout period.</p>
	HealthCheckTimeout *uint64 `json:"HealthCheckTimeout,omitnil,omitempty" name:"HealthCheckTimeout"`

	// <p>Health check path.</p>
	HealthCheckPath *string `json:"HealthCheckPath,omitnil,omitempty" name:"HealthCheckPath"`
}

type AIGWLLMIPRestrictionResult struct {
	// <p>Whether to enable the feature.</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>Restriction type.</p><p>Enumeration values:</p><ul><li>whiteList: allowlist</li><li>blackList: blocklist</li></ul>
	RestrictionType *string `json:"RestrictionType,omitnil,omitempty" name:"RestrictionType"`

	// <p>List of IPs or CIDRs. Each item must be a valid IP/CIDR (IPv4/IPv6 supported).</p>
	AddressList []*string `json:"AddressList,omitnil,omitempty" name:"AddressList"`
}

type AIGWLLMModelBillingCatalog struct {
	// Stable catalog ID. The new ID is a 32-bit UUID without hyphens, which is used by the client as the return value.
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// Catalog version. Submit it as-is when saving the unit price.
	CatalogVersion *uint64 `json:"CatalogVersion,omitnil,omitempty" name:"CatalogVersion"`

	// Vendor type identifier.
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// Model ID.
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// Display name of the model in the catalog.
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// Non-chat scenarios: Embedding / Rerank / Video / ASR / TTS / Image.
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// Optional array of pricing units. It must be non-empty and contain no duplicate units, and only include adapted units of the same dimension. When creating a unit price, select one PriceUnit to submit.
	PriceUnits []*string `json:"PriceUnits,omitnil,omitempty" name:"PriceUnits"`

	// Operation display information. It is not used for billing selection.
	SupportedOperations []*string `json:"SupportedOperations,omitnil,omitempty" name:"SupportedOperations"`

	// Fixed billable item definition. Unit, Metric, or Conditions are not returned.
	PriceItemDefinitions []*AIGWLLMModelBillingItemDefinition `json:"PriceItemDefinitions,omitnil,omitempty" name:"PriceItemDefinitions"`

	// Minimum gateway version. For multimodal pricing in this release, the minimum version is 3.9.9.
	MinGatewayVersion *string `json:"MinGatewayVersion,omitnil,omitempty" name:"MinGatewayVersion"`

	// Indicates whether the catalog is available. Currently, only available items are returned.
	Available *bool `json:"Available,omitnil,omitempty" name:"Available"`

	// Reason why the catalog is unavailable. Currently, unavailable catalogs are filtered out, so this field is usually omitted.
	UnavailableReason *string `json:"UnavailableReason,omitnil,omitempty" name:"UnavailableReason"`
}

type AIGWLLMModelBillingCatalogsResult struct {
	// List of available catalogs after pagination.
	Items []*AIGWLLMModelBillingCatalog `json:"Items,omitnil,omitempty" name:"Items"`

	// Total number of catalogs before pagination.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type AIGWLLMModelBillingItemDefinition struct {
	// Code of the fixed billable item.
	ItemCode *string `json:"ItemCode,omitnil,omitempty" name:"ItemCode"`

	// Display description of the billable item or fixed tier.
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`
}

type AIGWLLMModelPrice struct {
	// <p>Model unit price UUID.</p>
	ModelPriceId *string `json:"ModelPriceId,omitnil,omitempty" name:"ModelPriceId"`

	// <p>Model provider name.</p>
	ProviderName *string `json:"ProviderName,omitnil,omitempty" name:"ProviderName"`

	// <p>Custom model provider name.</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>Bound custom provider ID. This parameter is not returned if no provider is bound.</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>Model name.</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>Currency unit of the model unit price.</p><p>Valid values:</p><ul><li>CNY: Chinese Yuan</li></ul><p>Currently, only CNY is supported.</p>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// <p>Model input unit price.</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>Model output unit price.</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`

	// <p>Supported pricing units include Per1KTokens, Per1MTokens, PerSecond, PerMinute, Per1KCharacters, Per10KCharacters, PerImage, PerRequest, and PerCredit. All billable items in the new format share one unit from the PriceUnits catalog.</p>
	PriceUnit *string `json:"PriceUnit,omitnil,omitempty" name:"PriceUnit"`

	// <p>Supported unit price types include Fixed, Tiered, and TimeBased. Multimodal pricing uses Fixed.</p>
	PriceType *string `json:"PriceType,omitnil,omitempty" name:"PriceType"`

	// <p>Model cache hit input unit price.</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`

	// <p>Creation time of the model unit price configuration.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Update time of the model unit price configuration.</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>Model tiered price configuration.</p>
	Tiers []*AIGWLLMModelPriceTier `json:"Tiers,omitnil,omitempty" name:"Tiers"`

	// <p>Official current price status.</p>
	OfficialPriceStatus *AIGWOfficialModelPriceItem `json:"OfficialPriceStatus,omitnil,omitempty" name:"OfficialPriceStatus"`

	// <p>Additional parameters.</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>Model provider.</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Time-based unit price configuration.</p>
	TimePeriods []*AIGWModelPriceTimePeriodItem `json:"TimePeriods,omitnil,omitempty" name:"TimePeriods"`

	// <p>Default price used when time-based billing does not hit any time period.</p>
	DefaultPrice *AIGWModelPriceDefaultPrice `json:"DefaultPrice,omitnil,omitempty" name:"DefaultPrice"`

	// <p>Model billing scenarios include Chat, Embedding, Rerank, Video, ASR, TTS, and Image.</p>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>ID of the billing catalog bound to the model unit price.</p>
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// <p>Billing catalog version bound to the model unit price.</p>
	CatalogVersion *uint64 `json:"CatalogVersion,omitnil,omitempty" name:"CatalogVersion"`

	// <p>Configured billable items and unit prices. All billable items share the same PriceUnit.</p>
	PriceItems []*AIGWLLMModelPriceBillingItem `json:"PriceItems,omitnil,omitempty" name:"PriceItems"`

	// <p>Provider ID. The bound custom provider ID is returned first. If no custom provider ID is bound, the catalog ID is returned. This parameter is omitted if no catalog ID is found.</p>
	ProviderId *string `json:"ProviderId,omitnil,omitempty" name:"ProviderId"`
}

type AIGWLLMModelPriceBillingItem struct {
	// Code of the fixed billable item returned by the catalog. Custom condition expressions are not supported.
	ItemCode *string `json:"ItemCode,omitnil,omitempty" name:"ItemCode"`

	// Non-negative decimal string of the unit price in CNY, with up to 8 integer digits and 8 decimal digits. Zero price is allowed. Scientific notation is not supported.
	Price *string `json:"Price,omitnil,omitempty" name:"Price"`
}

type AIGWLLMModelPriceCreationResult struct {
	// <p>Whether the model unit price configuration is created successfully.</p><p>Enumeration values:</p><ul><li>true: Created successfully</li><li>false: Failed to create</li></ul>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`

	// <p>Model unit price Id.</p>
	ModelPriceId *string `json:"ModelPriceId,omitnil,omitempty" name:"ModelPriceId"`
}

type AIGWLLMModelPriceListResult struct {
	// <p>List of model unit price configurations.</p>
	DataList []*AIGWLLMModelPrice `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>List of suppliers before pagination under the current filter conditions, in ascending order by supplier type.</p>
	ProviderList []*AIGWLLMModelPriceProvider `json:"ProviderList,omitnil,omitempty" name:"ProviderList"`

	// <p>Total number of records.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type AIGWLLMModelPriceProvider struct {
	// <p>Supplier type identifier, such as openai.</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Provider name.</p>
	ProviderName *string `json:"ProviderName,omitnil,omitempty" name:"ProviderName"`
}

type AIGWLLMModelPriceTier struct {
	// <p>Tier index of the tiered price.</p><p>Value range: [1, 5].</p>
	TierIndex *int64 `json:"TierIndex,omitnil,omitempty" name:"TierIndex"`

	// <p>Minimum number of input tokens.</p>
	MinPromptTokens *int64 `json:"MinPromptTokens,omitnil,omitempty" name:"MinPromptTokens"`

	// <p>Model input unit price.</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>Model output unit price.</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`

	// <p>Maximum number of input tokens.</p>
	MaxPromptTokens *int64 `json:"MaxPromptTokens,omitnil,omitempty" name:"MaxPromptTokens"`

	// <p>Cache hit model input unit price.</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`
}

type AIGWLLMModelServiceSubRoute struct {
	// <p>Effective routing algorithm type: weighted routing, model name routing, parameter routing, etc. Weighted/ModelName/Query (multiple values are reserved, but only one can be specified for now).</p>
	SelectedTypes []*string `json:"SelectedTypes,omitnil,omitempty" name:"SelectedTypes"`

	// <p>Weighted routing configuration, up to 10 entries.</p>
	WeightedConfig []*CloudNativeAPIGatewayLLMModelServiceRouteWeightedStrategy `json:"WeightedConfig,omitnil,omitempty" name:"WeightedConfig"`

	// <p>Delayed routing.</p>
	LatencyPriorityConfig *AIGWLatencyPriorityConfig `json:"LatencyPriorityConfig,omitnil,omitempty" name:"LatencyPriorityConfig"`

	// <p>Specifies the model route (currently only used for sub-route selection during Token length-based routing).</p>
	ModelServiceConfig *AIGWRouteModelServiceConfig `json:"ModelServiceConfig,omitnil,omitempty" name:"ModelServiceConfig"`
}

type AIGWLLMQuotaFallbackTrigger struct {
	// <p>Quota awareness threshold percentage (shared by RPM and TPM).</p><p>Value range: [0, 99].</p>
	ThresholdPercent *int64 `json:"ThresholdPercent,omitnil,omitempty" name:"ThresholdPercent"`

	// <p>Check dimension policy.</p><p>Enumeration values:</p><ul><li>AnyInsufficient: Triggered when either RPM or TPM is insufficient.</li><li>AllInsufficient: Triggered only when both RPM and TPM are insufficient.</li></ul>
	CheckDimension *string `json:"CheckDimension,omitnil,omitempty" name:"CheckDimension"`
}

type AIGWLLMQuotaLimit struct {
	// <p>Maximum number of requests per minute for this ModelService. 0 indicates no limit are imposed on this dimension.</p>
	RPMLimit *int64 `json:"RPMLimit,omitnil,omitempty" name:"RPMLimit"`

	// <p>Maximum number of tokens per minute for this ModelService. The value 0 indicates no limit is imposed from this dimension.</p>
	TPMLimit *int64 `json:"TPMLimit,omitnil,omitempty" name:"TPMLimit"`

	// <p>Concurrency rate limiting.</p>
	ConcurrentCountLimit *int64 `json:"ConcurrentCountLimit,omitnil,omitempty" name:"ConcurrentCountLimit"`
}

type AIGWLLMResourceDimension struct {
	// <p>Dimension Key.</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Dimension value.</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type AIGWLLMTokenUsageItem struct {
	// <p>Consumer Id.</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>Consumer name.</p>
	ConsumerName *string `json:"ConsumerName,omitnil,omitempty" name:"ConsumerName"`

	// <p>List of consumer group information.</p>
	ConsumerGroups []*AIGWConsumerGroupBrief `json:"ConsumerGroups,omitnil,omitempty" name:"ConsumerGroups"`

	// <p>ModelService ID.</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>ModelService name.</p>
	ModelServiceName *string `json:"ModelServiceName,omitnil,omitempty" name:"ModelServiceName"`

	// <p>Number of input tokens (including cached tokens).</p>
	InputTokens *int64 `json:"InputTokens,omitnil,omitempty" name:"InputTokens"`

	// <p>Number of cached input tokens.</p>
	CacheReadInputTokens *int64 `json:"CacheReadInputTokens,omitnil,omitempty" name:"CacheReadInputTokens"`

	// <p>Number of output tokens.</p>
	OutputTokens *int64 `json:"OutputTokens,omitnil,omitempty" name:"OutputTokens"`

	// <p>Total number of tokens consumed.</p>
	TotalTokens *int64 `json:"TotalTokens,omitnil,omitempty" name:"TotalTokens"`

	// <p>Total number of requests.</p>
	RequestCount *int64 `json:"RequestCount,omitnil,omitempty" name:"RequestCount"`

	// <p>Cost.</p>
	Cost *string `json:"Cost,omitnil,omitempty" name:"Cost"`

	// <p>Cost currency unit.</p><p>Valid values:</p><ul><li>CNY: Chinese Yuan</li></ul><p>Currently, only CNY is supported.</p>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// <p>Dimension key-value pairs aggregated by Dimension. This field is not returned if Dimension is not specified.</p><p>Key order:</p><ul><li>SecretKey: SecretKeyId, SecretKeyName</li><li>Model: ModelName</li><li>ModelAPI: ModelAPIId, ModelAPIName</li><li>ModelService: ModelServiceId, ModelServiceName</li><li>Consumer: ConsumerId, ConsumerName, ConsumerGroupId, ConsumerGroupName, ConsumerGroupPath</li><li>ConsumerGroup group row: ConsumerGroupId, ConsumerGroupName, MemberCount, ConsumerGroupPath</li></ul><p>Starting from version 3.9.8, the ConsumerGroupId, ConsumerGroupName, and ConsumerGroupPath arrays in consumer rows correspond by index, indicating all current direct groups without filtering by IsPrimary. If no group is associated, [] is returned. In group rows, MemberCount indicates the deduplicated number of existing consumers that are not soft-deleted under the current node and its descendants, rather than the number of historically active consumers. If the count is known to be zero, ["0"] is returned; if unknown, [] is returned. The path comes from the current Kong CP directory. For multiple parent nodes, a deterministic display path is used. If metadata is missing, the name falls back to the ID, and the path is []. Earlier versions retain the original fields and omit ConsumerGroupPath.</p><p>For the User dimension, the end user ID is returned through UserId.</p>
	DimensionList []*AIGWLLMResourceDimension `json:"DimensionList,omitnil,omitempty" name:"DimensionList"`

	// <p>End user ID. If the user is not identified, "Unknown" is returned.</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

type AIGWLLMTokenUsageListResult struct {
	// <p>List of Token usage details return results.</p>
	DataList []*AIGWLLMTokenUsageItem `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>Total number of results.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Indicates whether the organization attribution is incomplete. Returned when the gateway version is 3.9.8 or later and the ConsumerGroup dimension or ConsumerGroupId/ConsumerGroupName filter is used. Omitted for other requests. true indicates that logs with unknown group attribution exist within the time and business filter range. The check is not affected by group filter conditions and is performed even when the result is empty. Group-scoped statistics include only attributable logs.</p>
	OrgAttributionIncomplete *bool `json:"OrgAttributionIncomplete,omitnil,omitempty" name:"OrgAttributionIncomplete"`
}

type AIGWLLMTokenUsageStatisticsResult struct {
	// <p>Total number of requests within the query time range.</p>
	TotalRequestCount *int64 `json:"TotalRequestCount,omitnil,omitempty" name:"TotalRequestCount"`

	// <p>Total number of input tokens within the query time range (including cached tokens).</p>
	TotalInputTokens *int64 `json:"TotalInputTokens,omitnil,omitempty" name:"TotalInputTokens"`

	// <p>Total number of output tokens within the query time range.</p>
	TotalOutputTokens *int64 `json:"TotalOutputTokens,omitnil,omitempty" name:"TotalOutputTokens"`

	// <p>Total number of cached input tokens within the query time range.</p>
	TotalCachedReadInputTokens *int64 `json:"TotalCachedReadInputTokens,omitnil,omitempty" name:"TotalCachedReadInputTokens"`

	// <p>Total cost within the query time range.</p>
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`

	// <p>Currency unit of the cost.</p>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// <p>Consumer with the highest cost within the query time range.</p>
	TopConsumers []*AIGWTopConsumersItem `json:"TopConsumers,omitnil,omitempty" name:"TopConsumers"`

	// <p>Cumulative raw total_tokens within the query time range.</p>
	TotalTokens *int64 `json:"TotalTokens,omitnil,omitempty" name:"TotalTokens"`

	// <p>Indicates whether the organization attribution is incomplete. Returned when the gateway version is 3.9.8 or later and the ConsumerGroup dimension or ConsumerGroupId/ConsumerGroupName filter is used. Omitted for other requests. true indicates that logs with unknown group attribution exist within the time and business filter range. The check is not affected by group filter conditions and is performed even when the result is empty. Group-scoped statistics include only attributable logs.</p>
	OrgAttributionIncomplete *bool `json:"OrgAttributionIncomplete,omitnil,omitempty" name:"OrgAttributionIncomplete"`
}

type AIGWLatencyPriorityConfig struct {
	// <p>List of route rules.</p>
	Rules []*AIGWLatencyPriorityRouteRule `json:"Rules,omitnil,omitempty" name:"Rules"`

	// <p>Latency metrics.</p><p>Enumeration values:</p><ul><li>LLMLatency: LLM latency</li><li>NetworkLatency: network latency</li></ul>
	LatencyMetric *string `json:"LatencyMetric,omitnil,omitempty" name:"LatencyMetric"`

	// <p>Routing policy.</p><p>Valid values:</p><ul><li>FastMode: fast mode</li><li>BalanceMode: balanced mode</li></ul>
	RouteMode *string `json:"RouteMode,omitnil,omitempty" name:"RouteMode"`
}

type AIGWLatencyPriorityRouteRule struct {
	// <p>ModelService ID.</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`
}

type AIGWLengthLimitConfig struct {
	// <p>Whether to enable the input length limit.</p>
	EnableInputLimit *bool `json:"EnableInputLimit,omitnil,omitempty" name:"EnableInputLimit"`

	// <p>Maximum input length in characters</p>
	MaxInputChars *uint64 `json:"MaxInputChars,omitnil,omitempty" name:"MaxInputChars"`
}

type AIGWLoadBalanceConfig struct {
	// <p>Load balancing type.</p><p>Valid values:</p><ul><li>RoundRobin: round robin</li><li>WeightedRoundRobin: weighted round robin</li><li>LeastConnections: least connections</li><li>Random: random</li></ul><p>Default value: RoundRobin.</p>
	Algorithm *string `json:"Algorithm,omitnil,omitempty" name:"Algorithm"`
}

type AIGWLogConfig struct {
	// <p>Whether to enable request payload logging.</p>
	EnableRequestLogPayloads *bool `json:"EnableRequestLogPayloads,omitnil,omitempty" name:"EnableRequestLogPayloads"`

	// <p>Whether to enable response payload logging.</p>
	EnableResponseLogPayloads *bool `json:"EnableResponseLogPayloads,omitnil,omitempty" name:"EnableResponseLogPayloads"`

	// <p>Maximum bytes of the request body to be logged.</p><p>Value range: [512, 1048576].</p><p>It is required when EnableRequestLogPayloads is set to true.</p>
	RequestLogPayloadMaxSize *int64 `json:"RequestLogPayloadMaxSize,omitnil,omitempty" name:"RequestLogPayloadMaxSize"`

	// <p>Maximum bytes of the response body to be logged.</p><p>Value range: [512, 1048576].</p><p>It is required when EnableResponseLogPayloads is set to true.</p>
	ResponseLogPayloadMaxSize *int64 `json:"ResponseLogPayloadMaxSize,omitnil,omitempty" name:"ResponseLogPayloadMaxSize"`

	// <p>Request payload access log output mode.</p><p>Valid values:</p><ul><li>raw: The body in the access log records the original client request.</li><li>processed: The body in the access log records the OpenAI-compatible content after AI gateway protocol adaptation, rewriting, and normalization.</li></ul>
	RequestLogPayloadMode *string `json:"RequestLogPayloadMode,omitnil,omitempty" name:"RequestLogPayloadMode"`

	// <p>Upstream original payload access log output mode.</p><p>Valid values:</p><ul><li>raw: The body in the access log records the original upstream response from the client.</li><li>processed: The body in the access log records the OpenAI-compatible content after AI gateway protocol adaptation, rewriting, and normalization.</li></ul>
	ResponseLogPayloadMode *string `json:"ResponseLogPayloadMode,omitnil,omitempty" name:"ResponseLogPayloadMode"`

	// <p>Request Body size truncation policy.</p><p>Valid values:</p><ul><li>Bounded: Truncate the size.</li><li>UnBounded: Do not truncate the size.</li></ul>
	RequestLogPayloadTruncationPolicy *string `json:"RequestLogPayloadTruncationPolicy,omitnil,omitempty" name:"RequestLogPayloadTruncationPolicy"`

	// <p>Response Body size truncation policy.</p><p>Valid values:</p><ul><li>Bounded: Truncate the size.</li><li>UnBounded: Do not truncate the size.</li></ul>
	ResponseLogPayloadTruncationPolicy *string `json:"ResponseLogPayloadTruncationPolicy,omitnil,omitempty" name:"ResponseLogPayloadTruncationPolicy"`
}

type AIGWLogDesensitizeConfig struct {
	// <p>Master switch for log masking configuration.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Built-in rule types: Phone, IdCard, BankCard, Email, IP, and Name.</p>
	PredefinedRuleTypes []*string `json:"PredefinedRuleTypes,omitnil,omitempty" name:"PredefinedRuleTypes"`

	// <p>Custom rules. A maximum of 20 rules is allowed.</p>
	CustomRules []*AIGWCustomDesensitizeRule `json:"CustomRules,omitnil,omitempty" name:"CustomRules"`

	// <p>Data masking direction: Request or Response. If this parameter is left empty, both directions are masked by default.</p>
	Scope []*string `json:"Scope,omitnil,omitempty" name:"Scope"`
}

type AIGWMAGDetail struct {
	// <p>MAG basic information.</p>
	MagInfo *AIGWMAGInfo `json:"MagInfo,omitnil,omitempty" name:"MagInfo"`

	// <p>List of consumer group IDs that reference this MAG.</p>
	ReferencedByConsumerGroups []*string `json:"ReferencedByConsumerGroups,omitnil,omitempty" name:"ReferencedByConsumerGroups"`
}

type AIGWMAGInfo struct {
	// <p>MAG ID</p>
	MagId *string `json:"MagId,omitnil,omitempty" name:"MagId"`

	// <p>MAG name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>MAG description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Model list.</p>
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// <p>Number of included models.</p>
	ModelCount *uint64 `json:"ModelCount,omitnil,omitempty" name:"ModelCount"`

	// <p>Number of referenced authorization records.</p>
	ReferencedByCount *uint64 `json:"ReferencedByCount,omitnil,omitempty" name:"ReferencedByCount"`

	// <p>Creation time.</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>Modification time.</p>
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`

	// <p>Model + provider details.</p>
	AllowedModels []*AIGWAllowedModel `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`
}

type AIGWMAGList struct {
	// <p>Total.</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>MAG list.</p>
	MagList []*AIGWMAGInfo `json:"MagList,omitnil,omitempty" name:"MagList"`
}

type AIGWMCPRoute struct {
	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Route expression.</p>
	Expression *string `json:"Expression,omitnil,omitempty" name:"Expression"`

	// <p>Header matching rule.</p>
	HeaderMatch []*AIGWHeaderRule `json:"HeaderMatch,omitnil,omitempty" name:"HeaderMatch"`

	// <p>Whether it is the default route.</p><p>Enumeration values:</p><ul><li>true: Yes</li><li>false: No</li></ul>
	IsDefault *bool `json:"IsDefault,omitnil,omitempty" name:"IsDefault"`

	// <p>http path</p>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>Route name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Route path.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>Path matching method.</p><p>Enumeration values:</p><ul><li>Exact</li><li>Prefix</li><li>Regex</li></ul>
	PathMatchType *string `json:"PathMatchType,omitnil,omitempty" name:"PathMatchType"`

	// <p>Priority.</p>
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>Route ID.</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>Enablement/disablement status.</p><p>Enumeration values:</p><ul><li>Enabled: Enable</li><li>Disabled: Disable</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Whether to enable the feature of retaining the original Host.</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>Route description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type AIGWMCPRouteCheckResult struct {
	// <p>Conflicting route ID.</p>
	ConflictRouteId *string `json:"ConflictRouteId,omitnil,omitempty" name:"ConflictRouteId"`

	// <p>Whether there is a conflict.</p><p>Enumeration values:</p><ul><li>true: Conflict</li><li>false: No conflict</li></ul>
	IsConflict *bool `json:"IsConflict,omitnil,omitempty" name:"IsConflict"`

	// <p>Reason for the conflict.</p>
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`
}

type AIGWMCPRouteListResult struct {
	// <p>List of routes.</p>
	DataList []*AIGWMCPRoute `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>Total.</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type AIGWMCPServer struct {
	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>MCP Server name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>MCP Server type. Valid values: MCP/Rest2MCP.</p>
	ServerType *string `json:"ServerType,omitnil,omitempty" name:"ServerType"`

	// <p>Protocol type. Valid values: StreamableHttp.</p>
	Transport *string `json:"Transport,omitnil,omitempty" name:"Transport"`

	// <p>Backend type.</p><p>Enumeration values:</p><ul><li>MCPRegistry: MCP registry</li><li>Registry: Common registry</li><li>HostIP: Domain name or ip</li><li>VirtualMCPServer: Virtual MCP server</li><li>DNS: Private domain name</li><li>Kubernetes: Kubernetes service</li></ul>
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// <p>Display name.</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>Endpoint provided by MCP to clients.</p>
	MCPEndpoint *string `json:"MCPEndpoint,omitnil,omitempty" name:"MCPEndpoint"`

	// <p>Registry source information.</p>
	UpstreamInfo *AIGWMCPUpstreamInfoDetail `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// <p>Session configuration.</p>
	SessionConfig *AIGWMCPSessionConfig `json:"SessionConfig,omitnil,omitempty" name:"SessionConfig"`

	// <p>Timeout period, in milliseconds.</p>
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// <p>Number of retries after failure.</p>
	RetryCount *uint64 `json:"RetryCount,omitnil,omitempty" name:"RetryCount"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Update time.</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Running status.</p><p>Enumeration values:</p><ul><li>Online: Online</li><li>Offline: Offline</li><li>Error: Error</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Whether to enable health check.</p>
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// <p>Health check configuration.</p>
	HealthCheck *AIGWHealthCheckSetting `json:"HealthCheck,omitnil,omitempty" name:"HealthCheck"`

	// <p>Limit on the number of tools in a Tool group.</p>
	ToolCountLimit *uint64 `json:"ToolCountLimit,omitnil,omitempty" name:"ToolCountLimit"`

	// <p>Policy for handling tool naming conflicts within a Tool group.</p><p>Enumeration values:</p><ul><li>AutoPrefix: Auto prefix</li><li>Reject: Reject</li></ul>
	ConflictStrategy *string `json:"ConflictStrategy,omitnil,omitempty" name:"ConflictStrategy"`

	// <p>MCP market publishing status.</p><p>Enumeration values:</p><ul><li>None: Unpublished</li><li>Published: Published</li></ul>
	MarketStatus *string `json:"MarketStatus,omitnil,omitempty" name:"MarketStatus"`

	// <p>Whether to enable the feature of retaining the original Host.</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>Log collection configuration.</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>Service-level parameter rewriting rule.</p>
	ParamRewriteConfig *AIGWMCPServerParamRewriteConfig `json:"ParamRewriteConfig,omitnil,omitempty" name:"ParamRewriteConfig"`

	// <p>Gateway signature verification configuration.</p>
	GatewayVerifyConfig *AIGWGatewayVerifyConfig `json:"GatewayVerifyConfig,omitnil,omitempty" name:"GatewayVerifyConfig"`

	// <p>Response format of the Rest2MCP service.</p><p>Enumeration values:</p><ul><li>application/json: json format</li><li>text/event-stream: Streaming transmission</li></ul>
	ResponseContentType *string `json:"ResponseContentType,omitnil,omitempty" name:"ResponseContentType"`

	// <p>Database mapping configuration.</p>
	MappingConfig *AIGWDBMappingConfig `json:"MappingConfig,omitnil,omitempty" name:"MappingConfig"`
}

type AIGWMCPServerACLResult struct {
	// <p>Allowlist/blocklist authentication type.</p><p>Valid values:</p><ul><li>None: No authentication.</li><li>Allow: Allowlist.</li><li>Deny: Blocklist.</li></ul>
	ACLType *string `json:"ACLType,omitnil,omitempty" name:"ACLType"`

	// <p>List of associated consumer IDs.</p>
	ACLConsumers []*AIGWACLSubject `json:"ACLConsumers,omitnil,omitempty" name:"ACLConsumers"`

	// <p>List of associated consumer group IDs.</p>
	ACLConsumerGroups []*AIGWACLSubject `json:"ACLConsumerGroups,omitnil,omitempty" name:"ACLConsumerGroups"`

	// <p>Authentication type.</p><p>Valid values:</p><ul><li>None: No authentication.</li><li>ApiKey: API Key authentication.</li></ul>
	AuthType *string `json:"AuthType,omitnil,omitempty" name:"AuthType"`
}

type AIGWMCPServerAuthResult struct {
	// <p>MCP server authentication type.</p><p>Valid values:</p><ul><li>None: no authentication.</li><li>ApiKey: API Key authentication.</li></ul>
	AuthType *string `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>JWT authentication configuration.</p>
	JWTAuthConfig *AIGWJWTAuthPluginConfig `json:"JWTAuthConfig,omitnil,omitempty" name:"JWTAuthConfig"`

	// <p>OAuth2 authentication configuration.</p>
	OAuthAuthConfig *AIGWOAuthAuthPluginConfig `json:"OAuthAuthConfig,omitnil,omitempty" name:"OAuthAuthConfig"`

	// <p>OIDC authentication configuration.</p>
	OIDCAuthConfig *AIGWOIDCAuthPluginConfig `json:"OIDCAuthConfig,omitnil,omitempty" name:"OIDCAuthConfig"`
}

type AIGWMCPServerList struct {
	// <p>Total.</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>mcp server data list.</p>
	DataList []*AIGWMCPServer `json:"DataList,omitnil,omitempty" name:"DataList"`
}

type AIGWMCPServerParamRewriteConfig struct {
	// <p>Whether to enable service-level parameter rewriting.</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>Service-level request parameter rewriting configuration.</p>
	Request *AIGWMCPServerRequestRewriteConfig `json:"Request,omitnil,omitempty" name:"Request"`
}

type AIGWMCPServerParamRewriteRule struct {
	// <p>Operation method.</p>
	Operate *string `json:"Operate,omitnil,omitempty" name:"Operate"`

	// <p>Key.</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Value.</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type AIGWMCPServerRequestRewriteConfig struct {
	// <p>Header rewriting rule.</p>
	Headers []*AIGWMCPServerParamRewriteRule `json:"Headers,omitnil,omitempty" name:"Headers"`
}

type AIGWMCPSessionConfig struct {
	// <p>Session storage type.</p><p>Valid values:</p><ul><li>memory: memory</li><li>redis: redis</li></ul>
	SessionStorage *string `json:"SessionStorage,omitnil,omitempty" name:"SessionStorage"`

	// <p>Redis configuration.</p>
	RedisConfig *AIGWRedisConfig `json:"RedisConfig,omitnil,omitempty" name:"RedisConfig"`
}

type AIGWMCPToolACLItem struct {
	// <p>MCP tool ID.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>MCP tool name.</p>
	ToolName *string `json:"ToolName,omitnil,omitempty" name:"ToolName"`

	// <p>MCP tool authentication type.</p><p>Valid values:</p><ul><li>None: inherits the server authentication type.</li><li>Allow: allowlist.</li><li>Deny: blocklist.</li></ul>
	ACLType *string `json:"ACLType,omitnil,omitempty" name:"ACLType"`

	// <p>List of associated consumer IDs.</p>
	ACLConsumers []*AIGWACLSubject `json:"ACLConsumers,omitnil,omitempty" name:"ACLConsumers"`

	// <p>List of associated consumer group IDs.</p>
	ACLConsumerGroups []*AIGWACLSubject `json:"ACLConsumerGroups,omitnil,omitempty" name:"ACLConsumerGroups"`
}

type AIGWMCPToolACLListResult struct {
	// <p>Allowlist/blocklist authentication type.</p><p>Valid values:</p><ul><li>None: No authentication.</li><li>Allow: Allowlist.</li><li>Deny: Blocklist.</li></ul>
	ACLType *string `json:"ACLType,omitnil,omitempty" name:"ACLType"`

	// <p>Data list.</p>
	DataList []*AIGWMCPToolACLItem `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>Count.</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type AIGWMCPToolDBConfig struct {
	// <p>Parameterized SQL template.</p>
	SqlTemplate *string `json:"SqlTemplate,omitnil,omitempty" name:"SqlTemplate"`

	// <p>Executor parameter definition.</p>
	Params []*AIGWMCPToolDBParam `json:"Params,omitnil,omitempty" name:"Params"`

	// <p>Database name parsed from the template.</p>
	Database *string `json:"Database,omitnil,omitempty" name:"Database"`

	// <p>Table name parsed from the template.</p>
	Table *string `json:"Table,omitnil,omitempty" name:"Table"`
}

type AIGWMCPToolDBParam struct {
	// <p>Parameter name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Parameter data type.</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>Parameter slot type.</p>
	Slot *string `json:"Slot,omitnil,omitempty" name:"Slot"`

	// <p>Placeholder order.</p>
	Ordinal *int64 `json:"Ordinal,omitnil,omitempty" name:"Ordinal"`

	// <p>Default value of the limit slot.</p>
	Default *int64 `json:"Default,omitnil,omitempty" name:"Default"`
}

type AIGWMCPToolVersion struct {
	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Creator.</p>
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>Whether it is effective.</p>
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`

	// <p>Total parameters.</p>
	TotalParam *uint64 `json:"TotalParam,omitnil,omitempty" name:"TotalParam"`

	// <p>Version number.</p>
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`
}

type AIGWMCPToolVersionList struct {
	// <p>mcp. tool version details.</p>
	MCPToolVersions []*AIGWMCPToolVersion `json:"MCPToolVersions,omitnil,omitempty" name:"MCPToolVersions"`

	// <p>Total.</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type AIGWMCPUpstreamInfo struct {
	// <p>Registry source ID.</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>Namespace.</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>MCP service id.</p>
	MCPServerId *string `json:"MCPServerId,omitnil,omitempty" name:"MCPServerId"`

	// <p>Protocol. This parameter is required when UpstreamType is Registry.</p><ul><li>http</li><li>https</li></ul>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>Domain name or ip.</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>Port.</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>Service id.</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>Service group.</p>
	ServiceGroup *string `json:"ServiceGroup,omitnil,omitempty" name:"ServiceGroup"`

	// <p>mcp endpoint</p>
	MCPEndpoint *string `json:"MCPEndpoint,omitnil,omitempty" name:"MCPEndpoint"`

	// <p>message endpoint path. Configured when the protocol is SSE.</p>
	MessageEndpoint *string `json:"MessageEndpoint,omitnil,omitempty" name:"MessageEndpoint"`

	// <p>TLS authentication configuration.</p>
	TLSConfig *AIGWUpstreamTLSConfig `json:"TLSConfig,omitnil,omitempty" name:"TLSConfig"`
}

type AIGWMCPUpstreamInfoDetail struct {
	// <p>Registry source ID.</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>Registry source name. This parameter is not required in the request and is only returned in the response.</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>Namespace.</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>Service id.</p>
	MCPServerId *string `json:"MCPServerId,omitnil,omitempty" name:"MCPServerId"`

	// <p>Protocol. This parameter is required when UpstreamType is Registry.</p><ul><li>http</li><li>https</li></ul>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>Domain name or ip.</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>Port.</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>Service id.</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>Service name.</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>Service group.</p>
	ServiceGroup *string `json:"ServiceGroup,omitnil,omitempty" name:"ServiceGroup"`

	// <p>mcp endpoint</p>
	MCPEndpoint *string `json:"MCPEndpoint,omitnil,omitempty" name:"MCPEndpoint"`

	// <p>SSE message path.</p>
	MessageEndpoint *string `json:"MessageEndpoint,omitnil,omitempty" name:"MessageEndpoint"`

	// <p>TLS configuration.</p>
	TLSConfig *AIGWUpstreamTLSConfig `json:"TLSConfig,omitnil,omitempty" name:"TLSConfig"`
}

type AIGWModelNameRoute struct {
	// <p>List of model names and aliases. A model is enabled if the object exists.</p>
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`
}

type AIGWModelPriceDefaultPrice struct {
	// <p>Model input unit price.</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>Model cache hit input unit price.</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`

	// <p>Model output unit price.</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`
}

type AIGWModelPriceTimePeriodItem struct {
	// <p>Time period sequence number. Valid values: 1 to 10. Within the same <code>TimePeriods</code> array, the sequence numbers must be consecutive starting from 1.</p><p>Valid values: [1, 10]</p>
	PeriodIndex *uint64 `json:"PeriodIndex,omitnil,omitempty" name:"PeriodIndex"`

	// <p>Display name of the billing period. Different periods can use the same name.</p>
	PeriodName *string `json:"PeriodName,omitnil,omitempty" name:"PeriodName"`

	// <p>Applicable days: <code>Everyday</code> (every day), <code>Weekday</code> (Monday to Friday), or <code>Weekend</code> (Saturday and Sunday). Determined by the request timestamp and the instance time zone.</p><p>Enumeration values:</p><ul><li>Everyday: every day</li><li>Weekday: workdays</li><li>Weekend: weekends</li></ul>
	ApplicableDay *string `json:"ApplicableDay,omitnil,omitempty" name:"ApplicableDay"`

	// <p>Start time in the time zone of the gateway instance. Strictly use the <code>HH:MM</code> format. Valid values: <code>00:00</code> to <code>23:59</code>, inclusive.</p><p>Parameter format: HH:MM</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time in the time zone of the gateway instance. Strictly use the <code>HH:MM</code> format. Valid values: <code>00:00</code> to <code>23:59</code>, exclusive. <code>00:00</code> to <code>00:00</code> indicates the whole day. Other identical start and end times are invalid. An end time earlier than the start time indicates crossing midnight.</p><p>Parameter format: HH:MM</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Model input unit price.</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>Model output unit price.</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`

	// <p>Cache hit model input unit price.</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`
}

type AIGWModelRewriteRule struct {
	// <p>Original model.</p>
	SourceModel *string `json:"SourceModel,omitnil,omitempty" name:"SourceModel"`

	// <p>Target model.</p>
	TargetModel *string `json:"TargetModel,omitnil,omitempty" name:"TargetModel"`
}

type AIGWModelScope struct {
	// <p>Scope type.</p><p>Enumeration values:</p><ul><li>ALL: Allow all access</li><li>ALLOWLIST: List of models allowed to access</li><li>MAG: Model access group</li></ul>
	ScopeType *string `json:"ScopeType,omitnil,omitempty" name:"ScopeType"`

	// <p>List of models allowed to access. Set this parameter when ScopeType=ALLOWLIST.</p>
	AllowList []*string `json:"AllowList,omitnil,omitempty" name:"AllowList"`

	// <p>Model access group. Set this parameter when ScopeType=MAG.</p>
	MagRefs []*string `json:"MagRefs,omitnil,omitempty" name:"MagRefs"`

	// <p>List of models and providers allowed to access. If set, this list is used as the model scope.</p>
	AllowedModels []*AIGWAllowedModel `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`

	// <p>Unified time window for the ALL or MAG scope. This parameter is mutually exclusive with ModelTimeWindows.</p>
	TimeWindow *AIGWTimeWindowConfig `json:"TimeWindow,omitnil,omitempty" name:"TimeWindow"`

	// <p>Time window for each model and provider combination within the ALLOWLIST scope.</p>
	ModelTimeWindows []*AIGWModelTimeWindow `json:"ModelTimeWindows,omitnil,omitempty" name:"ModelTimeWindows"`
}

type AIGWModelTimeWindow struct {
	// <p>Model name.</p>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>Model provider identifier. Fill in as required by the corresponding API. It may be omitted in historical responses.</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Whether to enable the time window. false indicates that the time is not limited.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Time window rules within the same mount point. The time window is valid if any rule is met. A maximum of 3 rules is supported.</p>
	Rules []*AIGWTimeWindowRule `json:"Rules,omitnil,omitempty" name:"Rules"`
}

type AIGWModifyAIQuotaResult struct {
	// <p>Whether the modification is successful.</p><p>Enumeration values:</p><ul><li>true: Modification succeeded</li><li>false: Modification failed</li></ul>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`

	// <p>Whether the Source field is modified.</p><p>Enumeration values:</p><ul><li>true: The Source field is modified</li><li>false: The Source field is not modified</li></ul>
	SourceChanged *bool `json:"SourceChanged,omitnil,omitempty" name:"SourceChanged"`
}

type AIGWModifyAIServiceSourceResult struct {
	// <p>Database detection information.</p>
	Probe *AIGWAISourceProbeInfo `json:"Probe,omitnil,omitempty" name:"Probe"`
}

type AIGWOAuthAuthPluginConfig struct {
	// <p>Header name for obtaining the token.</p>
	HeaderNames []*string `json:"HeaderNames,omitnil,omitempty" name:"HeaderNames"`

	// <p>Expiration time.</p>
	TokenExpiration *int64 `json:"TokenExpiration,omitnil,omitempty" name:"TokenExpiration"`

	// <p>Authorization scope.</p>
	Scopes []*string `json:"Scopes,omitnil,omitempty" name:"Scopes"`

	// <p>Indicates whether to forcibly determine the authorization scope.</p>
	MandatoryScope *bool `json:"MandatoryScope,omitnil,omitempty" name:"MandatoryScope"`
}

type AIGWOAuthCredentialConfig struct {
	// <p>OAuth2 client_id</p>
	ClientId *string `json:"ClientId,omitnil,omitempty" name:"ClientId"`

	// <p>OAuth2 client_secret</p>
	ClientSecret *string `json:"ClientSecret,omitnil,omitempty" name:"ClientSecret"`

	// <p>OAuth2 authorization callback URL.</p>
	RedirectURIs *string `json:"RedirectURIs,omitnil,omitempty" name:"RedirectURIs"`
}

type AIGWOIDCAuthPluginConfig struct {
	// <p>Target audience.</p>
	Audience *string `json:"Audience,omitnil,omitempty" name:"Audience"`

	// <p>Whether it is BearerOnly.</p><p>Currently, it can only be true.</p>
	BearerOnly *bool `json:"BearerOnly,omitnil,omitempty" name:"BearerOnly"`

	// <p>Authorization scope.</p>
	Scopes []*string `json:"Scopes,omitnil,omitempty" name:"Scopes"`

	// <p>Consumer identifier.</p>
	ConsumerClaim *string `json:"ConsumerClaim,omitnil,omitempty" name:"ConsumerClaim"`

	// <p>Authentication realm.</p>
	Realm *string `json:"Realm,omitnil,omitempty" name:"Realm"`

	// <p>Timeout period.</p>
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// <p>Token endpoint authentication method.</p><p>Valid values:</p><ul><li>client_secret_post: client_secret_post</li><li>client_secret_basic: client_secret_basic</li><li>private_key_jwt: private_key_jwt</li></ul>
	TokenEndpointAuthMethod *string `json:"TokenEndpointAuthMethod,omitnil,omitempty" name:"TokenEndpointAuthMethod"`

	// <p>Token introspection endpoint.</p>
	IntrospectionEndpoint *string `json:"IntrospectionEndpoint,omitnil,omitempty" name:"IntrospectionEndpoint"`

	// <p>Token introspection endpoint authentication method.</p><p>Valid values:</p><ul><li>client_secret_basic: client_secret_basic</li><li>client_secret_post: client_secret_post</li></ul>
	IntrospectionEndpointAuthMethod *string `json:"IntrospectionEndpointAuthMethod,omitnil,omitempty" name:"IntrospectionEndpointAuthMethod"`

	// <p>Issuer URL.</p>
	IssuerURL *string `json:"IssuerURL,omitnil,omitempty" name:"IssuerURL"`

	// <p>Client ID.</p>
	ClientId *string `json:"ClientId,omitnil,omitempty" name:"ClientId"`

	// <p>Client secret.</p>
	ClientSecret *string `json:"ClientSecret,omitnil,omitempty" name:"ClientSecret"`
}

type AIGWOIDCCredentialConfig struct {
	// <p>client_id registered with the IdP.</p>
	ClientId *string `json:"ClientId,omitnil,omitempty" name:"ClientId"`

	// <p>client_secret registered with the IdP.</p>
	ClientSecret *string `json:"ClientSecret,omitnil,omitempty" name:"ClientSecret"`

	// <p>IdP Issuer URL</p>
	IssuerURL *string `json:"IssuerURL,omitnil,omitempty" name:"IssuerURL"`

	// <p>claim value of the user in the IdP.</p>
	ConsumerClaimValue *string `json:"ConsumerClaimValue,omitnil,omitempty" name:"ConsumerClaimValue"`
}

type AIGWOfficialModelPriceItem struct {
	// <p>Unit price type.</p><p>Enumeration values:</p><ul><li>Fixed: fixed price</li><li>Tiered: tiered price</li></ul>
	PriceType *string `json:"PriceType,omitnil,omitempty" name:"PriceType"`

	// <p>Unit price measurement unit.</p><p>Enumeration values:</p><ul><li>Per1KTokens: per 1K Tokens</li><li>Per1MTokens: per 1M Tokens</li></ul>
	PriceUnit *string `json:"PriceUnit,omitnil,omitempty" name:"PriceUnit"`

	// <p>Currency unit.</p><p>Valid values:</p><ul><li>CNY: Chinese Yuan</li></ul><p>Currently, only CNY is supported.</p>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// <p>Model input unit price.</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>Cache hit model input unit price.</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`

	// <p>Model output unit price.</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`

	// <p>Tiered price configuration.</p>
	Tiers []*AIGWLLMModelPriceTier `json:"Tiers,omitnil,omitempty" name:"Tiers"`

	// <p>Time-based unit price configuration.</p>
	TimePeriods []*AIGWModelPriceTimePeriodItem `json:"TimePeriods,omitnil,omitempty" name:"TimePeriods"`

	// <p>Default price used when time-based billing does not hit any time period.</p>
	DefaultPrice *AIGWModelPriceDefaultPrice `json:"DefaultPrice,omitnil,omitempty" name:"DefaultPrice"`
}

type AIGWPriorityScheduleConfig struct {
	// <p>Whether to enable priority scheduling.</p><p>Enumeration values:</p><ul><li>true: Yes</li><li>false: No</li></ul>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`
}

type AIGWQueryParamCredentialConfig struct {
	// <p>Parameter name.</p>
	ParamName *string `json:"ParamName,omitnil,omitempty" name:"ParamName"`

	// <p>Parameter value.</p>
	ParamValue *string `json:"ParamValue,omitnil,omitempty" name:"ParamValue"`
}

type AIGWQuota struct {
	// <p>Id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>Consumer: Consumer</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Resource id.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Resource name.</p><p>For example, the consumer name.</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>Quota type.</p><p>Enumeration values:</p><ul><li>RequestCount: number of requests</li><li>TotalToken: total tokens</li><li>Cost: cost</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>Quota period unit.</p><p>Enumeration values:</p><ul><li>Day: day</li><li>Week: week</li><li>Month: month</li></ul>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>Quota.</p>
	QuotaLimit *uint64 `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>Enable.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Creation time.</p><p>Format: YYYY-MM-DD hh:mm:ss.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Update time.</p><p>Parameter format: YYYY-MM-DD hh:mm:ss</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>Quota type: Manual quota or default quota.</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>Quota exceeded behavior.</p><p>Enumeration values:</p><ul><li>Reject: rejects requests</li><li>AllowOverage: allows requests to exceed the quota</li></ul>
	ExceedAction *string `json:"ExceedAction,omitnil,omitempty" name:"ExceedAction"`

	// <p>Whether cache is counted into the quota.</p><p>Enumeration values:</p><ul><li>Full: Fully counted</li><li>Exclude: Cache hits at the gateway are not counted</li></ul>
	CacheHitStat *string `json:"CacheHitStat,omitnil,omitempty" name:"CacheHitStat"`

	// <p>Overage ratio.</p>
	ExceedPercentage *uint64 `json:"ExceedPercentage,omitnil,omitempty" name:"ExceedPercentage"`

	// <p>Set overage.</p>
	SetExceedPercentage *bool `json:"SetExceedPercentage,omitnil,omitempty" name:"SetExceedPercentage"`

	// <p>Quota scope of a resource object at the Consumer granularity. Valid values: all model services (All) or specified model services (Specified).</p><p>Enumeration values:</p><ul><li>All: all</li><li>Specified: specified</li></ul><p>Default value: All</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Resource type of the quota at the Consumer granularity, such as "model service".</p><p>Enumeration values:</p><ul><li>ModelService: model service</li></ul><p>Default value: ModelService</p>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>If the Consumer granularity quota supports specified sub-resource quotas, this item is the number of sub-resource quotas.</p>
	SubResourceCount *int64 `json:"SubResourceCount,omitnil,omitempty" name:"SubResourceCount"`

	// <p>Full hierarchical path of the Consumer group. This parameter is returned only when ResourceType is ConsumerGroup. If the path is unknown, an empty string is returned. This parameter is omitted for consumers.</p>
	ConsumerGroupPath *string `json:"ConsumerGroupPath,omitnil,omitempty" name:"ConsumerGroupPath"`

	// <p>Whether the Consumer group is valid. This parameter is returned only when ResourceType is ConsumerGroup. If the group does not exist or is not active, the value is false. This parameter is different from the quota rule Enabled field. An omitted field and a false value have different meanings.</p>
	ConsumerGroupActive *bool `json:"ConsumerGroupActive,omitnil,omitempty" name:"ConsumerGroupActive"`

	// <p>Compatible usage field. For Cost, the value is rounded down to the nearest integer yuan. For TotalToken, the unit is token. For RequestCount, the unit is count. For precise display, use UsedExact first.</p> Returned only for actual rules that support usage query. This field can be omitted for legacy Consumer gateways and DefaultPolicy templates.
	Used *int64 `json:"Used,omitnil,omitempty" name:"Used"`

	// <p>Precise usage. For Cost, the unit is yuan, with a precision of 1e-7 yuan. For TotalToken, the unit is token. For RequestCount, the unit is count. This field is omitted if the legacy plugin does not provide a precise value, and the caller can fall back to Used. This value is already converted to the business unit, so do not divide it by ValueScale.</p> Returned only for actual rules that support usage query. This field can be omitted for legacy Consumer gateways and DefaultPolicy templates.
	UsedExact *float64 `json:"UsedExact,omitnil,omitempty" name:"UsedExact"`

	// <p>Utilization.</p> Returned only for actual rules that support usage query. This field can be omitted for legacy Consumer gateways and DefaultPolicy templates.
	UsageRate *float64 `json:"UsageRate,omitnil,omitempty" name:"UsageRate"`

	// <p>Alert level.</p><p>Enumeration values:</p><ul><li>Normal: normal</li><li>Warning: warning</li><li>NearLimit: near limit</li><li>Exceeded: limit exceeded</li></ul> Returned only for actual rules that support usage query. This field can be omitted for legacy Consumer gateways and DefaultPolicy templates.
	AlarmLevel *string `json:"AlarmLevel,omitnil,omitempty" name:"AlarmLevel"`

	// <p>Number of associated consumer keys. This value is fixed at 0 for Consumer group rules.</p>
	SecretKeyCount *int64 `json:"SecretKeyCount,omitnil,omitempty" name:"SecretKeyCount"`

	// <p>Monthly carryover switch. Default value: false. It can be set to true only when PeriodUnit is Month, ResourceType is Consumer, SubResourceType is ModelService, and Scope is All.</p>
	QuotaCarryOverEnabled *bool `json:"QuotaCarryOverEnabled,omitnil,omitempty" name:"QuotaCarryOverEnabled"`

	// <p>Maximum carryover quota at the end of the month. This field is required when QuotaCarryOverEnabled=true, and the value must be &gt;0 and ≤ QuotaLimit. This field is ignored when QuotaCarryOverEnabled=false.</p>
	QuotaCarryOverLimit *uint64 `json:"QuotaCarryOverLimit,omitnil,omitempty" name:"QuotaCarryOverLimit"`

	// <p>Quota carried over to the current period. The value is 0 if carryover is not enabled, no quota is carried over in the current period, or the dimension does not support carryover.</p>
	QuotaCarryInAmount *uint64 `json:"QuotaCarryInAmount,omitnil,omitempty" name:"QuotaCarryInAmount"`

	// <p>Effective quota for the current period, = QuotaLimit + QuotaCarryInAmount (in the AllowOverage scenario, the overage percentage is also applied). When carryover is not enabled, EffectiveLimit degrades to the effective hard limit under the current logic and is not affected.</p>
	EffectiveLimit *uint64 `json:"EffectiveLimit,omitnil,omitempty" name:"EffectiveLimit"`

	// <p>Usage status of the user quota. Available indicates that the usage of the specified user can be read. Unavailable indicates that the usage cannot be read temporarily. NotApplicable indicates that a per-user template does not have a single usage value. Returned only for user quotas.</p>
	UsageStatus *string `json:"UsageStatus,omitnil,omitempty" name:"UsageStatus"`

	// <p>User scope. Each indicates that each user is metered independently. Specified indicates a specified user. Returned only for user quotas.</p>
	UserScope *string `json:"UserScope,omitnil,omitempty" name:"UserScope"`

	// <p>Normalized user ID, which is case-sensitive. Returned only for quotas of specified users.</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

type AIGWQuotaAlarmStatistics struct {
	// <p>Number of overages.</p>
	ExceededCount *int64 `json:"ExceededCount,omitnil,omitempty" name:"ExceededCount"`

	// <p>Number of near-limit items.</p>
	NearLimitCount *int64 `json:"NearLimitCount,omitnil,omitempty" name:"NearLimitCount"`

	// <p>Number of warnings.</p>
	WarningCount *int64 `json:"WarningCount,omitnil,omitempty" name:"WarningCount"`

	// <p>Total number of warnings.</p>
	TotalAlarmCount *int64 `json:"TotalAlarmCount,omitnil,omitempty" name:"TotalAlarmCount"`
}

type AIGWQuotaDetail struct {
	// <p>id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>Consumer: Consumer</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Resource ID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Resource name.</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>Quota type.</p><p>Enumeration values:</p><ul><li>RequestCount: number of requests</li><li>TotalToken: total number of tokens</li><li>Cost: cost</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>Quota unit.</p><p>Enumeration values:</p><ul><li>Day: day</li><li>Week: week</li><li>Month: month</li></ul>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>Quota.</p><p>If the quota type is cost, the unit is cent. For example, 1000 indicates 10.00 CNY.</p>
	QuotaLimit *int64 `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>Enable.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Usage.</p>
	Used *int64 `json:"Used,omitnil,omitempty" name:"Used"`

	// <p>Utilization.</p>
	UsageRate *float64 `json:"UsageRate,omitnil,omitempty" name:"UsageRate"`

	// <p>Alert level.</p><p>Enumeration values:</p><ul><li>Normal: Normal</li><li>Warning: Warning</li><li>NearLimit: Near limit</li><li>Exceeded: Limit exceeded</li></ul>
	AlarmLevel *string `json:"AlarmLevel,omitnil,omitempty" name:"AlarmLevel"`

	// <p>Quota rule source.</p><p>Enumeration values:</p><ul><li>Manual: Manually configured</li><li>Default: Default quota</li></ul>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>Quota exceeded behavior.</p><p>Enumeration values:</p><ul><li>Reject: rejects requests</li><li>AllowOverage: allows requests to exceed the quota</li></ul>
	ExceedAction *string `json:"ExceedAction,omitnil,omitempty" name:"ExceedAction"`

	// <p>Creation time.</p><p>Format: YYYY-MM-DD hh:mm:ss.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Update time.</p><p>Parameter format: YYYY-MM-DD hh:mm:ss</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>Whether cache is counted into the quota.</p><p>Enumeration values:</p><ul><li>Full: Fully counted</li><li>Exclude: Cache hits at the gateway are not counted</li></ul>
	CacheHitStat *string `json:"CacheHitStat,omitnil,omitempty" name:"CacheHitStat"`

	// <p>Whether the quota is exceeded.</p>
	SetExceedPercentage *bool `json:"SetExceedPercentage,omitnil,omitempty" name:"SetExceedPercentage"`

	// <p>Overage ratio.</p>
	ExceedPercentage *uint64 `json:"ExceedPercentage,omitnil,omitempty" name:"ExceedPercentage"`

	// <p>Precise usage. For Cost, the unit is yuan, with a precision of 1e-7 yuan. For TotalToken, the unit is token. For RequestCount, the unit is count. This field is omitted if the legacy plugin does not provide a precise value, and the caller can fall back to Used. This value is already converted to the business unit, so do not divide it by ValueScale.</p>
	UsedExact *float64 `json:"UsedExact,omitnil,omitempty" name:"UsedExact"`

	// <p>Full hierarchical path of the Consumer group. This parameter is returned only when ResourceType is ConsumerGroup. If the path is unknown, an empty string is returned. This parameter is omitted for consumers.</p>
	ConsumerGroupPath *string `json:"ConsumerGroupPath,omitnil,omitempty" name:"ConsumerGroupPath"`

	// <p>Whether the Consumer group is valid. This parameter is returned only when ResourceType is ConsumerGroup. If the group does not exist or is not active, the value is false. This parameter is different from the quota rule Enabled field. An omitted field and a false value have different meanings.</p>
	ConsumerGroupActive *bool `json:"ConsumerGroupActive,omitnil,omitempty" name:"ConsumerGroupActive"`

	// <p>Quota information of a specified sub-resource of a resource object in a quota rule, for example, the quota information of a specified model service under the model service resource object.</p>
	SubResources []*AIGWQuotaSubItem `json:"SubResources,omitnil,omitempty" name:"SubResources"`

	// <p>Monthly carryover switch. Default value: false. It can be set to true only when PeriodUnit is Month, ResourceType is Consumer, SubResourceType is ModelService, and Scope is All.</p>
	QuotaCarryOverEnabled *bool `json:"QuotaCarryOverEnabled,omitnil,omitempty" name:"QuotaCarryOverEnabled"`

	// <p>Maximum carryover quota at the end of the month. This field is required when QuotaCarryOverEnabled=true, and the value must be &gt;0 and ≤ QuotaLimit. This field is ignored when QuotaCarryOverEnabled=false.</p>
	QuotaCarryOverLimit *uint64 `json:"QuotaCarryOverLimit,omitnil,omitempty" name:"QuotaCarryOverLimit"`

	// <p>Quota carried over to the current period. The value is 0 if carryover is not enabled, no quota is carried over in the current period, or the dimension does not support carryover.</p>
	QuotaCarryInAmount *uint64 `json:"QuotaCarryInAmount,omitnil,omitempty" name:"QuotaCarryInAmount"`

	// <p>Effective quota for the current period, = QuotaLimit + QuotaCarryInAmount (in the AllowOverage scenario, the overage percentage is also applied). When carryover is not enabled, EffectiveLimit degrades to the effective hard limit under the current logic and is not affected.</p>
	EffectiveLimit *uint64 `json:"EffectiveLimit,omitnil,omitempty" name:"EffectiveLimit"`

	// <p>Quota scope of a resource object at the Consumer granularity. Valid values: all model services (All) or specified model services (Specified).</p><p>Enumeration values:</p><ul><li>All: all</li><li>Specified: specified</li></ul><p>Default value: All</p><p>In user quotas, Scope indicates the model scope, and UserScope indicates the user scope.</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Resource type of the quota at the Consumer granularity, such as "model service".</p><p>Enumeration values:</p><ul><li>ModelService: model service</li></ul><p>Default value: ModelService</p>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>If the Consumer granularity quota supports specified sub-resource quotas, this item is the number of sub-resource quotas.</p>
	SubResourceCount *int64 `json:"SubResourceCount,omitnil,omitempty" name:"SubResourceCount"`

	// <p>Usage status of the user quota. Available indicates that the usage of the specified user can be read. Unavailable indicates that the usage cannot be read temporarily. NotApplicable indicates that a per-user template does not have a single usage value. Returned only for user quotas.</p>
	UsageStatus *string `json:"UsageStatus,omitnil,omitempty" name:"UsageStatus"`

	// <p>User scope. Each indicates that each user is metered independently. Specified indicates a specified user. Returned only for user quotas.</p>
	UserScope *string `json:"UserScope,omitnil,omitempty" name:"UserScope"`

	// <p>Normalized user ID, which is case-sensitive. Returned only for quotas of specified users.</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

type AIGWQuotaList struct {
	// <p>Total.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Quota list.</p>
	DataList []*AIGWQuota `json:"DataList,omitnil,omitempty" name:"DataList"`
}

type AIGWQuotaRelationListItem struct {
	// <p>Id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>Resource type: Consumer or ConsumerGroup (consumer group/organization node).</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Resource ID. For Consumer, pass the consumer ID. For ConsumerGroup, pass the consumer group UUID in the organization view, which is the same as ConsumerGroupId. Do not use the legacy cg-* ID, external organization ID, or Kong internal consumer group UUID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Resource name.</p><p>For example, the consumer name.</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>Quota type.</p><p>Enumeration values:</p><ul><li>RequestCount: number of requests</li><li>TotalToken: total tokens</li><li>Cost: cost</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>Quota period: Day, Week, Month, Year, or Unlimit (not reset by period; does not mean unlimited quota).</p>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>Quota.</p>
	QuotaLimit *uint64 `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>Enable.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Quota scope of a resource object at the Consumer granularity. Valid values: all model services (All) or specified model services (Specified).</p><p>Enumeration values:</p><ul><li>All: all</li><li>Specified: specified model services</li></ul><p>Default value: All</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Resource type of the quota at the Consumer granularity, such as "model service".</p><p>Enumeration values:</p><ul><li>ModelService: model service</li></ul><p>Default value: ModelService</p>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>If the Consumer granularity quota supports specified sub-resource quotas, this item is the number of sub-resource quotas.</p>
	SubResourceCount *uint64 `json:"SubResourceCount,omitnil,omitempty" name:"SubResourceCount"`

	// <p>Creation time.</p><p>Format: YYYY-MM-DD hh:mm:ss.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Update time.</p><p>Parameter format: YYYY-MM-DD hh:mm:ss</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>Rule source: Manual, Default (consumer default rule), or DefaultPolicy (default policy template). For ConsumerGroup, only Manual is supported in this release.</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>Quota exceeded behavior: For Consumer, Reject (rejects requests) or AllowOverage (allows requests to exceed the quota) is supported. For ConsumerGroup, only Reject is supported.</p>
	ExceedAction *string `json:"ExceedAction,omitnil,omitempty" name:"ExceedAction"`

	// <p>Whether cache is counted into the quota.</p><p>Enumeration values:</p><ul><li>Full: Fully counted</li><li>Exclude: Cache hits at the gateway are not counted</li></ul>
	CacheHitStat *string `json:"CacheHitStat,omitnil,omitempty" name:"CacheHitStat"`

	// <p>Overage percentage for consumers. This value is fixed at 0 for Consumer groups.</p>
	ExceedPercentage *uint64 `json:"ExceedPercentage,omitnil,omitempty" name:"ExceedPercentage"`

	// <p>Whether to set the overage percentage. This parameter is available only in the AllowOverage scenario for consumers. It must be set to false for Consumer groups.</p>
	SetExceedPercentage *bool `json:"SetExceedPercentage,omitnil,omitempty" name:"SetExceedPercentage"`

	// <p>Full hierarchical path of the Consumer group. This parameter is returned only when ResourceType is ConsumerGroup. If the path is unknown, an empty string is returned. This parameter is omitted for consumers.</p>
	ConsumerGroupPath *string `json:"ConsumerGroupPath,omitnil,omitempty" name:"ConsumerGroupPath"`

	// <p>Whether the Consumer group is valid. This parameter is returned only when ResourceType is ConsumerGroup. If the group does not exist or is not active, the value is false. This parameter is different from the quota rule Enabled field. An omitted field and a false value have different meanings.</p>
	ConsumerGroupActive *bool `json:"ConsumerGroupActive,omitnil,omitempty" name:"ConsumerGroupActive"`

	// <p>Compatible usage field. For Cost, the value is rounded down to the nearest integer yuan. For TotalToken, the unit is token. For RequestCount, the unit is count. For precise display, use UsedExact first.</p> Returned only for actual rules that support usage query. This field can be omitted for legacy Consumer gateways and DefaultPolicy templates.
	Used *int64 `json:"Used,omitnil,omitempty" name:"Used"`

	// <p>Precise usage. For Cost, the unit is yuan, with a precision of 1e-7 yuan. For TotalToken, the unit is token. For RequestCount, the unit is count. This field is omitted if the legacy plugin does not provide a precise value, and the caller can fall back to Used. This value is already converted to the business unit, so do not divide it by ValueScale.</p> Returned only for actual rules that support usage query. This field can be omitted for legacy Consumer gateways and DefaultPolicy templates.
	UsedExact *float64 `json:"UsedExact,omitnil,omitempty" name:"UsedExact"`

	// <p>Utilization.</p> Returned only for actual rules that support usage query. This field can be omitted for legacy Consumer gateways and DefaultPolicy templates.
	UsageRate *float64 `json:"UsageRate,omitnil,omitempty" name:"UsageRate"`

	// <p>Alert level.</p><p>Enumeration values:</p><ul><li>Normal: normal</li><li>Warning: warning</li><li>NearLimit: near limit</li><li>Exceeded: limit exceeded</li></ul> Returned only for actual rules that support usage query. This field can be omitted for legacy Consumer gateways and DefaultPolicy templates.
	AlarmLevel *string `json:"AlarmLevel,omitnil,omitempty" name:"AlarmLevel"`

	// <p>Number of associated consumer keys. This value is fixed at 0 for Consumer group rules.</p>
	SecretKeyCount *int64 `json:"SecretKeyCount,omitnil,omitempty" name:"SecretKeyCount"`

	// <p>Relationship between the resource that the rule belongs to and the current group: Self, Ancestor, Descendant, or DirectConsumer.</p>
	RelationType *string `json:"RelationType,omitnil,omitempty" name:"RelationType"`

	// <p>Directory level in the deterministic organization path, not the distance relative to the current group. For direct consumers, the level of the current group is used.</p>
	Depth *int64 `json:"Depth,omitnil,omitempty" name:"Depth"`

	// <p>Monthly carryover switch. Default value: false. It can be set to true only when PeriodUnit is Month, ResourceType is Consumer, SubResourceType is ModelService, and Scope is All.</p>
	QuotaCarryOverEnabled *bool `json:"QuotaCarryOverEnabled,omitnil,omitempty" name:"QuotaCarryOverEnabled"`

	// <p>Maximum carryover quota at the end of the month. This field is required when QuotaCarryOverEnabled=true, and the value must be &gt;0 and ≤ QuotaLimit. This field is ignored when QuotaCarryOverEnabled=false.</p>
	QuotaCarryOverLimit *uint64 `json:"QuotaCarryOverLimit,omitnil,omitempty" name:"QuotaCarryOverLimit"`

	// <p>Quota carried over to the current period. The value is 0 if carryover is not enabled, no quota is carried over in the current period, or the dimension does not support carryover.</p>
	QuotaCarryInAmount *uint64 `json:"QuotaCarryInAmount,omitnil,omitempty" name:"QuotaCarryInAmount"`

	// <p>Effective quota for the current period, = QuotaLimit + QuotaCarryInAmount (in the AllowOverage scenario, the overage percentage is also applied). When carryover is not enabled, EffectiveLimit degrades to the effective hard limit under the current logic and is not affected.</p>
	EffectiveLimit *uint64 `json:"EffectiveLimit,omitnil,omitempty" name:"EffectiveLimit"`
}

type AIGWQuotaSubItem struct {
	// <p>Sub-resource ID (for example, model service ID).</p>
	SubResourceId *string `json:"SubResourceId,omitnil,omitempty" name:"SubResourceId"`

	// <p>Independent quota limit for this sub-resource. The value must be greater than 0. The unit is aligned with QuotaType (Cost: CNY, TotalToken: tokens, RequestCount: times).</p>
	QuotaLimit *uint64 `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`
}

type AIGWRedisConfig struct {
	// <p>Host</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>Port.</p>
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>Username.</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>Password.</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>Redis configuration ID.</p>
	RedisConfigId *string `json:"RedisConfigId,omitnil,omitempty" name:"RedisConfigId"`

	// <p>Redis deployment type, such as standalone or cluster.</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type AIGWRerankMaxDocumentsConfig struct {
	// <p>Enable the maximum document count limit.</p>
	EnableMaxDocuments *bool `json:"EnableMaxDocuments,omitnil,omitempty" name:"EnableMaxDocuments"`

	// <p>Maximum document count limit for the Rerank scenario.</p>
	MaxDocumentValue *int64 `json:"MaxDocumentValue,omitnil,omitempty" name:"MaxDocumentValue"`
}

type AIGWRouteModelServiceConfig struct {
	// <p>ModelService name.</p>
	ModelServiceName *string `json:"ModelServiceName,omitnil,omitempty" name:"ModelServiceName"`
}

type AIGWRouteSessionAffinityConfig struct {
	// <p>Whether to enable session affinity.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Affinity parameter type.</p><p>Enumeration values:</p><ul><li>header: Request header</li><li>consumer: Consumer</li></ul>
	SessionKeySource *string `json:"SessionKeySource,omitnil,omitempty" name:"SessionKeySource"`

	// <p>Affinity validity period.</p><p>Unit: seconds (s)</p>
	TTLSeconds *int64 `json:"TTLSeconds,omitnil,omitempty" name:"TTLSeconds"`

	// <p>Request header parameter name.</p>
	HeaderName *string `json:"HeaderName,omitnil,omitempty" name:"HeaderName"`
}

type AIGWSemanticCacheConfig struct {
	// <p>Enable semantic cache.</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>Semantic similarity.</p>
	SimilarityThreshold *float64 `json:"SimilarityThreshold,omitnil,omitempty" name:"SimilarityThreshold"`

	// <p>Maximum token distance.</p>
	MaxTokenDistance *int64 `json:"MaxTokenDistance,omitnil,omitempty" name:"MaxTokenDistance"`

	// <p>Cache timeout period.</p><p>Unit: second.</p>
	TTL *int64 `json:"TTL,omitnil,omitempty" name:"TTL"`

	// <p>vdb configuration.</p>
	VDBConfig *AIGWVDBConfig `json:"VDBConfig,omitnil,omitempty" name:"VDBConfig"`

	// <p>Semantic cache configuration type.</p><p>Valid values:</p><ul><li>ES: ES</li><li>VDB: VDB</li></ul>
	VectorStoreType *string `json:"VectorStoreType,omitnil,omitempty" name:"VectorStoreType"`

	// <p>ES configuration information.</p>
	ESConfig *AIGWESConfig `json:"ESConfig,omitnil,omitempty" name:"ESConfig"`
}

type AIGWSensitiveWordRoute struct {
	// <p>Whether to enable the feature.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>List of model API IDs.</p>
	ModelServiceRefs []*string `json:"ModelServiceRefs,omitnil,omitempty" name:"ModelServiceRefs"`

	// <p>The query API returns a list of model API names.</p>
	ModelServiceNames []*string `json:"ModelServiceNames,omitnil,omitempty" name:"ModelServiceNames"`

	// <p>Routing method.</p><p>Valid values:</p><ul><li>Weighted: weighted routing</li><li>ModelName: routing by model name</li></ul>
	SelectedTypes []*string `json:"SelectedTypes,omitnil,omitempty" name:"SelectedTypes"`

	// <p>Weighted routing configuration.</p>
	WeightedConfig []*CloudNativeAPIGatewayLLMModelServiceRouteWeightedStrategy `json:"WeightedConfig,omitnil,omitempty" name:"WeightedConfig"`

	// <p>Route configuration by route name.</p>
	ModelNameConfig []*CloudNativeAPIGatewayLLMModelServiceRouteModelNameStrategy `json:"ModelNameConfig,omitnil,omitempty" name:"ModelNameConfig"`

	// <p>Standard model name for direct selection of a single model in sensitive word routing. It can be set only when Enabled=true, SelectedTypes is empty, and ModelServiceRefs contains only one model service. When the Weighted or ModelName policy is used, enter the name in the corresponding configuration entry. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

type AIGWSimpleSecretKey struct {
	// <p>Secret key ID.</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// <p>Secret key name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Enablement status.</p><p>Enumeration values:</p><ul><li>Enable: Enable</li><li>Disable: Disable</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Key type.</p><p>Enumeration values:</p><ul><li>ApiKey: ApiKey type</li></ul>
	SecretType *string `json:"SecretType,omitnil,omitempty" name:"SecretType"`

	// <p>Creation time.</p><p>Parameter format: 2026-09-03 14:11:05</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`
}

type AIGWSmartBalanceConfig struct {
	// <p>Load balancing type.</p><p>Valid values:</p><ul><li>LeastRequests: least running requests</li><li>LeastQueued: least queued requests</li><li>LeastTTFT: least TTFT</li><li>LeastTPOT: least TPOT</li></ul>
	Algorithm *string `json:"Algorithm,omitnil,omitempty" name:"Algorithm"`
}

type AIGWTagFilter struct {
	// <p>Matching policy.</p><p>Enumeration values:</p><ul><li>AND</li><li>OR</li></ul>
	MatchStrategy *string `json:"MatchStrategy,omitnil,omitempty" name:"MatchStrategy"`

	// <p>Tag.</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type AIGWTimeWindowConfig struct {
	// <p>Whether to enable the time window. false indicates that the time is not limited.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Time window rules within the same mount point. The time window is valid if any rule is met. A maximum of 3 rules is supported.</p>
	Rules []*AIGWTimeWindowRule `json:"Rules,omitnil,omitempty" name:"Rules"`
}

type AIGWTimeWindowRule struct {
	// <p>Time window rule name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Time window rule priority. If not specified, the default value 100 is used.</p>
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>List of days when the rule takes effect. 1 indicates Monday and 7 indicates Sunday.</p>
	Weekdays []*int64 `json:"Weekdays,omitnil,omitempty" name:"Weekdays"`

	// <p>Rule start time, in the format of HH:mm.</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Rule end time, in the format of HH:mm.</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Read-only. Indicates whether the current time in the gateway time zone matches the rule. This field is ignored when passed in a request.</p>
	CurrentHit *bool `json:"CurrentHit,omitnil,omitempty" name:"CurrentHit"`
}

type AIGWTokenLengthRoute struct {
	// <p>Default tokenizer encoder.</p><p>Enumeration values:</p><ul><li>o200k_base: OpenApi o200k_base</li><li>cl100k_base: OpenApi cl100k_base</li><li>p50k_base: OpenApi p50k_base</li><li>r50k_base: OpenApi r50k_base</li></ul>
	DefaultEncodingName *string `json:"DefaultEncodingName,omitnil,omitempty" name:"DefaultEncodingName"`

	// <p>Default secondary route to be executed when token counting fails, rules are empty, or no rules are matched (currently only one specified model route can be selected).</p>
	DefaultTarget *AIGWLLMModelServiceSubRoute `json:"DefaultTarget,omitnil,omitempty" name:"DefaultTarget"`

	// <p>Rule.</p>
	Rules []*AIGWTokenLengthRouteRule `json:"Rules,omitnil,omitempty" name:"Rules"`
}

type AIGWTokenLengthRouteRule struct {
	// <p>Lower bound of the token length, inclusive. 0 is valid.</p>
	MinTokenLength *int64 `json:"MinTokenLength,omitnil,omitempty" name:"MinTokenLength"`

	// <p>Upper bound of the token length, inclusive.</p>
	MaxTokenLength *int64 `json:"MaxTokenLength,omitnil,omitempty" name:"MaxTokenLength"`

	// <p>Secondary route to be executed when this segment is matched.</p>
	Target *AIGWLLMModelServiceSubRoute `json:"Target,omitnil,omitempty" name:"Target"`
}

type AIGWTopConsumersItem struct {
	// <p>Consumer Id.</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>Consumer name.</p>
	ConsumerName *string `json:"ConsumerName,omitnil,omitempty" name:"ConsumerName"`

	// <p>Number of tokens consumed by this consumer.</p>
	TotalTokens *int64 `json:"TotalTokens,omitnil,omitempty" name:"TotalTokens"`
}

type AIGWUpstreamTLSConfig struct {
	// <p>Indicates whether to verify the upstream server certificate.</p><p>Default value: false</p>
	TLSVerify *bool `json:"TLSVerify,omitnil,omitempty" name:"TLSVerify"`

	// <p>Client certificate ID (for mTLS).</p>
	ClientCertId *string `json:"ClientCertId,omitnil,omitempty" name:"ClientCertId"`

	// <p>List of trusted CA certificate IDs.</p>
	UpstreamCACertIds []*string `json:"UpstreamCACertIds,omitnil,omitempty" name:"UpstreamCACertIds"`
}

type AIGWVDBConfig struct {
	// <p>Request URL.</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>API key</p>
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// <p>vdb database.</p>
	Database *string `json:"Database,omitnil,omitempty" name:"Database"`

	// <p>vdb account.</p>
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// <p>Vector database type.</p><p>Valid values:</p><ul><li>ExternalVDB: Fixed to an external VDB cluster.</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>VDB reference ID.</p>
	VDBConfigId *string `json:"VDBConfigId,omitnil,omitempty" name:"VDBConfigId"`

	// <p>VDB reference configuration name.</p>
	VDBConfigName *string `json:"VDBConfigName,omitnil,omitempty" name:"VDBConfigName"`
}

type APIKeyValidity struct {
	// <p>Validity period mode: Permanent, Date, or Duration. This parameter is required and case-sensitive.</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>Required when Mode=Date, in the format YYYY-MM-DD. The expiration time is calculated as the last valid integer second of the day in the specified TimeZone. This parameter is not allowed for other modes. The final expiration time cannot exceed five calendar years.</p>
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// <p>Required when Mode=Duration. It must be a positive integer. The maximum value is 1827 when Unit=Day, 60 when Unit=Month, and 5 when Unit=Year. The final expiration time cannot exceed five calendar years. This parameter is not allowed for other modes.</p>
	Amount *int64 `json:"Amount,omitnil,omitempty" name:"Amount"`

	// <p>Required when Mode=Duration. Valid values: Day, Month, and Year. This parameter is not allowed for other modes.</p>
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// <p>Required when Mode=Date or Duration. It must be an IANA time zone, for example, Asia/Shanghai. Empty values or Local are not accepted. This parameter is not allowed in Permanent mode.</p>
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`

	// <p>Days before expiration to send reminders. Defaults to [30,7,1] when omitted for limited validity periods. It supports up to 10 unique integers in the range of 1–1827, stored in descending order. To disable reminders, explicitly set DisableReminder=true. The backend supports an empty array to disable reminders, but TencentCloud API forwarding may omit empty arrays, so [] alone cannot be relied on to express the intent to disable reminders. In Permanent mode, only an empty reminder configuration is allowed.</p>
	ReminderDays []*int64 `json:"ReminderDays,omitnil,omitempty" name:"ReminderDays"`

	// <p>Whether to disable expiration reminders. When set to true, the reminder days are cleared. ReminderDays must be omitted or passed as an empty array, and cannot be set together with a non-empty ReminderDays. When set to false or omitted, the ReminderDays rules apply. For limited validity periods, if ReminderDays is not passed, it defaults to [30,7,1]. This field does not modify the key's validity period, enablement status, or plaintext display count.</p>
	DisableReminder *bool `json:"DisableReminder,omitnil,omitempty" name:"DisableReminder"`
}

// Predefined struct for user
type AddCloudNativeAPIGatewayConsumerGroupAuthRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>ModelAPI: model API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>ID of the corresponding resource.</p><ul><li>When ResourceType=ModelAPI, it is the model API ID.</li><li>When ResourceType=MCPServer, it is the MCP Server ID.</li></ul>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>List of consumer group IDs (each ID starting with cg-), with a length of 1 to 10.</p>
	ConsumerGroupIds []*string `json:"ConsumerGroupIds,omitnil,omitempty" name:"ConsumerGroupIds"`

	// <p>Available scope of the AI gateway model.</p>
	ModelScopes []*AIGWModelScope `json:"ModelScopes,omitnil,omitempty" name:"ModelScopes"`
}

type AddCloudNativeAPIGatewayConsumerGroupAuthRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>ModelAPI: model API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>ID of the corresponding resource.</p><ul><li>When ResourceType=ModelAPI, it is the model API ID.</li><li>When ResourceType=MCPServer, it is the MCP Server ID.</li></ul>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>List of consumer group IDs (each ID starting with cg-), with a length of 1 to 10.</p>
	ConsumerGroupIds []*string `json:"ConsumerGroupIds,omitnil,omitempty" name:"ConsumerGroupIds"`

	// <p>Available scope of the AI gateway model.</p>
	ModelScopes []*AIGWModelScope `json:"ModelScopes,omitnil,omitempty" name:"ModelScopes"`
}

func (r *AddCloudNativeAPIGatewayConsumerGroupAuthRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCloudNativeAPIGatewayConsumerGroupAuthRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "ResourceId")
	delete(f, "ConsumerGroupIds")
	delete(f, "ModelScopes")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddCloudNativeAPIGatewayConsumerGroupAuthRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddCloudNativeAPIGatewayConsumerGroupAuthResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddCloudNativeAPIGatewayConsumerGroupAuthResponse struct {
	*tchttp.BaseResponse
	Response *AddCloudNativeAPIGatewayConsumerGroupAuthResponseParams `json:"Response"`
}

func (r *AddCloudNativeAPIGatewayConsumerGroupAuthResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCloudNativeAPIGatewayConsumerGroupAuthResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddCloudNativeAPIGatewayConsumerInGroupRequestParams struct {
	// Gateway instance ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Consumer group ID (starting with cg-).</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>List of consumer IDs, with a length of 1 to 10.</p>
	ConsumerIds []*string `json:"ConsumerIds,omitnil,omitempty" name:"ConsumerIds"`
}

type AddCloudNativeAPIGatewayConsumerInGroupRequest struct {
	*tchttp.BaseRequest
	
	// Gateway instance ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Consumer group ID (starting with cg-).</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>List of consumer IDs, with a length of 1 to 10.</p>
	ConsumerIds []*string `json:"ConsumerIds,omitnil,omitempty" name:"ConsumerIds"`
}

func (r *AddCloudNativeAPIGatewayConsumerInGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCloudNativeAPIGatewayConsumerInGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerGroupId")
	delete(f, "ConsumerIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddCloudNativeAPIGatewayConsumerInGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddCloudNativeAPIGatewayConsumerInGroupResponseParams struct {
	// <p>Whether it is successful.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddCloudNativeAPIGatewayConsumerInGroupResponse struct {
	*tchttp.BaseResponse
	Response *AddCloudNativeAPIGatewayConsumerInGroupResponseParams `json:"Response"`
}

func (r *AddCloudNativeAPIGatewayConsumerInGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCloudNativeAPIGatewayConsumerInGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ApplyCloudNativeAPIGatewayLLMCacheRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>ModelAPI: model API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Resource ID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Whether to enable the feature.</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>Precise cache configuration.</p>
	ExactCache *AIGWExactCacheConfig `json:"ExactCache,omitnil,omitempty" name:"ExactCache"`

	// <p>Semantic cache configuration.</p>
	SemanticCache *AIGWSemanticCacheConfig `json:"SemanticCache,omitnil,omitempty" name:"SemanticCache"`

	// <p>Whether to enable cache isolation.</p>
	EnableCacheIsolation *bool `json:"EnableCacheIsolation,omitnil,omitempty" name:"EnableCacheIsolation"`

	// <p>Cache isolation dimension.</p><p>Enumeration values:</p><ul><li>Consumer: Isolate by consumer</li><li>ConsumerGroup: Isolate by consumer group</li></ul>
	CacheIsolationDimension *string `json:"CacheIsolationDimension,omitnil,omitempty" name:"CacheIsolationDimension"`

	// <p>Cache only successful requests.</p>
	CacheOnlySuccess *bool `json:"CacheOnlySuccess,omitnil,omitempty" name:"CacheOnlySuccess"`

	// <p>Cache request header.</p>
	CacheHeaderIndicator *bool `json:"CacheHeaderIndicator,omitnil,omitempty" name:"CacheHeaderIndicator"`
}

type ApplyCloudNativeAPIGatewayLLMCacheRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>ModelAPI: model API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Resource ID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Whether to enable the feature.</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>Precise cache configuration.</p>
	ExactCache *AIGWExactCacheConfig `json:"ExactCache,omitnil,omitempty" name:"ExactCache"`

	// <p>Semantic cache configuration.</p>
	SemanticCache *AIGWSemanticCacheConfig `json:"SemanticCache,omitnil,omitempty" name:"SemanticCache"`

	// <p>Whether to enable cache isolation.</p>
	EnableCacheIsolation *bool `json:"EnableCacheIsolation,omitnil,omitempty" name:"EnableCacheIsolation"`

	// <p>Cache isolation dimension.</p><p>Enumeration values:</p><ul><li>Consumer: Isolate by consumer</li><li>ConsumerGroup: Isolate by consumer group</li></ul>
	CacheIsolationDimension *string `json:"CacheIsolationDimension,omitnil,omitempty" name:"CacheIsolationDimension"`

	// <p>Cache only successful requests.</p>
	CacheOnlySuccess *bool `json:"CacheOnlySuccess,omitnil,omitempty" name:"CacheOnlySuccess"`

	// <p>Cache request header.</p>
	CacheHeaderIndicator *bool `json:"CacheHeaderIndicator,omitnil,omitempty" name:"CacheHeaderIndicator"`
}

func (r *ApplyCloudNativeAPIGatewayLLMCacheRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ApplyCloudNativeAPIGatewayLLMCacheRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "ResourceId")
	delete(f, "Enable")
	delete(f, "ExactCache")
	delete(f, "SemanticCache")
	delete(f, "EnableCacheIsolation")
	delete(f, "CacheIsolationDimension")
	delete(f, "CacheOnlySuccess")
	delete(f, "CacheHeaderIndicator")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ApplyCloudNativeAPIGatewayLLMCacheRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ApplyCloudNativeAPIGatewayLLMCacheResponseParams struct {
	// <p>Whether it is created successfully.</p>
	Result *AIGWCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ApplyCloudNativeAPIGatewayLLMCacheResponse struct {
	*tchttp.BaseResponse
	Response *ApplyCloudNativeAPIGatewayLLMCacheResponseParams `json:"Response"`
}

func (r *ApplyCloudNativeAPIGatewayLLMCacheResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ApplyCloudNativeAPIGatewayLLMCacheResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AutoSecretKey struct {
	// <p>Secret key name, 2-60 characters.</p><p>The character set is the same as that in "Key Management-Create Key" (Chinese, English, digits, underscores, and hyphens). The -share suffix is not allowed, and duplicate names are not allowed within the same gateway.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Secret key description. Length ≤ 200. Can be empty.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Validity configuration for consumer private API keys. Supported only when the gateway version is &gt;= 3.9.9. If omitted, the default is 90 days in Asia/Shanghai (subject to server-side policy limits). For older versions, omission still means permanent, while explicitly passing this parameter is rejected. Cannot be null. Client-side expiration timestamps are not accepted.</p>
	Validity *APIKeyValidity `json:"Validity,omitnil,omitempty" name:"Validity"`
}

// Predefined struct for user
type BindCloudNativeAPIGatewaySecretKeyRequestParams struct {
	// Gateway instance ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Resource type.
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// Resource ID. Currently, at most one is supported.
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// Key id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

type BindCloudNativeAPIGatewaySecretKeyRequest struct {
	*tchttp.BaseRequest
	
	// Gateway instance ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Resource type.
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// Resource ID. Currently, at most one is supported.
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// Key id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

func (r *BindCloudNativeAPIGatewaySecretKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindCloudNativeAPIGatewaySecretKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "ResourceIds")
	delete(f, "SecretKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BindCloudNativeAPIGatewaySecretKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindCloudNativeAPIGatewaySecretKeyResponseParams struct {
	// Result
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BindCloudNativeAPIGatewaySecretKeyResponse struct {
	*tchttp.BaseResponse
	Response *BindCloudNativeAPIGatewaySecretKeyResponseParams `json:"Response"`
}

func (r *BindCloudNativeAPIGatewaySecretKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindCloudNativeAPIGatewaySecretKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CNAPIGwAIServiceSource struct {
	// <p>Service source.</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>Service ID.</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>Source type.</p>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>Source product.</p>
	SourceProduct *string `json:"SourceProduct,omitnil,omitempty" name:"SourceProduct"`

	// <p>Source configuration information.</p>
	SourceInfo *CNAPIGwAIServiceSourceInfo `json:"SourceInfo,omitnil,omitempty" name:"SourceInfo"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Update time.</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>Connection detection version.</p>
	ProbeVersion *string `json:"ProbeVersion,omitnil,omitempty" name:"ProbeVersion"`
}

type CNAPIGwAIServiceSourceAuth struct {
	// <p>Account.</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>Password.</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>Access Token.</p>
	AccessToken *string `json:"AccessToken,omitnil,omitempty" name:"AccessToken"`
}

type CNAPIGwAIServiceSourceInfo struct {
	// <p>Service source instance id.</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>Authorization information.</p>
	Auth *CNAPIGwAIServiceSourceAuth `json:"Auth,omitnil,omitempty" name:"Auth"`

	// <p>Address list.</p>
	Addresses []*string `json:"Addresses,omitnil,omitempty" name:"Addresses"`

	// <p>Region.</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`
}

type CNAPIGwAIServiceSourceList struct {
	// <p>MCP service list.</p>
	DataList []*CNAPIGwAIServiceSource `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>Total.</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type CNAPIGwConsumer struct {
	// <p>Consumer ID.</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>Name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Update time yyyy-MM-dd hh:mm:ss</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>Consumer priority.</p><p>Enumeration values:</p><ul><li>High: High priority</li><li>Medium: Medium priority</li><li>Low: Low priority</li></ul>
	Priority *string `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Consumer group.</p>
	ConsumerGroups []*CNAPIGwConsumerGroup `json:"ConsumerGroups,omitnil,omitempty" name:"ConsumerGroups"`

	// <p>Synchronization status.</p><p>Enumeration values:</p><ul><li>Fail: Failed</li></ul>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>ModelService: Model service</li><li>Consumer: Consumer</li><li>SecretKey: Secret key</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>Synchronization version.</p>
	SyncedVersion *string `json:"SyncedVersion,omitnil,omitempty" name:"SyncedVersion"`

	// <p>Display name of the consumer. The directory synchronization object can be different from the login name.</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>Consumer login name.</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>Directory consumer status: active / disabled / soft_deleted. The original values of the existing API are retained and not converted to AIGW enums.</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Consumer source: manual / sync. Directory isolation and read-only rules for synchronization objects are retained.</p>
	Origin *string `json:"Origin,omitnil,omitempty" name:"Origin"`

	// <p>ID of the synchronization source that created this consumer. This can be empty for manual consumers.</p>
	SyncSourceId *string `json:"SyncSourceId,omitnil,omitempty" name:"SyncSourceId"`

	// <p>Stable identifier of the object in the external directory. This can be empty for manual consumers.</p>
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`

	// <p>Available scope of the model.</p>
	ModelScope *AIGWModelScope `json:"ModelScope,omitnil,omitempty" name:"ModelScope"`

	// <p>Effective model + provider details.</p>
	EffectiveAllowedModels []*AIGWAllowedModel `json:"EffectiveAllowedModels,omitnil,omitempty" name:"EffectiveAllowedModels"`

	// <p>Model scope inherited from the consumer group.</p>
	ConsumerInheritModelScope *AIGWConsumerModelScope `json:"ConsumerInheritModelScope,omitnil,omitempty" name:"ConsumerInheritModelScope"`
}

type CNAPIGwConsumerGroup struct {
	// <p>Group id.</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>Name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Status: Disable/Enable.</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Update time yyyy-MM-dd hh:mm:ss</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>Number of bound consumers.</p>
	BindCount *uint64 `json:"BindCount,omitnil,omitempty" name:"BindCount"`

	// <p>Synchronization status.</p><p>Enumeration values:</p><ul><li>Fail: Failed</li><li>Succes: Succeeded</li></ul>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>Public: Public</li><li>Private: Private</li><li>SourceDeleted: Source deleted</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>Synchronization version.</p>
	SyncedVersion *string `json:"SyncedVersion,omitnil,omitempty" name:"SyncedVersion"`

	// <p>Read-only external identifier of the retained organization department. Returned only for SoftDeleted objects. Used for subsequent deletion checks and not displayed on the basic information page.</p>
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`

	// <p>Available scope of models in the group.</p>
	ModelScope *AIGWModelScope `json:"ModelScope,omitnil,omitempty" name:"ModelScope"`

	// <p>Effective model + provider details.</p>
	EffectiveAllowedModels []*AIGWAllowedModel `json:"EffectiveAllowedModels,omitnil,omitempty" name:"EffectiveAllowedModels"`
}

type CNAPIGwCreateCommonResult struct {
	// <p>Corresponding id value.</p>
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>Whether it is successful.</p>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`

	// <p>Connectivity retest result when the database source is created/modified.</p>
	Probe *AIGWAISourceProbeInfo `json:"Probe,omitnil,omitempty" name:"Probe"`
}

type CNAPIGwMCPTool struct {
	// <p>Name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Display name.</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>Method.</p><p>Enumeration values:</p><ul><li>GET</li><li>POST</li><li>PUT</li><li>DELETE</li><li>PATCH</li></ul>
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>Message format.</p>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>Service id.</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>Path.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>Parameter.</p>
	InputParams []*CNAPIGwMCPToolParam `json:"InputParams,omitnil,omitempty" name:"InputParams"`

	// <p>Creation time.</p><p>Format: yyyy-MM-dd hh:mm:ss.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Update time.</p><p>Parameter format: yyyy-MM-dd hh:mm:ss</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>tool status.</p><p>Enumeration values:</p><ul><li>Enable: Enable</li><li>Disable: Disable</li><li>Frozen: Frozen due to insufficient quota</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Current version number.</p>
	CurrentVersion *string `json:"CurrentVersion,omitnil,omitempty" name:"CurrentVersion"`

	// <p>Tool type.</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>Database configuration.</p>
	DatabaseConfig *AIGWMCPToolDBConfig `json:"DatabaseConfig,omitnil,omitempty" name:"DatabaseConfig"`
}

type CNAPIGwMCPToolImportResult struct {
	// <p>Reason for the import failure.</p>
	FailedMessage *string `json:"FailedMessage,omitnil,omitempty" name:"FailedMessage"`

	// <p>Request method.</p>
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>MCP Tool name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Request path of the MCP Tool.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>Import result.</p><p>Enumeration values:</p><ul><li>Waiting: Pending import</li><li>Success: Imported successfully</li><li>Failed: Failed to import</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Full backend address of the Tool of the virtual MCP Server.</p>
	UpstreamUrl *string `json:"UpstreamUrl,omitnil,omitempty" name:"UpstreamUrl"`
}

type CNAPIGwMCPToolImportTaskResult struct {
	// <p>Number of failed imports.</p>
	FailedCount *uint64 `json:"FailedCount,omitnil,omitempty" name:"FailedCount"`

	// <p>Total number of processed imported tools.</p>
	ProcessedCount *uint64 `json:"ProcessedCount,omitnil,omitempty" name:"ProcessedCount"`

	// <p>Number of successfully imported tools.</p>
	SuccessCount *uint64 `json:"SuccessCount,omitnil,omitempty" name:"SuccessCount"`

	// <p>Task end time.</p>
	TaskEndTime *string `json:"TaskEndTime,omitnil,omitempty" name:"TaskEndTime"`

	// <p>Task ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>Task start time.</p>
	TaskStartTime *string `json:"TaskStartTime,omitnil,omitempty" name:"TaskStartTime"`

	// <p>Task status.</p><p>Enumeration values:</p><ul><li>Running: Running</li><li>End: Ended</li></ul>
	TaskStatus *string `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// <p>Import result details.</p>
	ToolsImportResult []*CNAPIGwMCPToolImportResult `json:"ToolsImportResult,omitnil,omitempty" name:"ToolsImportResult"`

	// <p>Total number of Tools to be imported.</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type CNAPIGwMCPToolList struct {
	// <p>MCPTool list.</p>
	DataList []*CNAPIGwMCPTool `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>Total.</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type CNAPIGwMCPToolParam struct {
	// <p>Name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Parameter type.</p><p>Valid values:</p><ul><li>string: String</li><li>number: Number</li><li>boolean: Boolean</li><li>array: Array</li><li>object: Object</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>Required.</p>
	Required *bool `json:"Required,omitnil,omitempty" name:"Required"`

	// <p>Location.</p><p>Enumeration values:</p><ul><li>query</li><li>path</li><li>header</li><li>body</li></ul>
	Position *string `json:"Position,omitnil,omitempty" name:"Position"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Default value.</p>
	Default *string `json:"Default,omitnil,omitempty" name:"Default"`

	// <p>Array elements.</p>
	Items *CNAPIGwMCPToolParam `json:"Items,omitnil,omitempty" name:"Items"`

	// <p>Object properties.</p>
	Properties []*CNAPIGwMCPToolParam `json:"Properties,omitnil,omitempty" name:"Properties"`

	// <p>Name for forwarding to the backend.</p><p>If not specified, the original name is used.</p>
	BackendName *string `json:"BackendName,omitnil,omitempty" name:"BackendName"`
}

type CNAPIGwMCPToolPreview struct {
	// <p>ContentType of MCP Tool input parameters.</p><p>Enumeration values:</p><ul><li>application/json: json format</li><li>application/x-www-form-urlencoded: form format</li></ul>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>Description of the MCP Tool.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Parameters of the MCP Tool.</p>
	InputParams []*CNAPIGwMCPToolParam `json:"InputParams,omitnil,omitempty" name:"InputParams"`

	// <p>Request method of the MCP Tool.</p>
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>MCP Tool name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Request path of the MCP Tool.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>Status of the MCP Tool.</p><p>Enumeration values:</p><ul><li>Valid: importable</li><li>Invalid: not importable</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Reason why the import is not possible.</p>
	StatusMessage *string `json:"StatusMessage,omitnil,omitempty" name:"StatusMessage"`

	// <p>Full url path of the tools of the virtual MCP Server.</p>
	UpstreamUrl *string `json:"UpstreamUrl,omitnil,omitempty" name:"UpstreamUrl"`
}

type CNAPIGwParseMCPToolsResult struct {
	// <p>List of MCP Tools.</p>
	DataList []*CNAPIGwMCPToolPreview `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>Number of MCP tools.</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type CNAPIGwSecretKey struct {
	// <p>Number of bindings.</p>
	BindCount *uint64 `json:"BindCount,omitnil,omitempty" name:"BindCount"`

	// <p>Whether it can be bound.</p>
	CanBind *bool `json:"CanBind,omitnil,omitempty" name:"CanBind"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Key generation method.</p><p>Valid values:</p><ul><li>System: Automatically generated by the system</li><li>Custom: User-defined</li><li>KMS: Uses a KMS key</li></ul>
	GenerateType *string `json:"GenerateType,omitnil,omitempty" name:"GenerateType"`

	// <p>JWT credential configuration.</p>
	JWTCredentialConfig *AIGWJWTCredentialConfig `json:"JWTCredentialConfig,omitnil,omitempty" name:"JWTCredentialConfig"`

	// <p>KMS credential name.</p>
	KmsKeyName *string `json:"KmsKeyName,omitnil,omitempty" name:"KmsKeyName"`

	// <p>KMS credential version.</p>
	KmsKeyVersion *string `json:"KmsKeyVersion,omitnil,omitempty" name:"KmsKeyVersion"`

	// <p>Modification time.</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>Secret key name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>OAuth2 credential configuration.</p>
	OAuthCredentialConfig *AIGWOAuthCredentialConfig `json:"OAuthCredentialConfig,omitnil,omitempty" name:"OAuthCredentialConfig"`

	// <p>OIDC credential configuration.</p>
	OIDCCredentialConfig *AIGWOIDCCredentialConfig `json:"OIDCCredentialConfig,omitnil,omitempty" name:"OIDCCredentialConfig"`

	// <p>Agent key type.</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Resource type to which the key belongs.</p><p>Enumeration values:</p><ul><li>Consumer: Consumer</li><li>ModelService: Model service</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Secret key id.</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// <p>Key protocol type.</p>
	SecretType *string `json:"SecretType,omitnil,omitempty" name:"SecretType"`

	// <p>Secret key in plaintext.</p>
	SecretValue *string `json:"SecretValue,omitnil,omitempty" name:"SecretValue"`

	// <p>Status.</p><p>Enumeration values:</p><ul><li>Enable: Enable</li><li>Disable: Disable</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Synchronization status.</p><p>Enumeration values:</p><ul><li>Fail: Failed</li><li>Success: Succeeded</li></ul>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>Public: Public</li><li>Private: Private</li><li>SourceDeleted: Source deleted</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>Synchronization version.</p>
	SyncedVersion *string `json:"SyncedVersion,omitnil,omitempty" name:"SyncedVersion"`

	// <p>AK/SK credential configuration.</p>
	AKSKCredentialConfig *AIGWAKSKCredentialConfig `json:"AKSKCredentialConfig,omitnil,omitempty" name:"AKSKCredentialConfig"`

	// <p>CAM credential configuration.</p>
	CAMCredentialConfig *AIGWCAMCredentialConfig `json:"CAMCredentialConfig,omitnil,omitempty" name:"CAMCredentialConfig"`

	// <p>Bearer Token credential configuration.</p>
	BearerTokenCredentialConfig *AIGWBearerTokenCredentialConfig `json:"BearerTokenCredentialConfig,omitnil,omitempty" name:"BearerTokenCredentialConfig"`

	// <p>Basic Auth credential configuration.</p>
	BasicCredentialConfig *AIGWBasicCredentialConfig `json:"BasicCredentialConfig,omitnil,omitempty" name:"BasicCredentialConfig"`

	// <p>Custom Header credential configuration.</p>
	CustomHeaderCredentialConfig *AIGWCustomHeaderCredentialConfig `json:"CustomHeaderCredentialConfig,omitnil,omitempty" name:"CustomHeaderCredentialConfig"`

	// <p>Custom Query parameter credential configuration.</p>
	QueryParamCredentialConfig *AIGWQueryParamCredentialConfig `json:"QueryParamCredentialConfig,omitnil,omitempty" name:"QueryParamCredentialConfig"`

	// <p>List of model secret keys bound to the consumer secret key.</p>
	BoundModelSecretKeys []*AIGWSimpleSecretKey `json:"BoundModelSecretKeys,omitnil,omitempty" name:"BoundModelSecretKeys"`

	// <p>List of consumer secret keys bound to the model secret key.</p>
	BoundConsumerSecretKeys []*AIGWSimpleSecretKey `json:"BoundConsumerSecretKeys,omitnil,omitempty" name:"BoundConsumerSecretKeys"`

	// <p>Optional return field. It exists only when IncludeCreationInfo is true and ResourceType is Consumer. Credential content generation methods: System: automatically generated; Custom: user-defined; KMS. The legacy GenerateType value AutoWithConsumer is mapped to System. Other values retain the original GenerateType. For unknown values, the frontend displays "Unknown". The original GenerateType is not overwritten.</p>
	CredentialGenerateType *string `json:"CredentialGenerateType,omitnil,omitempty" name:"CredentialGenerateType"`

	// <p>Optional return field. It exists only when IncludeCreationInfo is true and ResourceType is Consumer. Creation sources: Manual: manually created; AutoWithConsumer: automatically created with a consumer; Batch: created in batches. Determined by the persisted BatchId and the original GenerateType, not by name prefix guessing.</p>
	CreationSource *string `json:"CreationSource,omitnil,omitempty" name:"CreationSource"`

	// <p>Optional return field. It exists only when IncludeCreationInfo=true and ResourceType=Consumer. For batch creation, it is the original batch ID. For non-batch creation, it is an empty string. The source association is retained with the secret key and does not disappear when the batch result expires. This field does not indicate that the batch result or plaintext is still readable.</p>
	BatchId *string `json:"BatchId,omitnil,omitempty" name:"BatchId"`

	// <p>Last valid integer second, in UTC RFC3339. The secret key expires one second after this time. It is an empty string for permanent keys or when not applicable.</p>
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>Expiration date, returned as YYYY-MM-DD based on ExpireTimeZone. It is an empty string for permanent keys or when not applicable.</p>
	ExpireDate *string `json:"ExpireDate,omitnil,omitempty" name:"ExpireDate"`

	// <p>IANA time zone of the expiration time, such as Asia/Shanghai. It is an empty string for permanent keys or when not applicable.</p>
	ExpireTimeZone *string `json:"ExpireTimeZone,omitnil,omitempty" name:"ExpireTimeZone"`

	// <p>Days before expiration to send reminders, in descending order. It is an empty array when there are no reminders, for permanent keys, or when not applicable.</p>
	ReminderDays []*int64 `json:"ReminderDays,omitnil,omitempty" name:"ReminderDays"`

	// <p>Optimistic lock version of the validity period. Pass it back as ExpectedExpireVersion when modifying. It is 0 when not applicable.</p>
	ExpireVersion *int64 `json:"ExpireVersion,omitnil,omitempty" name:"ExpireVersion"`

	// <p>Validity period status: NotApplicable, Permanent, Valid, ExpiringSoon, or Expired. ExpiringSoon indicates that the remaining validity period is no more than 7 days.</p>
	ExpirationStatus *string `json:"ExpirationStatus,omitnil,omitempty" name:"ExpirationStatus"`

	// <p>Validity period configuration synchronization status: NotApplicable, Pending, CPApplied, or Failed. CPApplied indicates that the configuration has been applied on the control plane, not that all data planes have confirmed it.</p>
	ExpirationSyncStatus *string `json:"ExpirationSyncStatus,omitnil,omitempty" name:"ExpirationSyncStatus"`

	// <p>Disable reason: empty string, Manual, Expired, or Unknown.</p>
	DisableReason *string `json:"DisableReason,omitnil,omitempty" name:"DisableReason"`

	// <p>Time when the secret key is re-enabled, in UTC RFC3339. It is an empty string when there is no record or when not applicable.</p>
	RecoveryTime *string `json:"RecoveryTime,omitnil,omitempty" name:"RecoveryTime"`

	// <p>Whether the API key plaintext can be read through the dedicated view API. This is determined by the key status, expiration status, and the current caller's permissions.</p>
	CanRevealSecretValue *bool `json:"CanRevealSecretValue,omitnil,omitempty" name:"CanRevealSecretValue"`
}

type CNAPIGwSecretKeyList struct {
	// <p>List of secret keys.</p>
	SecretKeys []*CNAPIGwSecretKey `json:"SecretKeys,omitnil,omitempty" name:"SecretKeys"`

	// <p>Total.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Number of currently visible and enabled consumer private API keys that expire within 7 days. This count is based on basic filters and is not affected by pagination or the ExpirationStatus filter. It is 0 when not applicable.</p>
	ExpiringSoonCount *int64 `json:"ExpiringSoonCount,omitnil,omitempty" name:"ExpiringSoonCount"`
}

// Predefined struct for user
type CheckCloudNativeAPIGatewayAIQuotaConflictRequestParams struct {
	// <p>Instance id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>Consumer: Consumer</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Quota type.</p><p>Enumeration values:</p><ul><li>RequestCount: Number of requests</li><li>TotalToken: Total tokens</li><li>Cost: Cost</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>Quota period.</p><p>Enumeration values:</p><ul><li>Day: day</li><li>Week: week</li><li>Month: month</li><li>Year: year</li></ul>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>Resource ID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Quota sub-resource type.</p><p>Enumeration values:</p><ul><li>ModelService: model service</li><li>MCPServer: MCP service</li><li>MCPTool: MCP tool</li></ul><p>Default value: ModelService</p>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>Required only when ResourceType=User. Each configures an independent quota for each user. Specified configures an independent quota for a specified user. For the same sub-resource type, quota type, and period, enabled rules for specified users take precedence.</p>
	UserScope *string `json:"UserScope,omitnil,omitempty" name:"UserScope"`

	// <p>Required when UserScope=Specified. Omit or pass an empty string when UserScope=Each. After removing leading and trailing ASCII whitespace, the length must be 1–128 bytes. The value is case-sensitive and can contain only letters, digits, and the characters _ - . @.</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

type CheckCloudNativeAPIGatewayAIQuotaConflictRequest struct {
	*tchttp.BaseRequest
	
	// <p>Instance id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>Consumer: Consumer</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Quota type.</p><p>Enumeration values:</p><ul><li>RequestCount: Number of requests</li><li>TotalToken: Total tokens</li><li>Cost: Cost</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>Quota period.</p><p>Enumeration values:</p><ul><li>Day: day</li><li>Week: week</li><li>Month: month</li><li>Year: year</li></ul>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>Resource ID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Quota sub-resource type.</p><p>Enumeration values:</p><ul><li>ModelService: model service</li><li>MCPServer: MCP service</li><li>MCPTool: MCP tool</li></ul><p>Default value: ModelService</p>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>Required only when ResourceType=User. Each configures an independent quota for each user. Specified configures an independent quota for a specified user. For the same sub-resource type, quota type, and period, enabled rules for specified users take precedence.</p>
	UserScope *string `json:"UserScope,omitnil,omitempty" name:"UserScope"`

	// <p>Required when UserScope=Specified. Omit or pass an empty string when UserScope=Each. After removing leading and trailing ASCII whitespace, the length must be 1–128 bytes. The value is case-sensitive and can contain only letters, digits, and the characters _ - . @.</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

func (r *CheckCloudNativeAPIGatewayAIQuotaConflictRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckCloudNativeAPIGatewayAIQuotaConflictRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "QuotaType")
	delete(f, "PeriodUnit")
	delete(f, "ResourceId")
	delete(f, "SubResourceType")
	delete(f, "UserScope")
	delete(f, "UserId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CheckCloudNativeAPIGatewayAIQuotaConflictRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckCloudNativeAPIGatewayAIQuotaConflictResponseParams struct {
	// <p>Whether there is a conflict.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CheckCloudNativeAPIGatewayAIQuotaConflictResponse struct {
	*tchttp.BaseResponse
	Response *CheckCloudNativeAPIGatewayAIQuotaConflictResponseParams `json:"Response"`
}

func (r *CheckCloudNativeAPIGatewayAIQuotaConflictResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckCloudNativeAPIGatewayAIQuotaConflictResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckCloudNativeAPIGatewayMCPRouteMatchRequestParams struct {
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Route ID used to exclude itself during modification.</p>
	ExcludeRouteId *string `json:"ExcludeRouteId,omitnil,omitempty" name:"ExcludeRouteId"`

	// <p>Header matching rule.</p>
	HeaderMatch []*AIGWHeaderRule `json:"HeaderMatch,omitnil,omitempty" name:"HeaderMatch"`

	// <p>http method</p>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>Path.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>path matching method.</p><p>Enumeration values:</p><ul><li>Exact</li><li>Prefix</li><li>Regex</li></ul>
	PathMatchType *string `json:"PathMatchType,omitnil,omitempty" name:"PathMatchType"`
}

type CheckCloudNativeAPIGatewayMCPRouteMatchRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Route ID used to exclude itself during modification.</p>
	ExcludeRouteId *string `json:"ExcludeRouteId,omitnil,omitempty" name:"ExcludeRouteId"`

	// <p>Header matching rule.</p>
	HeaderMatch []*AIGWHeaderRule `json:"HeaderMatch,omitnil,omitempty" name:"HeaderMatch"`

	// <p>http method</p>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>Path.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>path matching method.</p><p>Enumeration values:</p><ul><li>Exact</li><li>Prefix</li><li>Regex</li></ul>
	PathMatchType *string `json:"PathMatchType,omitnil,omitempty" name:"PathMatchType"`
}

func (r *CheckCloudNativeAPIGatewayMCPRouteMatchRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckCloudNativeAPIGatewayMCPRouteMatchRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ExcludeRouteId")
	delete(f, "HeaderMatch")
	delete(f, "Methods")
	delete(f, "Path")
	delete(f, "PathMatchType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CheckCloudNativeAPIGatewayMCPRouteMatchRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckCloudNativeAPIGatewayMCPRouteMatchResponseParams struct {
	// <p>Whether there is a conflict.</p>
	Result *AIGWMCPRouteCheckResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CheckCloudNativeAPIGatewayMCPRouteMatchResponse struct {
	*tchttp.BaseResponse
	Response *CheckCloudNativeAPIGatewayMCPRouteMatchResponseParams `json:"Response"`
}

func (r *CheckCloudNativeAPIGatewayMCPRouteMatchResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckCloudNativeAPIGatewayMCPRouteMatchResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckCloudNativeAPIGatewayMCPToolVersionExistRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>mcp tool version id.</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

type CheckCloudNativeAPIGatewayMCPToolVersionExistRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>mcp tool version id.</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

func (r *CheckCloudNativeAPIGatewayMCPToolVersionExistRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckCloudNativeAPIGatewayMCPToolVersionExistRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ToolId")
	delete(f, "ToolVersion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CheckCloudNativeAPIGatewayMCPToolVersionExistRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckCloudNativeAPIGatewayMCPToolVersionExistResponseParams struct {
	// <p>Whether the version exists.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CheckCloudNativeAPIGatewayMCPToolVersionExistResponse struct {
	*tchttp.BaseResponse
	Response *CheckCloudNativeAPIGatewayMCPToolVersionExistResponseParams `json:"Response"`
}

func (r *CheckCloudNativeAPIGatewayMCPToolVersionExistResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckCloudNativeAPIGatewayMCPToolVersionExistResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CloudNativeAPIGatewayLLMModelAPI struct {
	// <p>ModelAPI ID.</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Modification time.</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>Unique identifier name of the AI gateway LLM model API. Format: 2 to 50 characters, supporting letters, digits, and underscores.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Specifies the business scenario to be selected. Valid value: Chat.</p>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>Request protocol corresponding to the business scenario. Valid value: OpenAI (Currently, only OpenAI is supported).</p>
	RequestProtocol *string `json:"RequestProtocol,omitnil,omitempty" name:"RequestProtocol"`

	// <p>List of routes.</p>
	RouteList []*DefaultKongRoute `json:"RouteList,omitnil,omitempty" name:"RouteList"`

	// <p>Specifies the unified prefix for the API. Format: It starts with a slash (/) and can contain letters, digits, and hyphens.</p>
	BasePath *string `json:"BasePath,omitnil,omitempty" name:"BasePath"`

	// <p>Path simplification.<br>When enabled: client request path -> remove Base Path -> the backend receives a simplified path.<br>When disabled: client request path -> passed to the backend in full.</p>
	StripPath *bool `json:"StripPath,omitnil,omitempty" name:"StripPath"`

	// <p>Description of the ModelAPI.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>ModelService ID.</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>ModelService name.</p>
	ModelServiceName *string `json:"ModelServiceName,omitnil,omitempty" name:"ModelServiceName"`

	// <p>ModelService routing policy (how to route to the ModelService).</p>
	ModelServiceRoute *CloudNativeAPIGatewayLLMModelServiceRoute `json:"ModelServiceRoute,omitnil,omitempty" name:"ModelServiceRoute"`

	// <p>HTTP request header matching rule, used to route to different ModelServices based on request headers.</p>
	MatchHeaders []*AIGWKVMatch `json:"MatchHeaders,omitnil,omitempty" name:"MatchHeaders"`

	// <p>Whether to enable cross-service fallback.</p>
	EnableCrossServiceFallback *bool `json:"EnableCrossServiceFallback,omitnil,omitempty" name:"EnableCrossServiceFallback"`

	// <p>Cross-service fallback configuration details.</p>
	CrossServiceFallbackConfig *AIGWCrossServiceFallbackConfig `json:"CrossServiceFallbackConfig,omitnil,omitempty" name:"CrossServiceFallbackConfig"`

	// <p>Whether to display the ModelAPI.</p>
	DescribeCloudNativeAPIGatewayLLMModelAPI *bool `json:"DescribeCloudNativeAPIGatewayLLMModelAPI,omitnil,omitempty" name:"DescribeCloudNativeAPIGatewayLLMModelAPI"`

	// <p>Tag.</p>
	TagFilter *AIGWTagFilter `json:"TagFilter,omitnil,omitempty" name:"TagFilter"`

	// <p>Log display-related switches.</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>Log data masking rule.</p>
	LogDesensitizeConfig *AIGWLogDesensitizeConfig `json:"LogDesensitizeConfig,omitnil,omitempty" name:"LogDesensitizeConfig"`

	// <p>Forwarding data masking rule.</p>
	ForwardDesensitizeConfig *AIGWForwardDesensitizeConfig `json:"ForwardDesensitizeConfig,omitnil,omitempty" name:"ForwardDesensitizeConfig"`

	// <p>Upper limit of rerank documents.</p>
	MaxDocumentsConfig *AIGWRerankMaxDocumentsConfig `json:"MaxDocumentsConfig,omitnil,omitempty" name:"MaxDocumentsConfig"`

	// <p>Sensitive word routing configuration.</p>
	SensitiveWordRoute *AIGWSensitiveWordRoute `json:"SensitiveWordRoute,omitnil,omitempty" name:"SensitiveWordRoute"`

	// <p>Consumer group model scope.</p>
	ConsumerGroupModelScopes []*AIGWAuthModelScopeItem `json:"ConsumerGroupModelScopes,omitnil,omitempty" name:"ConsumerGroupModelScopes"`

	// <p>Model scope inherited by the consumer.</p>
	ConsumerInheritModelScope *AIGWConsumerModelScope `json:"ConsumerInheritModelScope,omitnil,omitempty" name:"ConsumerInheritModelScope"`

	// <p>Consumer model scope.</p>
	ConsumerDirectModelScopes []*AIGWAuthModelScopeItem `json:"ConsumerDirectModelScopes,omitnil,omitempty" name:"ConsumerDirectModelScopes"`

	// <p>Consumer key model scope.</p>
	SecretKeyModelScopes []*AIGWAuthModelScopeItem `json:"SecretKeyModelScopes,omitnil,omitempty" name:"SecretKeyModelScopes"`

	// <p>Request priority configuration.</p>
	PriorityScheduleConfig *AIGWPriorityScheduleConfig `json:"PriorityScheduleConfig,omitnil,omitempty" name:"PriorityScheduleConfig"`

	// <p>Whether the ModelAPI supports debugging in Playground.</p>
	PlaygroundAvailable *bool `json:"PlaygroundAvailable,omitnil,omitempty" name:"PlaygroundAvailable"`

	// <p>Entry model name routing rule currently configured for the model API. It matches the name or alias in ModelNames based on the top-level model field in the request body. If not configured, this entry routing rule is not enabled.</p>
	ModelNameRoute *AIGWModelNameRoute `json:"ModelNameRoute,omitnil,omitempty" name:"ModelNameRoute"`

	// <p>Top-level standard model name currently configured for the single-model API. It applies only to the associated TIONE model service. If empty, it is not configured. In multi-model scenarios, the standard model name is returned in each route or fallback entry.</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

type CloudNativeAPIGatewayLLMModelFallbackRule struct {
	// Alternative models. If the primary model is unavailable, these models are tried in sequence.
	FallbackModels []*string `json:"FallbackModels,omitnil,omitempty" name:"FallbackModels"`
}

type CloudNativeAPIGatewayLLMModelParamCheckInfo struct {
	// List of allowed models.
	AllowModelList []*string `json:"AllowModelList,omitnil,omitempty" name:"AllowModelList"`

	// Handling policy when the model parameter validation fails. Options: Return404 (returns 404) and FallBackToDefaultModel (downgrades to the default model).
	ModelValidationFailureStrategy *string `json:"ModelValidationFailureStrategy,omitnil,omitempty" name:"ModelValidationFailureStrategy"`
}

type CloudNativeAPIGatewayLLMModelService struct {
	// <p>ModelService ID.</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>ModelService name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Modification time.</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>Service type. Currently, only xa0LLMService is supported.</p>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>Specifies the model provider to be selected. Options: OpenAI, Anthropic, Azure OpenAI, and Custom HTTP.</p>
	ModelProvider *string `json:"ModelProvider,omitnil,omitempty" name:"ModelProvider"`

	// <p>API protocol standard, which varies dynamically by vendor: OpenAI -> OpenAI/v1, Anthropic -> Anthropic/v1, and so on.</p>
	ModelProtocol *string `json:"ModelProtocol,omitnil,omitempty" name:"ModelProtocol"`

	// <p>Custom model request URL.</p>
	UpstreamURL *string `json:"UpstreamURL,omitnil,omitempty" name:"UpstreamURL"`

	// <p>Model selection method. Options: Specify (specified model), and PassThrough (pass-through request model).</p>
	ModelSelector *string `json:"ModelSelector,omitnil,omitempty" name:"ModelSelector"`

	// <p>Default model. This parameter is required when the model selection method is `Specify`.</p>
	DefaultModel *string `json:"DefaultModel,omitnil,omitempty" name:"DefaultModel"`

	// <p>Whether to enable model downgrade. It is required when the model selection method is Specify.</p>
	EnableModelFallback *bool `json:"EnableModelFallback,omitnil,omitempty" name:"EnableModelFallback"`

	// <p>Fallback model rule that can be configured. This field is required when EnableSpecifyModelFallbackxa0 is set to true.</p>
	ModelFallbackRule *CloudNativeAPIGatewayLLMModelFallbackRule `json:"ModelFallbackRule,omitnil,omitempty" name:"ModelFallbackRule"`

	// <p>Whether to enable model parameter validation and validate the model parameter passed by the client. This field is required when the model selection mode is PassThrough.</p>
	EnableModelParamCheck *bool `json:"EnableModelParamCheck,omitnil,omitempty" name:"EnableModelParamCheck"`

	// <p>Model validation information. It is required when EnableModelParamCheckxa0 is set to true.</p>
	ModelParamCheckRule *CloudNativeAPIGatewayLLMModelParamCheckInfo `json:"ModelParamCheckRule,omitnil,omitempty" name:"ModelParamCheckRule"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Connection timeout period.</p><p>Value range: [1, 3600000]</p><p>Unit: milliseconds</p><p>Default value: 10000</p>
	ConnectTimeout *int64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>Write timeout period</p><p>Value range: [1, 3600000].</p><p>Unit: milliseconds.</p><p>Default value: 60000.</p>
	WriteTimeout *int64 `json:"WriteTimeout,omitnil,omitempty" name:"WriteTimeout"`

	// <p>Read timeout period.</p><p>Value range: [1, 3600000]</p><p>Unit: milliseconds</p>
	ReadTimeout *int64 `json:"ReadTimeout,omitnil,omitempty" name:"ReadTimeout"`

	// <p>Number of retries.</p><p>Value range: [0, 5].</p><p>Unit: count.</p><p>Default value: 0.</p>
	Retries *int64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// <p>Path concatenation mode.</p><p>Enumeration values:</p><ul><li>FixedPath: fixed path</li><li>AutoConcat: automatic concatenation</li></ul>
	UpstreamUrlMode *string `json:"UpstreamUrlMode,omitnil,omitempty" name:"UpstreamUrlMode"`

	// <p>sni</p>
	SNI *string `json:"SNI,omitnil,omitempty" name:"SNI"`

	// <p>Quota limit.</p>
	QuotaLimit *AIGWLLMQuotaLimit `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>Tag.</p>
	Tags *string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>Bound ModelService secret key.</p>
	SecretKeyIds []*string `json:"SecretKeyIds,omitnil,omitempty" name:"SecretKeyIds"`

	// <p>Model rewrite rule.</p>
	ModelRewriteRules []*AIGWModelRewriteRule `json:"ModelRewriteRules,omitnil,omitempty" name:"ModelRewriteRules"`

	// <p>Service source.</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>Namespace.</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>Service name.</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>Namespace.</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>Extended parameters.</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>Custom model provider name.</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>Whether to enable key rotation.</p>
	KeyRotationEnabled *bool `json:"KeyRotationEnabled,omitnil,omitempty" name:"KeyRotationEnabled"`

	// <p>Key rotation period.</p><p>Unit: Days.</p>
	KeyRotationPeriodDays *uint64 `json:"KeyRotationPeriodDays,omitnil,omitempty" name:"KeyRotationPeriodDays"`

	// <p>External service source ID.</p>
	ExternalInstanceId *string `json:"ExternalInstanceId,omitnil,omitempty" name:"ExternalInstanceId"`

	// <p>CLB configuration.</p>
	LoadBalanceConfig *AIGWLoadBalanceConfig `json:"LoadBalanceConfig,omitnil,omitempty" name:"LoadBalanceConfig"`

	// <p>Whether it can be published to the plaza.</p>
	CanPublish *bool `json:"CanPublish,omitnil,omitempty" name:"CanPublish"`

	// <p>Publishing status.</p><p>Enumeration values:</p><ul><li>Unpublished: Unpublished</li><li>Published: Published</li></ul>
	PublishStatus *string `json:"PublishStatus,omitnil,omitempty" name:"PublishStatus"`

	// <p>Synchronization status.</p><p>Enumeration values:</p><ul><li>Success: Succeeded</li><li>Fail: Failed</li></ul>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>Public: Public</li><li>Private: Private</li><li>SourceDeleted: Source deleted</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>Synchronization version.</p>
	SyncedVersion *string `json:"SyncedVersion,omitnil,omitempty" name:"SyncedVersion"`

	// <p>Model service status.</p><p>Enumeration values:</p><ul><li>Online: Online</li><li>Offline: Offline</li><li>Error: Health check exception</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Whether to enable health check.</p>
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// <p>Health check configuration.</p>
	HealthCheck *AIGWLLMHealthCheckSetting `json:"HealthCheck,omitnil,omitempty" name:"HealthCheck"`

	// <p>Content length limit configuration.</p>
	LengthLimitConfig *AIGWLengthLimitConfig `json:"LengthLimitConfig,omitnil,omitempty" name:"LengthLimitConfig"`

	// <p>Intelligent CLB configuration.</p>
	SmartBalance *AIGWSmartBalanceConfig `json:"SmartBalance,omitnil,omitempty" name:"SmartBalance"`

	// <p>Custom model provider ID.</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`
}

type CloudNativeAPIGatewayLLMModelServiceRoute struct {
	// <p>Effective routing policy. The array must contain exactly one item. Top-level supports Weighted, ModelName, IntentRoute, LatencyPriority, TokenLengthRoute, CacheAwareRoute, and Auto. Secondary targets of TokenLengthRoute support ModelService, Weighted, and LatencyPriority. If Auto is selected, AutoRouteConfig must be filled in, and the gateway version must be 3.9.9 or later and support intelligent routing. When AUTO intelligent compression is enabled, the scenario must be text generation (Chat).</p>
	SelectedTypes []*string `json:"SelectedTypes,omitnil,omitempty" name:"SelectedTypes"`

	// <p>Weighted routing configuration, up to 10 entries.</p>
	WeightedConfig []*CloudNativeAPIGatewayLLMModelServiceRouteWeightedStrategy `json:"WeightedConfig,omitnil,omitempty" name:"WeightedConfig"`

	// <p>Model name routing configuration, up to 10 entries.</p>
	ModelNameConfig []*CloudNativeAPIGatewayLLMModelServiceRouteModelNameStrategy `json:"ModelNameConfig,omitnil,omitempty" name:"ModelNameConfig"`

	// <p>Intent recognition.</p>
	IntentRouteConfig *AIGWIntentRoute `json:"IntentRouteConfig,omitnil,omitempty" name:"IntentRouteConfig"`

	// <p>Delayed routing.</p>
	LatencyPriorityConfig *AIGWLatencyPriorityConfig `json:"LatencyPriorityConfig,omitnil,omitempty" name:"LatencyPriorityConfig"`

	// <p>Prefix cache-aware routing.</p>
	CacheAwareRouteConfig *AIGWCacheAwareRouteConfig `json:"CacheAwareRouteConfig,omitnil,omitempty" name:"CacheAwareRouteConfig"`

	// <p>token length route.</p>
	TokenLengthRouteConfig *AIGWTokenLengthRoute `json:"TokenLengthRouteConfig,omitnil,omitempty" name:"TokenLengthRouteConfig"`

	// <p>Route session affinity configuration.</p>
	RouteSessionAffinityConfig *AIGWRouteSessionAffinityConfig `json:"RouteSessionAffinityConfig,omitnil,omitempty" name:"RouteSessionAffinityConfig"`

	// <p>AUTO intelligent routing configuration. Required when SelectedTypes is Auto.</p>
	AutoRouteConfig *AIGWAutoRouteConfig `json:"AutoRouteConfig,omitnil,omitempty" name:"AutoRouteConfig"`

	// <p>Whether model name matching is case-insensitive. When enabled, the request model name is compared with the MatchModelName rule without case sensitivity during ModelName routing. This is supported only when the gateway version &gt;= 3.9.9. For earlier versions, this field is returned as null.</p>
	CaseInsensitive *bool `json:"CaseInsensitive,omitnil,omitempty" name:"CaseInsensitive"`
}

type CloudNativeAPIGatewayLLMModelServiceRouteModelNameStrategy struct {
	// <p>ModelService ID.</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>Matched ModelService.</p>
	MatchModelName *string `json:"MatchModelName,omitnil,omitempty" name:"MatchModelName"`

	// <p>Rewrite model.</p>
	RewriteModelName *string `json:"RewriteModelName,omitnil,omitempty" name:"RewriteModelName"`

	// <p>Standard model name corresponding to ModelServiceId in the current model name matching routing entry. An empty value indicates that it is not configured. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

type CloudNativeAPIGatewayLLMModelServiceRouteWeightedStrategy struct {
	// <p>ModelService ID.</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>Weight value.</p>
	Weight *int64 `json:"Weight,omitnil,omitempty" name:"Weight"`

	// <p>Standard model name corresponding to ModelServiceId in the current weighted routing entry. An empty value indicates that it is not configured. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

// Predefined struct for user
type CompareCloudNativeAPIGatewayMCPToolVersionRequestParams struct {
	// <p>Source version number for comparison.</p>
	BaseVersion *string `json:"BaseVersion,omitnil,omitempty" name:"BaseVersion"`

	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Target version number for comparison.</p>
	TargetVersion *string `json:"TargetVersion,omitnil,omitempty" name:"TargetVersion"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`
}

type CompareCloudNativeAPIGatewayMCPToolVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>Source version number for comparison.</p>
	BaseVersion *string `json:"BaseVersion,omitnil,omitempty" name:"BaseVersion"`

	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Target version number for comparison.</p>
	TargetVersion *string `json:"TargetVersion,omitnil,omitempty" name:"TargetVersion"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`
}

func (r *CompareCloudNativeAPIGatewayMCPToolVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CompareCloudNativeAPIGatewayMCPToolVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BaseVersion")
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "TargetVersion")
	delete(f, "ToolId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CompareCloudNativeAPIGatewayMCPToolVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CompareCloudNativeAPIGatewayMCPToolVersionResponseParams struct {
	// <p>Comparison summary.</p>
	Result *AIGWChangeSummary `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CompareCloudNativeAPIGatewayMCPToolVersionResponse struct {
	*tchttp.BaseResponse
	Response *CompareCloudNativeAPIGatewayMCPToolVersionResponseParams `json:"Response"`
}

func (r *CompareCloudNativeAPIGatewayMCPToolVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CompareCloudNativeAPIGatewayMCPToolVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAIGWCustomGuardrailPolicyRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Policy name, unique within the same gateway, 1 to 64 characters in length.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Review service configuration.</p>
	ServiceConfig *CustomGuardrailServiceConfigInput `json:"ServiceConfig,omitnil,omitempty" name:"ServiceConfig"`

	// <p>Review response determination configuration.</p>
	DecisionConfig *CustomGuardrailDecisionConfigInput `json:"DecisionConfig,omitnil,omitempty" name:"DecisionConfig"`

	// <p>Resource binding scope: global or resource. When modifying, pass the new complete scope instead of appending incrementally.</p>
	Scope *CustomGuardrailScopeInput `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Required. The authentication type must be explicitly selected. For no authentication, enter {"AuthType":"none"}.</p>
	AuthConfig *CustomGuardrailAuthConfigInput `json:"AuthConfig,omitnil,omitempty" name:"AuthConfig"`

	// <p>Required. Direction, HandleAction, TimeoutMs, and FailureMode must all be explicitly specified.</p>
	BehaviorConfig *CustomGuardrailBehaviorConfigInput `json:"BehaviorConfig,omitnil,omitempty" name:"BehaviorConfig"`

	// <p>Policy description, up to 200 characters.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Whether to enable the policy. Default value: true.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Filtering and sampling configuration.</p>
	FilterConfig *CustomGuardrailFilterConfigInput `json:"FilterConfig,omitnil,omitempty" name:"FilterConfig"`
}

type CreateAIGWCustomGuardrailPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Policy name, unique within the same gateway, 1 to 64 characters in length.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Review service configuration.</p>
	ServiceConfig *CustomGuardrailServiceConfigInput `json:"ServiceConfig,omitnil,omitempty" name:"ServiceConfig"`

	// <p>Review response determination configuration.</p>
	DecisionConfig *CustomGuardrailDecisionConfigInput `json:"DecisionConfig,omitnil,omitempty" name:"DecisionConfig"`

	// <p>Resource binding scope: global or resource. When modifying, pass the new complete scope instead of appending incrementally.</p>
	Scope *CustomGuardrailScopeInput `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Required. The authentication type must be explicitly selected. For no authentication, enter {"AuthType":"none"}.</p>
	AuthConfig *CustomGuardrailAuthConfigInput `json:"AuthConfig,omitnil,omitempty" name:"AuthConfig"`

	// <p>Required. Direction, HandleAction, TimeoutMs, and FailureMode must all be explicitly specified.</p>
	BehaviorConfig *CustomGuardrailBehaviorConfigInput `json:"BehaviorConfig,omitnil,omitempty" name:"BehaviorConfig"`

	// <p>Policy description, up to 200 characters.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Whether to enable the policy. Default value: true.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Filtering and sampling configuration.</p>
	FilterConfig *CustomGuardrailFilterConfigInput `json:"FilterConfig,omitnil,omitempty" name:"FilterConfig"`
}

func (r *CreateAIGWCustomGuardrailPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAIGWCustomGuardrailPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "ServiceConfig")
	delete(f, "DecisionConfig")
	delete(f, "Scope")
	delete(f, "AuthConfig")
	delete(f, "BehaviorConfig")
	delete(f, "Description")
	delete(f, "Enabled")
	delete(f, "FilterConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAIGWCustomGuardrailPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAIGWCustomGuardrailPolicyResponseParams struct {
	// <p>API business result, located in Response.Result of the complete TencentCloud API response. Even if Success is present, it must be determined separately. Response.RequestId is the identifier of this TencentCloud API request.</p>
	Result *CreateAIGWCustomGuardrailPolicyResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAIGWCustomGuardrailPolicyResponse struct {
	*tchttp.BaseResponse
	Response *CreateAIGWCustomGuardrailPolicyResponseParams `json:"Response"`
}

func (r *CreateAIGWCustomGuardrailPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAIGWCustomGuardrailPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateAIGWCustomGuardrailPolicyResult struct {
	// <p>Whether this configuration synchronization is fully successful. Even if the TencentCloud API does not return Response.Error, you still need to check this value, SyncStatus, and FailedResources.</p>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`

	// <p>ID of the created policy.</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>Business resource references successfully synchronized this time. The Modify response does not return a strict incremental difference set.</p>
	AddedResources []*CustomGuardrailResourceRef `json:"AddedResources,omitnil,omitempty" name:"AddedResources"`

	// <p>Failed resources and reasons. If this field is not empty, configuration synchronization still needs to be processed. Do not determine that all operations are successful based on HTTP 200.</p>
	FailedResources []*CustomGuardrailSyncFailure `json:"FailedResources,omitnil,omitempty" name:"FailedResources"`

	// <p>Synchronization status. pending: pending synchronization. synced: this configuration synchronization is completed. partial: some resources failed. failed: failed. This field needs to be used together with FailedResources/SyncError. synced does not mean that end-to-end service verification is completed for all data plane instances.</p>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`
}

// Predefined struct for user
type CreateAIGWLLMAutoRouteRecommendationRequestParams struct {
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>List of candidate ModelService IDs, 2 to 200 items, no duplicates. Each service belongs to this instance, specifies a model, and has at least one capability feature.</p>
	ModelServiceIds []*string `json:"ModelServiceIds,omitnil,omitempty" name:"ModelServiceIds"`
}

type CreateAIGWLLMAutoRouteRecommendationRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>List of candidate ModelService IDs, 2 to 200 items, no duplicates. Each service belongs to this instance, specifies a model, and has at least one capability feature.</p>
	ModelServiceIds []*string `json:"ModelServiceIds,omitnil,omitempty" name:"ModelServiceIds"`
}

func (r *CreateAIGWLLMAutoRouteRecommendationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAIGWLLMAutoRouteRecommendationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelServiceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAIGWLLMAutoRouteRecommendationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAIGWLLMAutoRouteRecommendationResponseParams struct {
	// <p>Creation result. The ID is the recommendation task ID.</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAIGWLLMAutoRouteRecommendationResponse struct {
	*tchttp.BaseResponse
	Response *CreateAIGWLLMAutoRouteRecommendationResponseParams `json:"Response"`
}

func (r *CreateAIGWLLMAutoRouteRecommendationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAIGWLLMAutoRouteRecommendationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAIGWMAGRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MAG name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>List of model names.</p>
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Model and provider details.</p>
	AllowedModels []*AIGWAllowedModel `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`
}

type CreateAIGWMAGRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MAG name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>List of model names.</p>
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Model and provider details.</p>
	AllowedModels []*AIGWAllowedModel `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`
}

func (r *CreateAIGWMAGRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAIGWMAGRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "ModelNames")
	delete(f, "Description")
	delete(f, "AllowedModels")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAIGWMAGRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAIGWMAGResponseParams struct {
	// <p>Creation result. It contains the success flag and the ID of the created resource.</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAIGWMAGResponse struct {
	*tchttp.BaseResponse
	Response *CreateAIGWMAGResponseParams `json:"Response"`
}

func (r *CreateAIGWMAGResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAIGWMAGResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayAIQuotaRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>Consumer: Consumer</li><li>ConsumerGroup: Consumer group / organization node</li><li>ModelService: Model service</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Quota type.</p><p>Enumeration values:</p><ul><li>RequestCount: number of requests</li><li>TotalToken: total number of tokens</li><li>Cost: cost</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>Quota period.</p><p>Enumeration values:</p><ul><li>Day: day</li><li>Week: week</li><li>Month: month</li><li>Year: year</li></ul>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>Consumer ID. When ResourceType=ConsumerGroup, enter the organization node UUID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Start.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Quota.</p>
	QuotaLimit *uint64 `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>Quota exceeded behavior.</p><p>Enumeration values:</p><ul><li>Reject: rejects requests</li><li>AllowOverage: allows requests to exceed the quota</li></ul>
	ExceedAction *string `json:"ExceedAction,omitnil,omitempty" name:"ExceedAction"`

	// <p>Whether cache is counted.</p>
	CacheHitStat *string `json:"CacheHitStat,omitnil,omitempty" name:"CacheHitStat"`

	// <p>Sub-resource scope of a quota resource at the Consumer granularity.</p><p>Enumeration values:</p><ul><li>All: all sub-resources of a quota resource</li><li>Specified: specified sub-resources of a quota resource</li></ul><p>Required when switching the scope (All/Specified). If not passed, the scope is not switched.</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Quota resource type at the Consumer granularity.</p><p>Enumeration values:</p><ul><li>ModelService: model service</li></ul><p>Default value: ModelService</p>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>List of sub-resource information of the quota resource at the Consumer granularity.</p>
	SubResources []*AIGWQuotaSubItem `json:"SubResources,omitnil,omitempty" name:"SubResources"`

	// <p>Whether to set the overage percentage. This parameter is available only in the AllowOverage scenario for consumers. It must be set to false for Consumer groups.</p>
	SetExceedPercentage *bool `json:"SetExceedPercentage,omitnil,omitempty" name:"SetExceedPercentage"`

	// <p>Overage percentage. This parameter is set only when SetExceedPercentage is enabled for consumers. Value range: 1–100. Consumer groups do not support overage percentage.</p>
	ExceedPercentage *uint64 `json:"ExceedPercentage,omitnil,omitempty" name:"ExceedPercentage"`

	// <p>Monthly carryover switch. Default value: false. It can be set to true only when PeriodUnit is Month, ResourceType is Consumer, SubResourceType is ModelService, and Scope is All.</p>
	QuotaCarryOverEnabled *bool `json:"QuotaCarryOverEnabled,omitnil,omitempty" name:"QuotaCarryOverEnabled"`

	// <p>Maximum carryover quota at the end of the month. This field is required when QuotaCarryOverEnabled=true, and the value must be &gt;0 and ≤ QuotaLimit. This field is ignored when QuotaCarryOverEnabled=false.</p>
	QuotaCarryOverLimit *uint64 `json:"QuotaCarryOverLimit,omitnil,omitempty" name:"QuotaCarryOverLimit"`

	// <p>Required only when ResourceType=User. Each configures an independent quota for each user. Specified configures an independent quota for a specified user. For the same sub-resource type, quota type, and period, enabled rules for specified users take precedence.</p>
	UserScope *string `json:"UserScope,omitnil,omitempty" name:"UserScope"`

	// <p>Required when UserScope=Specified. Omit or pass an empty string when UserScope=Each. After removing leading and trailing ASCII whitespace, the length must be 1–128 bytes. The value is case-sensitive and can contain only letters, digits, and the characters _ - . @.</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

type CreateCloudNativeAPIGatewayAIQuotaRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>Consumer: Consumer</li><li>ConsumerGroup: Consumer group / organization node</li><li>ModelService: Model service</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Quota type.</p><p>Enumeration values:</p><ul><li>RequestCount: number of requests</li><li>TotalToken: total number of tokens</li><li>Cost: cost</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>Quota period.</p><p>Enumeration values:</p><ul><li>Day: day</li><li>Week: week</li><li>Month: month</li><li>Year: year</li></ul>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>Consumer ID. When ResourceType=ConsumerGroup, enter the organization node UUID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Start.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Quota.</p>
	QuotaLimit *uint64 `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>Quota exceeded behavior.</p><p>Enumeration values:</p><ul><li>Reject: rejects requests</li><li>AllowOverage: allows requests to exceed the quota</li></ul>
	ExceedAction *string `json:"ExceedAction,omitnil,omitempty" name:"ExceedAction"`

	// <p>Whether cache is counted.</p>
	CacheHitStat *string `json:"CacheHitStat,omitnil,omitempty" name:"CacheHitStat"`

	// <p>Sub-resource scope of a quota resource at the Consumer granularity.</p><p>Enumeration values:</p><ul><li>All: all sub-resources of a quota resource</li><li>Specified: specified sub-resources of a quota resource</li></ul><p>Required when switching the scope (All/Specified). If not passed, the scope is not switched.</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Quota resource type at the Consumer granularity.</p><p>Enumeration values:</p><ul><li>ModelService: model service</li></ul><p>Default value: ModelService</p>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>List of sub-resource information of the quota resource at the Consumer granularity.</p>
	SubResources []*AIGWQuotaSubItem `json:"SubResources,omitnil,omitempty" name:"SubResources"`

	// <p>Whether to set the overage percentage. This parameter is available only in the AllowOverage scenario for consumers. It must be set to false for Consumer groups.</p>
	SetExceedPercentage *bool `json:"SetExceedPercentage,omitnil,omitempty" name:"SetExceedPercentage"`

	// <p>Overage percentage. This parameter is set only when SetExceedPercentage is enabled for consumers. Value range: 1–100. Consumer groups do not support overage percentage.</p>
	ExceedPercentage *uint64 `json:"ExceedPercentage,omitnil,omitempty" name:"ExceedPercentage"`

	// <p>Monthly carryover switch. Default value: false. It can be set to true only when PeriodUnit is Month, ResourceType is Consumer, SubResourceType is ModelService, and Scope is All.</p>
	QuotaCarryOverEnabled *bool `json:"QuotaCarryOverEnabled,omitnil,omitempty" name:"QuotaCarryOverEnabled"`

	// <p>Maximum carryover quota at the end of the month. This field is required when QuotaCarryOverEnabled=true, and the value must be &gt;0 and ≤ QuotaLimit. This field is ignored when QuotaCarryOverEnabled=false.</p>
	QuotaCarryOverLimit *uint64 `json:"QuotaCarryOverLimit,omitnil,omitempty" name:"QuotaCarryOverLimit"`

	// <p>Required only when ResourceType=User. Each configures an independent quota for each user. Specified configures an independent quota for a specified user. For the same sub-resource type, quota type, and period, enabled rules for specified users take precedence.</p>
	UserScope *string `json:"UserScope,omitnil,omitempty" name:"UserScope"`

	// <p>Required when UserScope=Specified. Omit or pass an empty string when UserScope=Each. After removing leading and trailing ASCII whitespace, the length must be 1–128 bytes. The value is case-sensitive and can contain only letters, digits, and the characters _ - . @.</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

func (r *CreateCloudNativeAPIGatewayAIQuotaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayAIQuotaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "QuotaType")
	delete(f, "PeriodUnit")
	delete(f, "ResourceId")
	delete(f, "Enabled")
	delete(f, "QuotaLimit")
	delete(f, "ExceedAction")
	delete(f, "CacheHitStat")
	delete(f, "Scope")
	delete(f, "SubResourceType")
	delete(f, "SubResources")
	delete(f, "SetExceedPercentage")
	delete(f, "ExceedPercentage")
	delete(f, "QuotaCarryOverEnabled")
	delete(f, "QuotaCarryOverLimit")
	delete(f, "UserScope")
	delete(f, "UserId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayAIQuotaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayAIQuotaResponseParams struct {
	// <p>Creation result.</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayAIQuotaResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayAIQuotaResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayAIQuotaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayAIQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayAIServiceSourceRequestParams struct {
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Source type.</p><p>Enumeration values:</p><ul><li>MCPRegistry: mcp registry</li><li>Database: Database</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>Service source name.</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>Source product: - TSFNacos: TSF Nacos</p>
	SourceProduct *string `json:"SourceProduct,omitnil,omitempty" name:"SourceProduct"`

	// <p>Source details.</p>
	SourceInfo *CNAPIGwAIServiceSourceInfo `json:"SourceInfo,omitnil,omitempty" name:"SourceInfo"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type CreateCloudNativeAPIGatewayAIServiceSourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Source type.</p><p>Enumeration values:</p><ul><li>MCPRegistry: mcp registry</li><li>Database: Database</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>Service source name.</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>Source product: - TSFNacos: TSF Nacos</p>
	SourceProduct *string `json:"SourceProduct,omitnil,omitempty" name:"SourceProduct"`

	// <p>Source details.</p>
	SourceInfo *CNAPIGwAIServiceSourceInfo `json:"SourceInfo,omitnil,omitempty" name:"SourceInfo"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *CreateCloudNativeAPIGatewayAIServiceSourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayAIServiceSourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SourceType")
	delete(f, "SourceName")
	delete(f, "SourceProduct")
	delete(f, "SourceInfo")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayAIServiceSourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayAIServiceSourceResponseParams struct {
	// <p>Creation result.</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayAIServiceSourceResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayAIServiceSourceResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayAIServiceSourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayAIServiceSourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayConsumerGroupRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Consumer group name, up to 60 characters. It must be unique within the same gateway.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Enablement status.</p><p>Enumeration values:</p><ul><li>Enable: Enable</li><li>Disable: Disable</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Consumer group description, up to 200 characters.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Call business source. Valid values: Legacy and CustomOrganization. If omitted or an empty string, Legacy is used. Legacy retains the original behavior. CustomOrganization is used for custom organization structures. This field does not replace authentication, does not change resource ownership, and does not override RequestSource. The source is stored in the request content of the operation record.</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`

	// <p>Used only for CustomOrganization. 1–32 UUIDs of custom parent departments under the current gateway. Multiple parent relationships are fully retained. If omitted, the custom root is used. An empty array is invalid. Synced departments or unowned groups cannot be used. This field is not used for Legacy.</p>
	ParentConsumerGroupIds []*string `json:"ParentConsumerGroupIds,omitnil,omitempty" name:"ParentConsumerGroupIds"`
}

type CreateCloudNativeAPIGatewayConsumerGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Consumer group name, up to 60 characters. It must be unique within the same gateway.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Enablement status.</p><p>Enumeration values:</p><ul><li>Enable: Enable</li><li>Disable: Disable</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Consumer group description, up to 200 characters.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Call business source. Valid values: Legacy and CustomOrganization. If omitted or an empty string, Legacy is used. Legacy retains the original behavior. CustomOrganization is used for custom organization structures. This field does not replace authentication, does not change resource ownership, and does not override RequestSource. The source is stored in the request content of the operation record.</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`

	// <p>Used only for CustomOrganization. 1–32 UUIDs of custom parent departments under the current gateway. Multiple parent relationships are fully retained. If omitted, the custom root is used. An empty array is invalid. Synced departments or unowned groups cannot be used. This field is not used for Legacy.</p>
	ParentConsumerGroupIds []*string `json:"ParentConsumerGroupIds,omitnil,omitempty" name:"ParentConsumerGroupIds"`
}

func (r *CreateCloudNativeAPIGatewayConsumerGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayConsumerGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "Status")
	delete(f, "Description")
	delete(f, "OperationSource")
	delete(f, "ParentConsumerGroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayConsumerGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayConsumerGroupResponseParams struct {
	// <p>Creation result. It contains the success flag and the ID of the created resource.</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayConsumerGroupResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayConsumerGroupResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayConsumerGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayConsumerGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayConsumerRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Consumer name, up to 60 characters. It must be unique within the same gateway.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Priority.</p><p>Enumeration values:</p><ul><li>High: High priority</li><li>Medium: Medium priority</li><li>Low: Low priority</li></ul>
	Priority *string `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>Consumer description, up to 200 characters.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Call business source. Valid values: Legacy and CustomOrganization. If omitted or an empty string, Legacy is used. Legacy retains the original behavior. CustomOrganization is used for custom organization structures. This field does not replace authentication, does not change resource ownership, and does not override RequestSource. The source is stored in the request content of the operation record.</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`

	// <p>Only CustomOrganization uses Active or Disabled. The default value is Active. Legacy does not add status behavior.</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Key association method. Select one of the three enumeration values. If not specified, the legacy logic is used (equivalent to None or Existing, depending on whether SecretKeyId is specified).</p><p>Valid values:</p><ul><li>Existing: Select an existing key</li><li>AutoGenerate: Automatically generate and associate a key</li><li>None: Do not associate a key for now</li></ul><p>Default value: None</p>
	SecretBindType *string `json:"SecretBindType,omitnil,omitempty" name:"SecretBindType"`

	// <p>Parameter body for automatically generating a key. Required only when SecretBindType=&quot;AutoGenerate&quot;. Do not include it in other branches, otherwise InvalidParameterValue.CreateError is returned.</p>
	AutoSecretKey *AutoSecretKey `json:"AutoSecretKey,omitnil,omitempty" name:"AutoSecretKey"`
}

type CreateCloudNativeAPIGatewayConsumerRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Consumer name, up to 60 characters. It must be unique within the same gateway.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Priority.</p><p>Enumeration values:</p><ul><li>High: High priority</li><li>Medium: Medium priority</li><li>Low: Low priority</li></ul>
	Priority *string `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>Consumer description, up to 200 characters.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Call business source. Valid values: Legacy and CustomOrganization. If omitted or an empty string, Legacy is used. Legacy retains the original behavior. CustomOrganization is used for custom organization structures. This field does not replace authentication, does not change resource ownership, and does not override RequestSource. The source is stored in the request content of the operation record.</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`

	// <p>Only CustomOrganization uses Active or Disabled. The default value is Active. Legacy does not add status behavior.</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Key association method. Select one of the three enumeration values. If not specified, the legacy logic is used (equivalent to None or Existing, depending on whether SecretKeyId is specified).</p><p>Valid values:</p><ul><li>Existing: Select an existing key</li><li>AutoGenerate: Automatically generate and associate a key</li><li>None: Do not associate a key for now</li></ul><p>Default value: None</p>
	SecretBindType *string `json:"SecretBindType,omitnil,omitempty" name:"SecretBindType"`

	// <p>Parameter body for automatically generating a key. Required only when SecretBindType=&quot;AutoGenerate&quot;. Do not include it in other branches, otherwise InvalidParameterValue.CreateError is returned.</p>
	AutoSecretKey *AutoSecretKey `json:"AutoSecretKey,omitnil,omitempty" name:"AutoSecretKey"`
}

func (r *CreateCloudNativeAPIGatewayConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "Priority")
	delete(f, "Description")
	delete(f, "OperationSource")
	delete(f, "Status")
	delete(f, "SecretBindType")
	delete(f, "AutoSecretKey")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayConsumerResponseParams struct {
	// <p>Creation result. It contains the success flag and the ID of the created resource.</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayConsumerResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayConsumerResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayLLMModelAPIRequestParams struct {
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Model API name, containing up to 60 characters. It must be unique within the same gateway.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Business scenario.</p><p>Valid values:</p><ul><li>Chat: Chat</li><li>Image: Image (requires gateway version 3.9.3 or later)</li></ul>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>Request protocol (lowercase). Currently, only the following is supported:</p><ul><li>openai</li></ul>
	RequestProtocol *string `json:"RequestProtocol,omitnil,omitempty" name:"RequestProtocol"`

	// <p>List of associated ModelService IDs, 1 to 10 items.</p><p>Note: The field name is recommended to be changed to ModelServiceIds, and is currently retained for compatibility.</p>
	ListModelServiceId []*string `json:"ListModelServiceId,omitnil,omitempty" name:"ListModelServiceId"`

	// <p>Route list, containing at least 1 route. Each route includes Kong route attributes such as Methods, Paths, and Hosts.</p>
	RouteList []*DefaultKongRoute `json:"RouteList,omitnil,omitempty" name:"RouteList"`

	// <p>Unified prefix path (optional). For example, /v1/openai.</p>
	BasePath *string `json:"BasePath,omitnil,omitempty" name:"BasePath"`

	// <p>Model API description, containing up to 200 characters.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// Multi-model service routing policy. AUTO intelligent compression is controlled by AutoRouteConfig.CompressionEnabled. Route modification is a full replacement, and if this switch is not passed, intelligent compression is considered disabled.
	ModelServiceRoute *CloudNativeAPIGatewayLLMModelServiceRoute `json:"ModelServiceRoute,omitnil,omitempty" name:"ModelServiceRoute"`

	// <p>Header route matching rule. Currently, only Operator=exact is supported.</p>
	MatchHeaders []*AIGWKVMatch `json:"MatchHeaders,omitnil,omitempty" name:"MatchHeaders"`

	// <p>Whether to enable cross-service Fallback. If enabled, CrossServiceFallbackConfig is required.</p>
	EnableCrossServiceFallback *bool `json:"EnableCrossServiceFallback,omitnil,omitempty" name:"EnableCrossServiceFallback"`

	// <p>Cross-service Fallback configuration. Required when EnableCrossServiceFallback=true.</p>
	CrossServiceFallbackConfig *AIGWCrossServiceFallbackConfig `json:"CrossServiceFallbackConfig,omitnil,omitempty" name:"CrossServiceFallbackConfig"`

	// <p>Tag filtering policy. Requires gateway version 3.9.4 or later.</p>
	TagFilter *AIGWTagFilter `json:"TagFilter,omitnil,omitempty" name:"TagFilter"`

	// <p>Log output configuration (request/response payloads are written to LLM Log). Requires gateway version 3.9.4 or later.</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>Advanced configuration for the maximum document count in the Rerank scenario.</p>
	MaxDocumentsConfig *AIGWRerankMaxDocumentsConfig `json:"MaxDocumentsConfig,omitnil,omitempty" name:"MaxDocumentsConfig"`

	// Sensitive information routing configuration. PolicyIds can select up to 10 unique content security policies that are enabled and whose effective scope covers this model API.
	SensitiveWordRoute *AIGWSensitiveWordRoute `json:"SensitiveWordRoute,omitnil,omitempty" name:"SensitiveWordRoute"`

	// <p>Request priority scheduling configuration.</p>
	PriorityScheduleConfig *AIGWPriorityScheduleConfig `json:"PriorityScheduleConfig,omitnil,omitempty" name:"PriorityScheduleConfig"`

	// <p>Entry routing configuration for selecting a model API based on the top-level model field in the request body. Passing an object enables this feature, and ModelNames must be a non-empty list. If not passed, this feature is disabled. It is used only for supported POST routes in the Chat scenario: /v1/chat/completions and /v1/responses of the openai protocol, or /v1/messages of the anthropic protocol. For public cloud, gateway version 3.9.8 or later is required. For TCS, version 3.9.6 or later is required.</p>
	ModelNameRoute *AIGWModelNameRoute `json:"ModelNameRoute,omitnil,omitempty" name:"ModelNameRoute"`

	// <p>Top-level standard model name of a single-model API. It can be set only when ListModelServiceId contains one model service and ModelServiceRoute is not configured. In multi-model scenarios, configure it in the corresponding route or fallback entry. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

type CreateCloudNativeAPIGatewayLLMModelAPIRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Model API name, containing up to 60 characters. It must be unique within the same gateway.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Business scenario.</p><p>Valid values:</p><ul><li>Chat: Chat</li><li>Image: Image (requires gateway version 3.9.3 or later)</li></ul>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>Request protocol (lowercase). Currently, only the following is supported:</p><ul><li>openai</li></ul>
	RequestProtocol *string `json:"RequestProtocol,omitnil,omitempty" name:"RequestProtocol"`

	// <p>List of associated ModelService IDs, 1 to 10 items.</p><p>Note: The field name is recommended to be changed to ModelServiceIds, and is currently retained for compatibility.</p>
	ListModelServiceId []*string `json:"ListModelServiceId,omitnil,omitempty" name:"ListModelServiceId"`

	// <p>Route list, containing at least 1 route. Each route includes Kong route attributes such as Methods, Paths, and Hosts.</p>
	RouteList []*DefaultKongRoute `json:"RouteList,omitnil,omitempty" name:"RouteList"`

	// <p>Unified prefix path (optional). For example, /v1/openai.</p>
	BasePath *string `json:"BasePath,omitnil,omitempty" name:"BasePath"`

	// <p>Model API description, containing up to 200 characters.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// Multi-model service routing policy. AUTO intelligent compression is controlled by AutoRouteConfig.CompressionEnabled. Route modification is a full replacement, and if this switch is not passed, intelligent compression is considered disabled.
	ModelServiceRoute *CloudNativeAPIGatewayLLMModelServiceRoute `json:"ModelServiceRoute,omitnil,omitempty" name:"ModelServiceRoute"`

	// <p>Header route matching rule. Currently, only Operator=exact is supported.</p>
	MatchHeaders []*AIGWKVMatch `json:"MatchHeaders,omitnil,omitempty" name:"MatchHeaders"`

	// <p>Whether to enable cross-service Fallback. If enabled, CrossServiceFallbackConfig is required.</p>
	EnableCrossServiceFallback *bool `json:"EnableCrossServiceFallback,omitnil,omitempty" name:"EnableCrossServiceFallback"`

	// <p>Cross-service Fallback configuration. Required when EnableCrossServiceFallback=true.</p>
	CrossServiceFallbackConfig *AIGWCrossServiceFallbackConfig `json:"CrossServiceFallbackConfig,omitnil,omitempty" name:"CrossServiceFallbackConfig"`

	// <p>Tag filtering policy. Requires gateway version 3.9.4 or later.</p>
	TagFilter *AIGWTagFilter `json:"TagFilter,omitnil,omitempty" name:"TagFilter"`

	// <p>Log output configuration (request/response payloads are written to LLM Log). Requires gateway version 3.9.4 or later.</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>Advanced configuration for the maximum document count in the Rerank scenario.</p>
	MaxDocumentsConfig *AIGWRerankMaxDocumentsConfig `json:"MaxDocumentsConfig,omitnil,omitempty" name:"MaxDocumentsConfig"`

	// Sensitive information routing configuration. PolicyIds can select up to 10 unique content security policies that are enabled and whose effective scope covers this model API.
	SensitiveWordRoute *AIGWSensitiveWordRoute `json:"SensitiveWordRoute,omitnil,omitempty" name:"SensitiveWordRoute"`

	// <p>Request priority scheduling configuration.</p>
	PriorityScheduleConfig *AIGWPriorityScheduleConfig `json:"PriorityScheduleConfig,omitnil,omitempty" name:"PriorityScheduleConfig"`

	// <p>Entry routing configuration for selecting a model API based on the top-level model field in the request body. Passing an object enables this feature, and ModelNames must be a non-empty list. If not passed, this feature is disabled. It is used only for supported POST routes in the Chat scenario: /v1/chat/completions and /v1/responses of the openai protocol, or /v1/messages of the anthropic protocol. For public cloud, gateway version 3.9.8 or later is required. For TCS, version 3.9.6 or later is required.</p>
	ModelNameRoute *AIGWModelNameRoute `json:"ModelNameRoute,omitnil,omitempty" name:"ModelNameRoute"`

	// <p>Top-level standard model name of a single-model API. It can be set only when ListModelServiceId contains one model service and ModelServiceRoute is not configured. In multi-model scenarios, configure it in the corresponding route or fallback entry. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

func (r *CreateCloudNativeAPIGatewayLLMModelAPIRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayLLMModelAPIRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "SceneType")
	delete(f, "RequestProtocol")
	delete(f, "ListModelServiceId")
	delete(f, "RouteList")
	delete(f, "BasePath")
	delete(f, "Description")
	delete(f, "ModelServiceRoute")
	delete(f, "MatchHeaders")
	delete(f, "EnableCrossServiceFallback")
	delete(f, "CrossServiceFallbackConfig")
	delete(f, "TagFilter")
	delete(f, "LogConfig")
	delete(f, "MaxDocumentsConfig")
	delete(f, "SensitiveWordRoute")
	delete(f, "PriorityScheduleConfig")
	delete(f, "ModelNameRoute")
	delete(f, "StandardModelName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayLLMModelAPIRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayLLMModelAPIResponseParams struct {
	// <p>Whether it is successful.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>ModelAPI ID, which is a globally unique identifier.</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayLLMModelAPIResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayLLMModelAPIResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayLLMModelAPIResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayLLMModelAPIResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayLLMModelPriceRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Type of the model provider.</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Model name.</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>Supported unit price types include Fixed, Tiered, and TimeBased. Multimodal pricing supports only Fixed.</p>
	PriceType *string `json:"PriceType,omitnil,omitempty" name:"PriceType"`

	// <p>Supported pricing units include Per1KTokens, Per1MTokens, PerSecond, PerMinute, Per1KCharacters, Per10KCharacters, PerImage, PerRequest, and PerCredit. All billable items in the new format share one unit from the PriceUnits catalog.</p>
	PriceUnit *string `json:"PriceUnit,omitnil,omitempty" name:"PriceUnit"`

	// <p>Currency type of the model unit price.</p><p>Valid values:</p><ul><li>CNY: Chinese Yuan</li></ul><p>Currently, only CNY is supported.</p>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// <p>Custom provider name.</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>Custom provider ID. Only IDs with the provider- prefix are bound. If this parameter is not passed or is an empty string, no binding is performed. Other values are ignored and are neither stored nor delivered.</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>Model input unit price.</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>Model output unit price.</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`

	// <p>Cache hit model input unit price.</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`

	// <p>Model tiered price.</p>
	Tiers []*AIGWLLMModelPriceTier `json:"Tiers,omitnil,omitempty" name:"Tiers"`

	// <p>Time-based pricing configuration.</p>
	TimePeriods []*AIGWModelPriceTimePeriodItem `json:"TimePeriods,omitnil,omitempty" name:"TimePeriods"`

	// <p>Default unit price when time-based billing does not hit any time period.</p>
	DefaultPrice *AIGWModelPriceDefaultPrice `json:"DefaultPrice,omitnil,omitempty" name:"DefaultPrice"`

	// <p>Additional parameters.</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>Model scenarios support Chat, Embedding, Rerank, Video, ASR, TTS, and Image. For multimodal creation, use the scenarios returned by the directory.</p>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>Stable ID returned by the catalog API. The new ID is a 32-bit UUID without hyphens and is compatible with historical IDs, with a maximum length of 64 characters. Required for multimodal creation.</p>
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// <p>Catalog version being enabled. Required for multimodal creation.</p>
	CatalogVersion *uint64 `json:"CatalogVersion,omitnil,omitempty" name:"CatalogVersion"`

	// <p>For multimodal creation, enter 1 to 256 catalog billable items and unit prices, with a maximum of 65535 bytes after serialization.</p>
	PriceItems []*AIGWLLMModelPriceBillingItem `json:"PriceItems,omitnil,omitempty" name:"PriceItems"`
}

type CreateCloudNativeAPIGatewayLLMModelPriceRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Type of the model provider.</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Model name.</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>Supported unit price types include Fixed, Tiered, and TimeBased. Multimodal pricing supports only Fixed.</p>
	PriceType *string `json:"PriceType,omitnil,omitempty" name:"PriceType"`

	// <p>Supported pricing units include Per1KTokens, Per1MTokens, PerSecond, PerMinute, Per1KCharacters, Per10KCharacters, PerImage, PerRequest, and PerCredit. All billable items in the new format share one unit from the PriceUnits catalog.</p>
	PriceUnit *string `json:"PriceUnit,omitnil,omitempty" name:"PriceUnit"`

	// <p>Currency type of the model unit price.</p><p>Valid values:</p><ul><li>CNY: Chinese Yuan</li></ul><p>Currently, only CNY is supported.</p>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// <p>Custom provider name.</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>Custom provider ID. Only IDs with the provider- prefix are bound. If this parameter is not passed or is an empty string, no binding is performed. Other values are ignored and are neither stored nor delivered.</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>Model input unit price.</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>Model output unit price.</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`

	// <p>Cache hit model input unit price.</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`

	// <p>Model tiered price.</p>
	Tiers []*AIGWLLMModelPriceTier `json:"Tiers,omitnil,omitempty" name:"Tiers"`

	// <p>Time-based pricing configuration.</p>
	TimePeriods []*AIGWModelPriceTimePeriodItem `json:"TimePeriods,omitnil,omitempty" name:"TimePeriods"`

	// <p>Default unit price when time-based billing does not hit any time period.</p>
	DefaultPrice *AIGWModelPriceDefaultPrice `json:"DefaultPrice,omitnil,omitempty" name:"DefaultPrice"`

	// <p>Additional parameters.</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>Model scenarios support Chat, Embedding, Rerank, Video, ASR, TTS, and Image. For multimodal creation, use the scenarios returned by the directory.</p>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>Stable ID returned by the catalog API. The new ID is a 32-bit UUID without hyphens and is compatible with historical IDs, with a maximum length of 64 characters. Required for multimodal creation.</p>
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// <p>Catalog version being enabled. Required for multimodal creation.</p>
	CatalogVersion *uint64 `json:"CatalogVersion,omitnil,omitempty" name:"CatalogVersion"`

	// <p>For multimodal creation, enter 1 to 256 catalog billable items and unit prices, with a maximum of 65535 bytes after serialization.</p>
	PriceItems []*AIGWLLMModelPriceBillingItem `json:"PriceItems,omitnil,omitempty" name:"PriceItems"`
}

func (r *CreateCloudNativeAPIGatewayLLMModelPriceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayLLMModelPriceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Provider")
	delete(f, "ModelName")
	delete(f, "PriceType")
	delete(f, "PriceUnit")
	delete(f, "Currency")
	delete(f, "CustomProviderName")
	delete(f, "CustomProviderId")
	delete(f, "InputPrice")
	delete(f, "OutputPrice")
	delete(f, "CachedInputPrice")
	delete(f, "Tiers")
	delete(f, "TimePeriods")
	delete(f, "DefaultPrice")
	delete(f, "ExtParams")
	delete(f, "SceneType")
	delete(f, "CatalogId")
	delete(f, "CatalogVersion")
	delete(f, "PriceItems")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayLLMModelPriceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayLLMModelPriceResponseParams struct {
	// <p>Result of creating the model unit price configuration.</p>
	Result *AIGWLLMModelPriceCreationResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayLLMModelPriceResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayLLMModelPriceResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayLLMModelPriceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayLLMModelPriceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayLLMModelServiceRequestParams struct {
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Service name, containing up to 60 characters, including Chinese characters, uppercase and lowercase English letters, digits, and separators ("-" and "_"). It cannot start with a digit or separator, or end with a separator.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Service type. Currently, only LLMService is supported. Enumeration values: LLMService: Large language model service.</p>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>Specifies the model provider to be selected. Options: OpenAI, Anthropic, Azure OpenAI, and so on.</p>
	ModelProvider *string `json:"ModelProvider,omitnil,omitempty" name:"ModelProvider"`

	// <p>API protocol standard, which varies dynamically by vendor: OpenAI -> OpenAI/v1, Anthropic -> Anthropic/v1, and so on.</p>
	ModelProtocol *string `json:"ModelProtocol,omitnil,omitempty" name:"ModelProtocol"`

	// <p>Model selection method. Options: Specify (specified model), and PassThrough (pass-through request model).</p>
	ModelSelector *string `json:"ModelSelector,omitnil,omitempty" name:"ModelSelector"`

	// <p>Authentication token issued by the LLM vendor.</p>
	SecretKeyIds []*string `json:"SecretKeyIds,omitnil,omitempty" name:"SecretKeyIds"`

	// <p>Default model. This parameter is required when the model selection method is `Specify`.</p>
	DefaultModel *string `json:"DefaultModel,omitnil,omitempty" name:"DefaultModel"`

	// <p>Whether to enable model downgrade. It is required when the model selection method is Specify.</p>
	EnableModelFallback *bool `json:"EnableModelFallback,omitnil,omitempty" name:"EnableModelFallback"`

	// <p>Fallback model rule that can be configured. This field is required when EnableSpecifyModelFallbackxa0 is set to true.</p>
	ModelFallbackRule *CloudNativeAPIGatewayLLMModelFallbackRule `json:"ModelFallbackRule,omitnil,omitempty" name:"ModelFallbackRule"`

	// <p>Whether to enable model parameter validation and validate the model parameter passed by the client. This field is required when the model selection mode is PassThrough.</p>
	EnableModelParamCheck *bool `json:"EnableModelParamCheck,omitnil,omitempty" name:"EnableModelParamCheck"`

	// <p>Model validation information. It is required when EnableModelParamCheckxa0 is set to true.</p>
	ModelParamCheckRule *CloudNativeAPIGatewayLLMModelParamCheckInfo `json:"ModelParamCheckRule,omitnil,omitempty" name:"ModelParamCheckRule"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Custom url of the service provider.</p>
	UpstreamURL *string `json:"UpstreamURL,omitnil,omitempty" name:"UpstreamURL"`

	// <p>Connection timeout period. Value range: [1, 3600000]. Unit: Milliseconds. Default value: 10000.</p>
	ConnectTimeout *int64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>Write timeout period. Value range: [1, 3600000]. Unit: Milliseconds. Default value: 60000.</p>
	WriteTimeout *int64 `json:"WriteTimeout,omitnil,omitempty" name:"WriteTimeout"`

	// <p>Read timeout period. Value range: [1, 3600000]. Unit: Milliseconds. Default value: 60000.</p>
	ReadTimeout *int64 `json:"ReadTimeout,omitnil,omitempty" name:"ReadTimeout"`

	// <p>Number of retries. Value range: [0, 5]. Unit: count. Default value: 0.</p>
	Retries *int64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// <p>Path concatenation mode. Valid values: FixedPath: fixed address; AutoConcat: automatic concatenation.</p>
	UpstreamUrlMode *string `json:"UpstreamUrlMode,omitnil,omitempty" name:"UpstreamUrlMode"`

	// <p>sni</p>
	SNI *string `json:"SNI,omitnil,omitempty" name:"SNI"`

	// <p>Model service-level quota limit (RPM/TPM). Requires gateway version 3.9.4 or later.</p>
	QuotaLimit *AIGWLLMQuotaLimit `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>Tag.</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>Parameter rewrite rule.</p>
	ModelRewriteRules []*AIGWModelRewriteRule `json:"ModelRewriteRules,omitnil,omitempty" name:"ModelRewriteRules"`

	// <p>Custom model provider name.</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>Custom model provider ID.</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>External service source ID.</p>
	ExternalInstanceId *string `json:"ExternalInstanceId,omitnil,omitempty" name:"ExternalInstanceId"`

	// <p>Other parameters.</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>Key rotation switch.</p>
	KeyRotationEnabled *bool `json:"KeyRotationEnabled,omitnil,omitempty" name:"KeyRotationEnabled"`

	// <p>Key rotation period. Unit: Days.</p>
	KeyRotationPeriodDays *uint64 `json:"KeyRotationPeriodDays,omitnil,omitempty" name:"KeyRotationPeriodDays"`

	// <p>Source service ID.</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>Namespace.</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>Service name.</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>Protocol type, such as OpenAI and Custom.</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>CLB configuration.</p>
	LoadBalanceConfig *AIGWLoadBalanceConfig `json:"LoadBalanceConfig,omitnil,omitempty" name:"LoadBalanceConfig"`

	// <p>Intelligent CLB configuration.</p>
	SmartBalance *AIGWSmartBalanceConfig `json:"SmartBalance,omitnil,omitempty" name:"SmartBalance"`

	// <p>Content length limit configuration.</p>
	LengthLimitConfig *AIGWLengthLimitConfig `json:"LengthLimitConfig,omitnil,omitempty" name:"LengthLimitConfig"`
}

type CreateCloudNativeAPIGatewayLLMModelServiceRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Service name, containing up to 60 characters, including Chinese characters, uppercase and lowercase English letters, digits, and separators ("-" and "_"). It cannot start with a digit or separator, or end with a separator.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Service type. Currently, only LLMService is supported. Enumeration values: LLMService: Large language model service.</p>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>Specifies the model provider to be selected. Options: OpenAI, Anthropic, Azure OpenAI, and so on.</p>
	ModelProvider *string `json:"ModelProvider,omitnil,omitempty" name:"ModelProvider"`

	// <p>API protocol standard, which varies dynamically by vendor: OpenAI -> OpenAI/v1, Anthropic -> Anthropic/v1, and so on.</p>
	ModelProtocol *string `json:"ModelProtocol,omitnil,omitempty" name:"ModelProtocol"`

	// <p>Model selection method. Options: Specify (specified model), and PassThrough (pass-through request model).</p>
	ModelSelector *string `json:"ModelSelector,omitnil,omitempty" name:"ModelSelector"`

	// <p>Authentication token issued by the LLM vendor.</p>
	SecretKeyIds []*string `json:"SecretKeyIds,omitnil,omitempty" name:"SecretKeyIds"`

	// <p>Default model. This parameter is required when the model selection method is `Specify`.</p>
	DefaultModel *string `json:"DefaultModel,omitnil,omitempty" name:"DefaultModel"`

	// <p>Whether to enable model downgrade. It is required when the model selection method is Specify.</p>
	EnableModelFallback *bool `json:"EnableModelFallback,omitnil,omitempty" name:"EnableModelFallback"`

	// <p>Fallback model rule that can be configured. This field is required when EnableSpecifyModelFallbackxa0 is set to true.</p>
	ModelFallbackRule *CloudNativeAPIGatewayLLMModelFallbackRule `json:"ModelFallbackRule,omitnil,omitempty" name:"ModelFallbackRule"`

	// <p>Whether to enable model parameter validation and validate the model parameter passed by the client. This field is required when the model selection mode is PassThrough.</p>
	EnableModelParamCheck *bool `json:"EnableModelParamCheck,omitnil,omitempty" name:"EnableModelParamCheck"`

	// <p>Model validation information. It is required when EnableModelParamCheckxa0 is set to true.</p>
	ModelParamCheckRule *CloudNativeAPIGatewayLLMModelParamCheckInfo `json:"ModelParamCheckRule,omitnil,omitempty" name:"ModelParamCheckRule"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Custom url of the service provider.</p>
	UpstreamURL *string `json:"UpstreamURL,omitnil,omitempty" name:"UpstreamURL"`

	// <p>Connection timeout period. Value range: [1, 3600000]. Unit: Milliseconds. Default value: 10000.</p>
	ConnectTimeout *int64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>Write timeout period. Value range: [1, 3600000]. Unit: Milliseconds. Default value: 60000.</p>
	WriteTimeout *int64 `json:"WriteTimeout,omitnil,omitempty" name:"WriteTimeout"`

	// <p>Read timeout period. Value range: [1, 3600000]. Unit: Milliseconds. Default value: 60000.</p>
	ReadTimeout *int64 `json:"ReadTimeout,omitnil,omitempty" name:"ReadTimeout"`

	// <p>Number of retries. Value range: [0, 5]. Unit: count. Default value: 0.</p>
	Retries *int64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// <p>Path concatenation mode. Valid values: FixedPath: fixed address; AutoConcat: automatic concatenation.</p>
	UpstreamUrlMode *string `json:"UpstreamUrlMode,omitnil,omitempty" name:"UpstreamUrlMode"`

	// <p>sni</p>
	SNI *string `json:"SNI,omitnil,omitempty" name:"SNI"`

	// <p>Model service-level quota limit (RPM/TPM). Requires gateway version 3.9.4 or later.</p>
	QuotaLimit *AIGWLLMQuotaLimit `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>Tag.</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>Parameter rewrite rule.</p>
	ModelRewriteRules []*AIGWModelRewriteRule `json:"ModelRewriteRules,omitnil,omitempty" name:"ModelRewriteRules"`

	// <p>Custom model provider name.</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>Custom model provider ID.</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>External service source ID.</p>
	ExternalInstanceId *string `json:"ExternalInstanceId,omitnil,omitempty" name:"ExternalInstanceId"`

	// <p>Other parameters.</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>Key rotation switch.</p>
	KeyRotationEnabled *bool `json:"KeyRotationEnabled,omitnil,omitempty" name:"KeyRotationEnabled"`

	// <p>Key rotation period. Unit: Days.</p>
	KeyRotationPeriodDays *uint64 `json:"KeyRotationPeriodDays,omitnil,omitempty" name:"KeyRotationPeriodDays"`

	// <p>Source service ID.</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>Namespace.</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>Service name.</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>Protocol type, such as OpenAI and Custom.</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>CLB configuration.</p>
	LoadBalanceConfig *AIGWLoadBalanceConfig `json:"LoadBalanceConfig,omitnil,omitempty" name:"LoadBalanceConfig"`

	// <p>Intelligent CLB configuration.</p>
	SmartBalance *AIGWSmartBalanceConfig `json:"SmartBalance,omitnil,omitempty" name:"SmartBalance"`

	// <p>Content length limit configuration.</p>
	LengthLimitConfig *AIGWLengthLimitConfig `json:"LengthLimitConfig,omitnil,omitempty" name:"LengthLimitConfig"`
}

func (r *CreateCloudNativeAPIGatewayLLMModelServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayLLMModelServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "ServiceType")
	delete(f, "ModelProvider")
	delete(f, "ModelProtocol")
	delete(f, "ModelSelector")
	delete(f, "SecretKeyIds")
	delete(f, "DefaultModel")
	delete(f, "EnableModelFallback")
	delete(f, "ModelFallbackRule")
	delete(f, "EnableModelParamCheck")
	delete(f, "ModelParamCheckRule")
	delete(f, "Description")
	delete(f, "UpstreamURL")
	delete(f, "ConnectTimeout")
	delete(f, "WriteTimeout")
	delete(f, "ReadTimeout")
	delete(f, "Retries")
	delete(f, "UpstreamUrlMode")
	delete(f, "SNI")
	delete(f, "QuotaLimit")
	delete(f, "Tags")
	delete(f, "ModelRewriteRules")
	delete(f, "CustomProviderName")
	delete(f, "CustomProviderId")
	delete(f, "ExternalInstanceId")
	delete(f, "ExtParams")
	delete(f, "KeyRotationEnabled")
	delete(f, "KeyRotationPeriodDays")
	delete(f, "SourceId")
	delete(f, "Namespace")
	delete(f, "ServiceName")
	delete(f, "Protocol")
	delete(f, "LoadBalanceConfig")
	delete(f, "SmartBalance")
	delete(f, "LengthLimitConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayLLMModelServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayLLMModelServiceResponseParams struct {
	// <p>Whether it is successful.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>ModelService ID, which is a globally unique identifier.</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayLLMModelServiceResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayLLMModelServiceResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayLLMModelServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayLLMModelServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayMCPRouteRequestParams struct {
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Header matching rule.</p>
	HeaderMatch []*AIGWHeaderRule `json:"HeaderMatch,omitnil,omitempty" name:"HeaderMatch"`

	// <p>http method</p>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>Route name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Path.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>Path matching rule.</p><p>Enumeration values:</p><ul><li>Exact</li><li>Prefix</li><li>Regex</li></ul>
	PathMatchType *string `json:"PathMatchType,omitnil,omitempty" name:"PathMatchType"`

	// <p>route priority.</p>
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

type CreateCloudNativeAPIGatewayMCPRouteRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Header matching rule.</p>
	HeaderMatch []*AIGWHeaderRule `json:"HeaderMatch,omitnil,omitempty" name:"HeaderMatch"`

	// <p>http method</p>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>Route name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Path.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>Path matching rule.</p><p>Enumeration values:</p><ul><li>Exact</li><li>Prefix</li><li>Regex</li></ul>
	PathMatchType *string `json:"PathMatchType,omitnil,omitempty" name:"PathMatchType"`

	// <p>route priority.</p>
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

func (r *CreateCloudNativeAPIGatewayMCPRouteRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayMCPRouteRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "Description")
	delete(f, "HeaderMatch")
	delete(f, "Methods")
	delete(f, "Name")
	delete(f, "Path")
	delete(f, "PathMatchType")
	delete(f, "Priority")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayMCPRouteRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayMCPRouteResponseParams struct {
	// <p>Operation result.</p>
	Result *AIGWCreateMCPRouteResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayMCPRouteResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayMCPRouteResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayMCPRouteResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayMCPRouteResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayMCPServerRequestParams struct {
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Display name.</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>MCP service type.</p><p>Enumeration values:</p><ul><li>MCP: MCP</li><li>Rest2MCP: Rest2MCP</li><li>Database: Database</li></ul>
	ServerType *string `json:"ServerType,omitnil,omitempty" name:"ServerType"`

	// <p>Transport protocol: StreamableHttp or SSE.</p><p>Enumeration values:</p><ul><li>StreamableHttp: Streamable HTTP</li><li>SSE: Server-Sent Events</li></ul>
	Transport *string `json:"Transport,omitnil,omitempty" name:"Transport"`

	// <p>Backend type.</p><p>Enumeration values:</p><ul><li>MCPRegistry: MCP registry</li><li>Registry: Common registry</li><li>HostIP: Domain name or ip</li><li>VirtualMCPServer: Virtual MCP server</li><li>DNS: Private domain name</li><li>Kubernetes: Kubernetes service</li><li>Database: Database</li></ul>
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// <p>Registry source information.</p>
	UpstreamInfo *AIGWMCPUpstreamInfo `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// <p>Session configuration.</p>
	SessionConfig *AIGWMCPSessionConfig `json:"SessionConfig,omitnil,omitempty" name:"SessionConfig"`

	// <p>Timeout period, in milliseconds. Maximum value: 60000.</p>
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// <p>Number of retries. Maximum value: 3.</p>
	RetryCount *uint64 `json:"RetryCount,omitnil,omitempty" name:"RetryCount"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Whether to enable health check.</p>
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// <p>Health check configuration.</p>
	HealthCheck *AIGWHealthCheckSetting `json:"HealthCheck,omitnil,omitempty" name:"HealthCheck"`

	// <p>Whether to enable the feature of retaining the original Host.</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>Log collection configuration.</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>Service-level parameter rewriting rule.</p>
	ParamRewriteConfig *AIGWMCPServerParamRewriteConfig `json:"ParamRewriteConfig,omitnil,omitempty" name:"ParamRewriteConfig"`

	// <p>Response format of the Rest2MCP service.</p><p>Enumeration values:</p><ul><li>text/event-stream: Streaming transmission</li><li>application/json: json format</li></ul>
	ResponseContentType *string `json:"ResponseContentType,omitnil,omitempty" name:"ResponseContentType"`

	// <p>Database mapping configuration.</p>
	MappingConfig *AIGWDBMappingConfig `json:"MappingConfig,omitnil,omitempty" name:"MappingConfig"`
}

type CreateCloudNativeAPIGatewayMCPServerRequest struct {
	*tchttp.BaseRequest
	
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Display name.</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>MCP service type.</p><p>Enumeration values:</p><ul><li>MCP: MCP</li><li>Rest2MCP: Rest2MCP</li><li>Database: Database</li></ul>
	ServerType *string `json:"ServerType,omitnil,omitempty" name:"ServerType"`

	// <p>Transport protocol: StreamableHttp or SSE.</p><p>Enumeration values:</p><ul><li>StreamableHttp: Streamable HTTP</li><li>SSE: Server-Sent Events</li></ul>
	Transport *string `json:"Transport,omitnil,omitempty" name:"Transport"`

	// <p>Backend type.</p><p>Enumeration values:</p><ul><li>MCPRegistry: MCP registry</li><li>Registry: Common registry</li><li>HostIP: Domain name or ip</li><li>VirtualMCPServer: Virtual MCP server</li><li>DNS: Private domain name</li><li>Kubernetes: Kubernetes service</li><li>Database: Database</li></ul>
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// <p>Registry source information.</p>
	UpstreamInfo *AIGWMCPUpstreamInfo `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// <p>Session configuration.</p>
	SessionConfig *AIGWMCPSessionConfig `json:"SessionConfig,omitnil,omitempty" name:"SessionConfig"`

	// <p>Timeout period, in milliseconds. Maximum value: 60000.</p>
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// <p>Number of retries. Maximum value: 3.</p>
	RetryCount *uint64 `json:"RetryCount,omitnil,omitempty" name:"RetryCount"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Whether to enable health check.</p>
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// <p>Health check configuration.</p>
	HealthCheck *AIGWHealthCheckSetting `json:"HealthCheck,omitnil,omitempty" name:"HealthCheck"`

	// <p>Whether to enable the feature of retaining the original Host.</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>Log collection configuration.</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>Service-level parameter rewriting rule.</p>
	ParamRewriteConfig *AIGWMCPServerParamRewriteConfig `json:"ParamRewriteConfig,omitnil,omitempty" name:"ParamRewriteConfig"`

	// <p>Response format of the Rest2MCP service.</p><p>Enumeration values:</p><ul><li>text/event-stream: Streaming transmission</li><li>application/json: json format</li></ul>
	ResponseContentType *string `json:"ResponseContentType,omitnil,omitempty" name:"ResponseContentType"`

	// <p>Database mapping configuration.</p>
	MappingConfig *AIGWDBMappingConfig `json:"MappingConfig,omitnil,omitempty" name:"MappingConfig"`
}

func (r *CreateCloudNativeAPIGatewayMCPServerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayMCPServerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "DisplayName")
	delete(f, "ServerType")
	delete(f, "Transport")
	delete(f, "UpstreamType")
	delete(f, "UpstreamInfo")
	delete(f, "SessionConfig")
	delete(f, "Timeout")
	delete(f, "RetryCount")
	delete(f, "Description")
	delete(f, "EnableHealthCheck")
	delete(f, "HealthCheck")
	delete(f, "PreserveHost")
	delete(f, "LogConfig")
	delete(f, "ParamRewriteConfig")
	delete(f, "ResponseContentType")
	delete(f, "MappingConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayMCPServerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayMCPServerResponseParams struct {
	// <p>Creation result.</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayMCPServerResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayMCPServerResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayMCPServerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayMCPServerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayMCPToolRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server Id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Content type.</p>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>Name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Method.</p><p>Enumeration values:</p><ul><li>GET</li><li>POST</li><li>PUT</li><li>DELETE</li><li>PATCH</li></ul>
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>Path.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>Display name.</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>Service id.</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>Input.</p>
	InputParams []*CNAPIGwMCPToolParam `json:"InputParams,omitnil,omitempty" name:"InputParams"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type CreateCloudNativeAPIGatewayMCPToolRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server Id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Content type.</p>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>Name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Method.</p><p>Enumeration values:</p><ul><li>GET</li><li>POST</li><li>PUT</li><li>DELETE</li><li>PATCH</li></ul>
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>Path.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>Display name.</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>Service id.</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>Input.</p>
	InputParams []*CNAPIGwMCPToolParam `json:"InputParams,omitnil,omitempty" name:"InputParams"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *CreateCloudNativeAPIGatewayMCPToolRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayMCPToolRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ContentType")
	delete(f, "Name")
	delete(f, "Method")
	delete(f, "Path")
	delete(f, "DisplayName")
	delete(f, "ServiceId")
	delete(f, "InputParams")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayMCPToolRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayMCPToolResponseParams struct {
	// <p>Creation result.</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayMCPToolResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayMCPToolResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayMCPToolResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayMCPToolResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewaySecretKeyRequestParams struct {
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Key generation method.</p><p>Valid values:</p><ul><li>System: Automatically generated by the system</li><li>Custom: User-defined (SecretValue required)</li><li>KMS: Uses a KMS key (KmsKeyName and KmsKeyVersion required)</li></ul>
	GenerateType *string `json:"GenerateType,omitnil,omitempty" name:"GenerateType"`

	// <p>Secret key name, 2-60 characters.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Resource type to which the key belongs.</p><p>Enumeration values:</p><ul><li>Consumer: Consumer</li><li>ModelService: Model service</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Key protocol type.</p><p>Enumeration values:</p><ul><li>ApiKey</li><li>Basic</li><li>Hmac</li><li>OAuth2</li><li>JWT</li></ul>
	SecretType *string `json:"SecretType,omitnil,omitempty" name:"SecretType"`

	// <p>Secret key description. Up to 200 characters.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>JWT credential configuration.</p>
	JWTCredentialConfig *AIGWJWTCredentialConfig `json:"JWTCredentialConfig,omitnil,omitempty" name:"JWTCredentialConfig"`

	// <p>KMS key name. Required when GenerateType=KMS.</p>
	KmsKeyName *string `json:"KmsKeyName,omitnil,omitempty" name:"KmsKeyName"`

	// <p>KMS key version. Required when GenerateType=KMS.</p>
	KmsKeyVersion *string `json:"KmsKeyVersion,omitnil,omitempty" name:"KmsKeyVersion"`

	// <p>OAuth2.0 credential configuration.</p>
	OAuthCredentialConfig *AIGWOAuthCredentialConfig `json:"OAuthCredentialConfig,omitnil,omitempty" name:"OAuthCredentialConfig"`

	// <p>OIDC credential configuration.</p>
	OIDCCredentialConfig *AIGWOIDCCredentialConfig `json:"OIDCCredentialConfig,omitnil,omitempty" name:"OIDCCredentialConfig"`

	// <p>Third-party platform type.</p><p>Enumeration values:</p><ul><li>Dify: Dify platform</li></ul>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Secret key value, 8-256 characters in length. Required when GenerateType=Custom.</p>
	SecretValue *string `json:"SecretValue,omitnil,omitempty" name:"SecretValue"`

	// <p>AK/SK credential configuration.</p>
	AKSKCredentialConfig *AIGWAKSKCredentialConfig `json:"AKSKCredentialConfig,omitnil,omitempty" name:"AKSKCredentialConfig"`

	// <p>CAM credential configuration.</p>
	CAMCredentialConfig *AIGWCAMCredentialConfig `json:"CAMCredentialConfig,omitnil,omitempty" name:"CAMCredentialConfig"`

	// <p>Bearer Token credential configuration.</p>
	BearerTokenCredentialConfig *AIGWBearerTokenCredentialConfig `json:"BearerTokenCredentialConfig,omitnil,omitempty" name:"BearerTokenCredentialConfig"`

	// <p>Custom Header credential configuration.</p>
	CustomHeaderCredentialConfig *AIGWCustomHeaderCredentialConfig `json:"CustomHeaderCredentialConfig,omitnil,omitempty" name:"CustomHeaderCredentialConfig"`

	// <p>Custom Query parameter credential configuration.</p>
	QueryParamCredentialConfig *AIGWQueryParamCredentialConfig `json:"QueryParamCredentialConfig,omitnil,omitempty" name:"QueryParamCredentialConfig"`

	// <p>Basic Auth credential configuration.</p>
	BasicCredentialConfig *AIGWBasicCredentialConfig `json:"BasicCredentialConfig,omitnil,omitempty" name:"BasicCredentialConfig"`

	// <p>Validity configuration for consumer private API keys. Supported only when the gateway version is &gt;= 3.9.9. If omitted, the default is 90 days in Asia/Shanghai (subject to server-side policy limits). For older versions, omission still means permanent, while explicitly passing this parameter is rejected. Cannot be null. Client-side expiration timestamps are not accepted. Configurable only when ResourceType=Consumer and SecretType=ApiKey. KMS validity is limited by server-side synchronization capabilities.</p>
	Validity *APIKeyValidity `json:"Validity,omitnil,omitempty" name:"Validity"`
}

type CreateCloudNativeAPIGatewaySecretKeyRequest struct {
	*tchttp.BaseRequest
	
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Key generation method.</p><p>Valid values:</p><ul><li>System: Automatically generated by the system</li><li>Custom: User-defined (SecretValue required)</li><li>KMS: Uses a KMS key (KmsKeyName and KmsKeyVersion required)</li></ul>
	GenerateType *string `json:"GenerateType,omitnil,omitempty" name:"GenerateType"`

	// <p>Secret key name, 2-60 characters.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Resource type to which the key belongs.</p><p>Enumeration values:</p><ul><li>Consumer: Consumer</li><li>ModelService: Model service</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Key protocol type.</p><p>Enumeration values:</p><ul><li>ApiKey</li><li>Basic</li><li>Hmac</li><li>OAuth2</li><li>JWT</li></ul>
	SecretType *string `json:"SecretType,omitnil,omitempty" name:"SecretType"`

	// <p>Secret key description. Up to 200 characters.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>JWT credential configuration.</p>
	JWTCredentialConfig *AIGWJWTCredentialConfig `json:"JWTCredentialConfig,omitnil,omitempty" name:"JWTCredentialConfig"`

	// <p>KMS key name. Required when GenerateType=KMS.</p>
	KmsKeyName *string `json:"KmsKeyName,omitnil,omitempty" name:"KmsKeyName"`

	// <p>KMS key version. Required when GenerateType=KMS.</p>
	KmsKeyVersion *string `json:"KmsKeyVersion,omitnil,omitempty" name:"KmsKeyVersion"`

	// <p>OAuth2.0 credential configuration.</p>
	OAuthCredentialConfig *AIGWOAuthCredentialConfig `json:"OAuthCredentialConfig,omitnil,omitempty" name:"OAuthCredentialConfig"`

	// <p>OIDC credential configuration.</p>
	OIDCCredentialConfig *AIGWOIDCCredentialConfig `json:"OIDCCredentialConfig,omitnil,omitempty" name:"OIDCCredentialConfig"`

	// <p>Third-party platform type.</p><p>Enumeration values:</p><ul><li>Dify: Dify platform</li></ul>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Secret key value, 8-256 characters in length. Required when GenerateType=Custom.</p>
	SecretValue *string `json:"SecretValue,omitnil,omitempty" name:"SecretValue"`

	// <p>AK/SK credential configuration.</p>
	AKSKCredentialConfig *AIGWAKSKCredentialConfig `json:"AKSKCredentialConfig,omitnil,omitempty" name:"AKSKCredentialConfig"`

	// <p>CAM credential configuration.</p>
	CAMCredentialConfig *AIGWCAMCredentialConfig `json:"CAMCredentialConfig,omitnil,omitempty" name:"CAMCredentialConfig"`

	// <p>Bearer Token credential configuration.</p>
	BearerTokenCredentialConfig *AIGWBearerTokenCredentialConfig `json:"BearerTokenCredentialConfig,omitnil,omitempty" name:"BearerTokenCredentialConfig"`

	// <p>Custom Header credential configuration.</p>
	CustomHeaderCredentialConfig *AIGWCustomHeaderCredentialConfig `json:"CustomHeaderCredentialConfig,omitnil,omitempty" name:"CustomHeaderCredentialConfig"`

	// <p>Custom Query parameter credential configuration.</p>
	QueryParamCredentialConfig *AIGWQueryParamCredentialConfig `json:"QueryParamCredentialConfig,omitnil,omitempty" name:"QueryParamCredentialConfig"`

	// <p>Basic Auth credential configuration.</p>
	BasicCredentialConfig *AIGWBasicCredentialConfig `json:"BasicCredentialConfig,omitnil,omitempty" name:"BasicCredentialConfig"`

	// <p>Validity configuration for consumer private API keys. Supported only when the gateway version is &gt;= 3.9.9. If omitted, the default is 90 days in Asia/Shanghai (subject to server-side policy limits). For older versions, omission still means permanent, while explicitly passing this parameter is rejected. Cannot be null. Client-side expiration timestamps are not accepted. Configurable only when ResourceType=Consumer and SecretType=ApiKey. KMS validity is limited by server-side synchronization capabilities.</p>
	Validity *APIKeyValidity `json:"Validity,omitnil,omitempty" name:"Validity"`
}

func (r *CreateCloudNativeAPIGatewaySecretKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewaySecretKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GenerateType")
	delete(f, "Name")
	delete(f, "ResourceType")
	delete(f, "SecretType")
	delete(f, "Description")
	delete(f, "JWTCredentialConfig")
	delete(f, "KmsKeyName")
	delete(f, "KmsKeyVersion")
	delete(f, "OAuthCredentialConfig")
	delete(f, "OIDCCredentialConfig")
	delete(f, "Provider")
	delete(f, "SecretValue")
	delete(f, "AKSKCredentialConfig")
	delete(f, "CAMCredentialConfig")
	delete(f, "BearerTokenCredentialConfig")
	delete(f, "CustomHeaderCredentialConfig")
	delete(f, "QueryParamCredentialConfig")
	delete(f, "BasicCredentialConfig")
	delete(f, "Validity")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewaySecretKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewaySecretKeyResponseParams struct {
	// <p>Creation result. It contains the success flag and the ID of the created resource.</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewaySecretKeyResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewaySecretKeyResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewaySecretKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewaySecretKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateOrModifyCloudNativeAPIGatewayIPRestrictionRequestParams struct {
	// cidr｜ip
	AddressList []*string `json:"AddressList,omitnil,omitempty" name:"AddressList"`

	// Whether to enable the plugin.
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// Gateway ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Access control type. Valid values: whiteList and blackList.
	RestrictionType *string `json:"RestrictionType,omitnil,omitempty" name:"RestrictionType"`

	// id of the route or service.
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// Type of the resource bound to the access control plugin: route|service.
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
}

type CreateOrModifyCloudNativeAPIGatewayIPRestrictionRequest struct {
	*tchttp.BaseRequest
	
	// cidr｜ip
	AddressList []*string `json:"AddressList,omitnil,omitempty" name:"AddressList"`

	// Whether to enable the plugin.
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// Gateway ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Access control type. Valid values: whiteList and blackList.
	RestrictionType *string `json:"RestrictionType,omitnil,omitempty" name:"RestrictionType"`

	// id of the route or service.
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// Type of the resource bound to the access control plugin: route|service.
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
}

func (r *CreateOrModifyCloudNativeAPIGatewayIPRestrictionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateOrModifyCloudNativeAPIGatewayIPRestrictionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "AddressList")
	delete(f, "Enabled")
	delete(f, "GatewayId")
	delete(f, "RestrictionType")
	delete(f, "SourceId")
	delete(f, "SourceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateOrModifyCloudNativeAPIGatewayIPRestrictionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateOrModifyCloudNativeAPIGatewayIPRestrictionResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateOrModifyCloudNativeAPIGatewayIPRestrictionResponse struct {
	*tchttp.BaseResponse
	Response *CreateOrModifyCloudNativeAPIGatewayIPRestrictionResponseParams `json:"Response"`
}

func (r *CreateOrModifyCloudNativeAPIGatewayIPRestrictionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateOrModifyCloudNativeAPIGatewayIPRestrictionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CustomGuardrailAuthConfig struct {
	// <p>Valid authentication types are none, api_key, hmac, and oauth2. When modifying, existing credentials can continue to be used if omitted.</p>
	AuthType *string `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>Authentication Header name for the api_key mode, for example, X-Audit-Key or Authorization. It must be a valid Header name. Reserved names such as Content-Type, Accept, or names with the x-cngw-audit- prefix cannot be used. Headers that affect HTTP protocol semantics, such as Host and Content-Length, are not recommended.</p>
	HeaderName *string `json:"HeaderName,omitnil,omitempty" name:"HeaderName"`

	// <p>Read-only: Whether the review engine authentication key has been saved. The key itself is not returned. This field does not need to be passed back when modifying.</p>
	HasApiKey *bool `json:"HasApiKey,omitnil,omitempty" name:"HasApiKey"`
}

type CustomGuardrailAuthConfigInput struct {
	// <p>Valid authentication types are none, api_key, hmac, and oauth2. When modifying, existing credentials can continue to be used if omitted.</p>
	AuthType *string `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>A valid HTTP Header name required when AuthType=api_key, for example, X-Audit-Key or Authorization. Protocol-reserved headers are not allowed. It must not be specified when AuthType=none.</p>
	HeaderName *string `json:"HeaderName,omitnil,omitempty" name:"HeaderName"`

	// <p>Required when AuthType=api_key. It is sent as the complete Header value as-is. For Bearer, the caller must include the prefix. When modifying, omit this field to continue using the saved key. HasApiKey cannot be used as a substitute for the actual key.</p>
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`
}

type CustomGuardrailAuthConfigPatch struct {
	// <p>Valid authentication types are none, api_key, hmac, and oauth2. When modifying, existing credentials can continue to be used if omitted.</p>
	AuthType *string `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>Partial update: Omit this field to retain the original value. If explicitly specified, it must meet the enumeration and conditional required constraints. A valid HTTP Header name required when AuthType=api_key, for example, X-Audit-Key or Authorization. Protocol-reserved headers are not allowed. It must not be specified when AuthType=none.</p>
	HeaderName *string `json:"HeaderName,omitnil,omitempty" name:"HeaderName"`

	// <p>Partial update: Omit this field to retain the original value. If explicitly specified, it must meet the enumeration and conditional required constraints. Required when AuthType=api_key. It is sent as the complete Header value as-is. For Bearer, the caller must include the prefix. When modifying, omit this field to continue using the saved key. HasApiKey cannot be used as a substitute for the actual key.</p>
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// <p>true indicates clearing the saved key. It cannot be passed together with ApiKey. If only ClearApiKey=true is passed, the authentication type is also switched to none and the authentication Header is cleared. You can also clear the existing key by setting AuthType=none.</p><p>Omit this field to retain the original value when modifying.</p>
	ClearApiKey *bool `json:"ClearApiKey,omitnil,omitempty" name:"ClearApiKey"`
}

type CustomGuardrailBehaviorConfig struct {
	// <p>Detection direction. Valid values: input, output, and both.</p>
	Direction *string `json:"Direction,omitnil,omitempty" name:"Direction"`

	// <p>Action after a hit. block performs blocking or output replacement that meets the conditions. observe only observes and records hits without performing blocking or replacement. The default value is block. Review call exceptions are handled by FailureMode. Do not treat observe as unconditional pass-through for all failures.</p>
	HandleAction *string `json:"HandleAction,omitnil,omitempty" name:"HandleAction"`

	// <p>Review call timeout, in milliseconds. The value range is 50–5000. The default value is 500. This is not the total duration limit for the entire model generation/SSE connection. For streaming, review HTTP calls are made separately for multiple batches. Set this parameter based on the engine network and processing time. In the example, 5000 is an explicit test value, not the default value.</p>
	TimeoutMs *int64 `json:"TimeoutMs,omitnil,omitempty" name:"TimeoutMs"`

	// <p>When errors occur in the review service or review relay, they are handled according to this policy. open allows the request, while closed blocks it.</p>
	FailureMode *string `json:"FailureMode,omitnil,omitempty" name:"FailureMode"`
}

type CustomGuardrailBehaviorConfigInput struct {
	// <p>Detection direction. Valid values: input, output, and both.</p>
	Direction *string `json:"Direction,omitnil,omitempty" name:"Direction"`

	// <p>Required. observe only observes records, while block performs blocking on hits or output replacement that meets the conditions. Default values are no longer automatically filled. Review exceptions are handled by FailureMode.</p>
	HandleAction *string `json:"HandleAction,omitnil,omitempty" name:"HandleAction"`

	// <p>Required integer, 50–5000 milliseconds. 0 is invalid and no longer represents the default value. The console initially displays 500, but API callers must still pass this parameter. This is the timeout for each review HTTP call, not the duration of the entire model generation or SSE connection.</p>
	TimeoutMs *int64 `json:"TimeoutMs,omitnil,omitempty" name:"TimeoutMs"`

	// <p>When errors occur in the review service or review relay, they are handled according to this policy. open allows the request, while closed blocks it.</p>
	FailureMode *string `json:"FailureMode,omitnil,omitempty" name:"FailureMode"`
}

type CustomGuardrailBehaviorConfigPatch struct {
	// <p>Detection direction. Valid values: input, output, and both.</p>
	Direction *string `json:"Direction,omitnil,omitempty" name:"Direction"`

	// <p>Partial update: if this field is omitted, the original value is retained. If explicitly specified, it must meet the enum and conditional required constraints. Required. observe only observes records, while block performs blocking on hits or output replacement that meets the conditions. Default values are no longer automatically filled. Review exceptions are handled by FailureMode.</p>
	HandleAction *string `json:"HandleAction,omitnil,omitempty" name:"HandleAction"`

	// <p>Partial update: If this field is omitted, the original value is retained. If explicitly specified, it must meet the enum and conditional required constraints. Required integer, 50–5000 milliseconds. 0 is invalid and no longer represents the default value. The console initially displays 500, but API callers must still pass this parameter. This is the timeout for each review HTTP call, not the duration of the entire model generation or SSE connection.</p>
	TimeoutMs *int64 `json:"TimeoutMs,omitnil,omitempty" name:"TimeoutMs"`

	// <p>When errors occur in the review service or review relay, they are handled according to this policy. open allows the request, while closed blocks it.</p>
	FailureMode *string `json:"FailureMode,omitnil,omitempty" name:"FailureMode"`
}

type CustomGuardrailBindableResource struct {
	// <p>Business resource type.</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Business resource ID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Business resource name.</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>Business resource access path.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>Data plane parsing protocol.</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>All Kong Route IDs corresponding to the business resource. This field is only used for association/troubleshooting. When creating Scope.Resources, still enter the business ResourceId.</p>
	RouteIds []*string `json:"RouteIds,omitnil,omitempty" name:"RouteIds"`

	// <p>Indicates whether any corresponding Route is occupied by other custom guardrail policies. When querying, pass PolicyId to exclude self-occupancy.</p>
	Occupied *bool `json:"Occupied,omitnil,omitempty" name:"Occupied"`

	// <p>Readable names and IDs of the occupying policies, in the format of policy name (policy ID), separated by commas. If the name is unavailable, the ID is used instead. Do not parse the policy primary key from this display field.</p>
	OccupiedBy *string `json:"OccupiedBy,omitnil,omitempty" name:"OccupiedBy"`

	// <p>Indicates whether the resource can currently be resolved as a supported binding target. This field is independent of Occupied. When selecting, ensure both Supported=true and Occupied=false.</p>
	Supported *bool `json:"Supported,omitnil,omitempty" name:"Supported"`

	// <p>Reason why binding is not supported.</p>
	UnsupportedReason *string `json:"UnsupportedReason,omitnil,omitempty" name:"UnsupportedReason"`
}

type CustomGuardrailCapabilityLimits struct {
	// <p>Maximum number of entries in the Header allowlist.</p>
	MaxHeaderAllowList *int64 `json:"MaxHeaderAllowList,omitnil,omitempty" name:"MaxHeaderAllowList"`

	// <p>Maximum number of keywords in a single direction.</p>
	MaxKeywordsPerDirection *int64 `json:"MaxKeywordsPerDirection,omitnil,omitempty" name:"MaxKeywordsPerDirection"`

	// <p>Maximum size of the Body for direct inline review, in bytes.</p>
	InlineBodyBytes *int64 `json:"InlineBodyBytes,omitnil,omitempty" name:"InlineBodyBytes"`

	// <p>Maximum acceptable request Body size, in bytes.</p>
	MaxAcceptedBodyBytes *int64 `json:"MaxAcceptedBodyBytes,omitnil,omitempty" name:"MaxAcceptedBodyBytes"`

	// <p>Default shard size for oversized request Body, in bytes.</p>
	TransferChunkBytes *int64 `json:"TransferChunkBytes,omitnil,omitempty" name:"TransferChunkBytes"`

	// <p>Maximum shard size for oversized request Body, in bytes.</p>
	MaxTransferChunkBytes *int64 `json:"MaxTransferChunkBytes,omitnil,omitempty" name:"MaxTransferChunkBytes"`

	// <p>Maximum number of shards for shard transfer.</p>
	TransferTargetMaxChunks *int64 `json:"TransferTargetMaxChunks,omitnil,omitempty" name:"TransferTargetMaxChunks"`

	// <p>Maximum Body size for standard response review, in bytes.</p>
	MaxResponseBodyBytes *int64 `json:"MaxResponseBodyBytes,omitnil,omitempty" name:"MaxResponseBodyBytes"`

	// <p>Maximum size of a single streaming event, in bytes.</p>
	MaxStreamEventBytes *int64 `json:"MaxStreamEventBytes,omitnil,omitempty" name:"MaxStreamEventBytes"`

	// <p>Default concurrent slots for Stream Relay on a single data plane instance.</p>
	StreamRelayMaxConcurrentRequests *int64 `json:"StreamRelayMaxConcurrentRequests,omitnil,omitempty" name:"StreamRelayMaxConcurrentRequests"`

	// <p>Minimum review timeout, in milliseconds.</p>
	MinTimeoutMs *int64 `json:"MinTimeoutMs,omitnil,omitempty" name:"MinTimeoutMs"`

	// <p>Maximum review timeout, in milliseconds.</p>
	MaxTimeoutMs *int64 `json:"MaxTimeoutMs,omitnil,omitempty" name:"MaxTimeoutMs"`

	// <p>Default review timeout, in milliseconds.</p>
	DefaultTimeoutMs *int64 `json:"DefaultTimeoutMs,omitnil,omitempty" name:"DefaultTimeoutMs"`
}

type CustomGuardrailDecisionConfig struct {
	// <p>Saved judgment mode. New configurations support only field_mapping. Existing policies may return standard_v2. Migration is not required for querying, deleting, or disabling. Migration is required before modifying the judgment configuration or re-enabling.</p>
	ContractMode *string `json:"ContractMode,omitnil,omitempty" name:"ContractMode"`

	// <p>You must explicitly specify default or response. Default uses BlockMessage. response uses FieldMapping.MessageFieldPath to read the message. If the value is missing or invalid, the default text is used. When set to default, BlockMessage is required. When set to response, MessageFieldPath is required.</p>
	BlockMessageMode *string `json:"BlockMessageMode,omitnil,omitempty" name:"BlockMessageMode"`

	// <p>Default/fallback block message for this policy, up to 512 characters. If not configured or empty, the system default message selected based on the request language is used. It is not the replaced business response Body.</p>
	BlockMessage *string `json:"BlockMessage,omitnil,omitempty" name:"BlockMessage"`

	// <p>Whether to allow output content replacement. Defaults to false when omitted. When enabled and RewriteFieldPath is configured, if the field exists in the output moderation response, replace takes priority. It does not require HitFieldPath/HitValue to match, nor does it require the engine decision=replace. Only when the replacement field does not exist is the hit rule processed. Input is never replaced. observe only records and does not block or replace. An invalid replacement body is a moderation exception. For streaming, only the current unsent batch is replaced. Content that has already been sent cannot be withdrawn.</p>
	RewriteEnabled *bool `json:"RewriteEnabled,omitnil,omitempty" name:"RewriteEnabled"`

	// <p>Response field mapping required for custom mode. HitFieldPath and HitValue are required. When output replacement is enabled and the replacement field exists, replace takes priority. Otherwise, the hit field must exist and be a valid scalar of the same type. If the values are equal, block is applied. If they are not equal, allow is applied. A missing or invalid hit field is an invalid moderation response and cannot be treated as a safe pass.</p>
	FieldMapping *CustomGuardrailFieldMapping `json:"FieldMapping,omitnil,omitempty" name:"FieldMapping"`
}

type CustomGuardrailDecisionConfigInput struct {
	// <p>Only field_mapping (custom field mapping) is supported and must be explicitly specified. standard_v2, empty strings, or null are not allowed. This only determines how the review response is parsed. The gateway still encapsulates the review request using the unified Schema 2.0.</p>
	ContractMode *string `json:"ContractMode,omitnil,omitempty" name:"ContractMode"`

	// <p>You must explicitly specify default or response. Default uses BlockMessage. response uses FieldMapping.MessageFieldPath to read the message. If the value is missing or invalid, the default text is used. When set to default, BlockMessage is required. When set to response, MessageFieldPath is required.</p>
	BlockMessageMode *string `json:"BlockMessageMode,omitnil,omitempty" name:"BlockMessageMode"`

	// <p>Response field mapping required for custom mode. HitFieldPath and HitValue are required. When output replacement is enabled and the replacement field exists, replace takes priority. Otherwise, the hit field must exist and be a valid scalar of the same type. If the values are equal, block is applied. If they are not equal, allow is applied. A missing or invalid hit field is an invalid moderation response and cannot be treated as a safe pass.</p>
	FieldMapping *CustomGuardrailFieldMappingInput `json:"FieldMapping,omitnil,omitempty" name:"FieldMapping"`

	// <p>Default/fallback block message, 1 to 512 characters in length. It does not replace the Body. Required and cannot be blank when BlockMessageMode=default. It can be omitted when response mode is used for creation/draft testing, and the backend adds a system fallback message. When modifying, omit this field to retain the original value. An explicit empty value is not used to clear the message.</p>
	BlockMessage *string `json:"BlockMessage,omitnil,omitempty" name:"BlockMessage"`

	// <p>Whether to allow output content replacement. Defaults to false when omitted. When enabled and RewriteFieldPath is configured, if the field exists in the output moderation response, replace takes priority. It does not require HitFieldPath/HitValue to match, nor does it require the engine decision=replace. Only when the replacement field does not exist is the hit rule processed. Input is never replaced. observe only records and does not block or replace. An invalid replacement body is a moderation exception. For streaming, only the current unsent batch is replaced. Content that has already been sent cannot be withdrawn.</p>
	RewriteEnabled *bool `json:"RewriteEnabled,omitnil,omitempty" name:"RewriteEnabled"`
}

type CustomGuardrailDecisionConfigPatch struct {
	// <p>Partial update: Omit this field to retain the original value. If explicitly specified, it must meet the enumeration and conditional required constraints. Only field_mapping (custom field mapping) is supported and must be explicitly specified. standard_v2, empty strings, or null are not allowed. This only determines how the review response is parsed. The gateway still encapsulates the review request using the unified Schema 2.0.</p>
	ContractMode *string `json:"ContractMode,omitnil,omitempty" name:"ContractMode"`

	// <p>Partial update: Omit this field to retain the original value. If explicitly specified, it must meet the enumeration and conditional required constraints. You must explicitly specify default or response. default uses BlockMessage. response uses FieldMapping.MessageFieldPath to read the message. If the value is missing or invalid, the default text is used. When set to default, BlockMessage is required. When set to response, MessageFieldPath is required.</p>
	BlockMessageMode *string `json:"BlockMessageMode,omitnil,omitempty" name:"BlockMessageMode"`

	// <p>Partial update: Omit this field to retain the original value. If explicitly specified, it must meet the enumeration and conditional required constraints. Default/fallback block message, 1 to 512 characters in length. It does not replace the Body. Required and cannot be blank when BlockMessageMode=default. It can be omitted when response mode is used for creation or draft testing, and the backend adds a system fallback message. When modifying, omit this field to retain the original value. An explicit empty value is not used to clear the message.</p>
	BlockMessage *string `json:"BlockMessage,omitnil,omitempty" name:"BlockMessage"`

	// <p>Partial update: Omit this field to retain the original value. If explicitly specified, it must meet the enumeration and conditional required constraints. Whether to allow output content replacement. Defaults to false when omitted. When enabled and RewriteFieldPath is configured, if the field exists in the output moderation response, replace takes priority. It does not require HitFieldPath/HitValue to match, nor does it require the engine decision=replace. Only when the replacement field does not exist is the hit rule processed. Input is never replaced. observe only records and does not block or replace. An invalid replacement body is a moderation exception. For streaming, only the current unsent batch is replaced. Content that has already been sent cannot be withdrawn.</p>
	RewriteEnabled *bool `json:"RewriteEnabled,omitnil,omitempty" name:"RewriteEnabled"`

	// <p>Partial update: Omit this field to retain the original value. If explicitly specified, it must meet the enumeration and conditional required constraints. Response field mapping required for custom mode. HitFieldPath and HitValue are required. When output replacement is enabled and the replacement field exists, replace takes priority. Otherwise, the hit field must exist and be a valid scalar of the same type. If the values are equal, block is applied. If they are not equal, allow is applied. A missing or invalid hit field is an invalid moderation response and cannot be treated as a safe pass.</p>
	FieldMapping *CustomGuardrailFieldMappingPatch `json:"FieldMapping,omitnil,omitempty" name:"FieldMapping"`
}

type CustomGuardrailFieldMapping struct {
	// <p>Required. Dot-separated object path of the matched field, for example, decision or result.blocked. Array indexes, JSONPath, and wildcards are not supported.</p>
	HitFieldPath *string `json:"HitFieldPath,omitnil,omitempty" name:"HitFieldPath"`

	// <p>Required. The API type is string. You can enter a JSON string, number, or boolean scalar text. Non-empty plain text such as block is also accepted and normalized to a JSON string. Example: block or "block" matches a string, true matches a boolean, and 0 matches a number. null, objects, arrays, and blank text are not supported. Different types are not considered as normal misses.</p>
	HitValue *string `json:"HitValue,omitnil,omitempty" name:"HitValue"`

	// <p>Required when BlockMessageMode=response, for example, message or result.message. The read result must be a string of 1 to 512 characters. Otherwise, the fallback text is used.</p>
	MessageFieldPath *string `json:"MessageFieldPath,omitnil,omitempty" name:"MessageFieldPath"`

	// <p>Required when RewriteEnabled=true, for example, content.body. Only the output is read for moderation. If the field exists, replace takes priority regardless of whether the matched value is equal. The JSON replacement value must be complete business JSON. For SSE, it must be a complete event text ending with a blank line, replacing the current unsent event_batch, not the entire stream or a TCP chunk. Input is not replaced.</p>
	RewriteFieldPath *string `json:"RewriteFieldPath,omitnil,omitempty" name:"RewriteFieldPath"`
}

type CustomGuardrailFieldMappingInput struct {
	// <p>Required. Dot-separated object path of the matched field, for example, decision or result.blocked. Array indexes, JSONPath, and wildcards are not supported.</p>
	HitFieldPath *string `json:"HitFieldPath,omitnil,omitempty" name:"HitFieldPath"`

	// <p>Required. The API type is string. You can enter a JSON string, number, or boolean scalar text. Non-empty plain text such as block is also accepted and normalized to a JSON string. Example: block or "block" matches a string, true matches a boolean, and 0 matches a number. null, objects, arrays, and blank text are not supported. Different types are not considered as normal misses.</p>
	HitValue *string `json:"HitValue,omitnil,omitempty" name:"HitValue"`

	// <p>Required when BlockMessageMode=response, for example, message or result.message. The read result must be a string of 1 to 512 characters. Otherwise, the fallback text is used.</p>
	MessageFieldPath *string `json:"MessageFieldPath,omitnil,omitempty" name:"MessageFieldPath"`

	// <p>Required when RewriteEnabled=true, for example, content.body. Only the output is read for moderation. If the field exists, replace takes priority regardless of whether the matched value is equal. The JSON replacement value must be complete business JSON. For SSE, it must be a complete event text ending with a blank line, replacing the current unsent event_batch, not the entire stream or a TCP chunk. Input is not replaced.</p>
	RewriteFieldPath *string `json:"RewriteFieldPath,omitnil,omitempty" name:"RewriteFieldPath"`
}

type CustomGuardrailFieldMappingPatch struct {
	// <p>Partial update: Omit this field to retain the original value. If explicitly specified, it must meet the enumeration and conditional required constraints. Required. Dot-separated object path of the matched field, for example, decision or result.blocked. Array indexes, JSONPath, and wildcards are not supported.</p>
	HitFieldPath *string `json:"HitFieldPath,omitnil,omitempty" name:"HitFieldPath"`

	// <p>Partial update: Omit this field to retain the original value. If explicitly specified, it must meet the enumeration and conditional required constraints. Required. The API type is string. You can enter a JSON string, number, or boolean scalar text. Non-empty plain text such as block is also accepted and normalized to a JSON string. Example: block or "block" matches a string, true matches a boolean, and 0 matches a number. null, objects, arrays, and blank text are not supported. Different types are not considered as normal misses.</p>
	HitValue *string `json:"HitValue,omitnil,omitempty" name:"HitValue"`

	// <p>Partial update: Omit this field to retain the original value. If explicitly specified, it must meet the enumeration and conditional required constraints. Required when BlockMessageMode=response, for example, message or result.message. The read result must be a string of 1 to 512 characters. Otherwise, the fallback text is used.</p>
	MessageFieldPath *string `json:"MessageFieldPath,omitnil,omitempty" name:"MessageFieldPath"`

	// <p>Partial update: Omit this field to retain the original value. If explicitly specified, it must meet the enumeration and conditional required constraints. Required when RewriteEnabled=true, for example, content.body. Only the output is read for moderation. If the field exists, replace takes priority regardless of whether the matched value is equal. The JSON replacement value must be complete business JSON. For SSE, it must be a complete event text ending with a blank line, replacing the current unsent event_batch, not the entire stream or a TCP chunk. Input is not replaced.</p>
	RewriteFieldPath *string `json:"RewriteFieldPath,omitnil,omitempty" name:"RewriteFieldPath"`
}

type CustomGuardrailFilterConfig struct {
	// <p>Streaming filter for the request direction: all (default at creation), streaming, or non_streaming. It is identified based on the streaming intent/protocol of the request. When it cannot be reliably determined, the request conservatively remains eligible for review. This field should not be relied upon for strong isolation.</p>
	RequestStreamMode *string `json:"RequestStreamMode,omitnil,omitempty" name:"RequestStreamMode"`

	// <p>Streaming filter for the response direction: all (default at creation), streaming, or non_streaming. Enabling output review and selecting streaming can be used for SSE response review. This field does not set the window size or chunking step.</p>
	ResponseStreamMode *string `json:"ResponseStreamMode,omitnil,omitempty" name:"ResponseStreamMode"`

	// <p>Keywords that trigger request review. A maximum of 64 items is allowed. Each item must be non-empty and can contain up to 128 characters. Default []. When empty, no keyword filtering is applied. When non-empty, review is triggered only when the conditions of KeywordMatchMode are met. This is not a local blocklist of prohibited words.</p>
	RequestKeywords []*string `json:"RequestKeywords,omitnil,omitempty" name:"RequestKeywords"`

	// <p>Keywords that trigger response review. A maximum of 64 items is allowed. Each item must be non-empty and can contain up to 128 characters. Default []. When empty, no keyword filtering is applied. Streaming review performs filtering by incremental review units, and does not mean waiting for the complete response before making a unified judgment.</p>
	ResponseKeywords []*string `json:"ResponseKeywords,omitnil,omitempty" name:"ResponseKeywords"`

	// <p>Keyword match mode: any means any keyword is matched (default at creation); all means all keywords are matched. Matching is performed by literal substring, not regular expressions.</p>
	KeywordMatchMode *string `json:"KeywordMatchMode,omitnil,omitempty" name:"KeywordMatchMode"`

	// <p>Whether keyword matching is case-sensitive. Default value at creation: false.</p>
	KeywordCaseSensitive *bool `json:"KeywordCaseSensitive,omitnil,omitempty" name:"KeywordCaseSensitive"`

	// <p>Whether to enable review sampling. Default value at creation: false (no skipping based on the sampling rate). Sampling is applied together with direction, streaming, and keyword filtering. Enabling low-rate sampling means that content not selected by sampling will not be sent for review.</p>
	SamplingEnabled *bool `json:"SamplingEnabled,omitnil,omitempty" name:"SamplingEnabled"`

	// <p>Sampling ratio for request review. Value range: 0–1. Default value at creation: 1. Used when SamplingEnabled=true. 0 means no sampling, 1 means full sampling, and 0.1 means 10%. Do not enter the integer 10.</p>
	RequestSamplingRate *float64 `json:"RequestSamplingRate,omitnil,omitempty" name:"RequestSamplingRate"`

	// <p>Sampling ratio for response review. Value range: 0–1. Default value at creation: 1. Used when SamplingEnabled=true. The same sampling decision is maintained for the entire response stream of a request, rather than sampling each SSE network chunk independently.</p>
	ResponseSamplingRate *float64 `json:"ResponseSamplingRate,omitnil,omitempty" name:"ResponseSamplingRate"`
}

type CustomGuardrailFilterConfigInput struct {
	// <p>Streaming filter for the request direction: all (default at creation), streaming, or non_streaming. It is identified based on the streaming intent/protocol of the request. When it cannot be reliably determined, the request conservatively remains eligible for review. This field should not be relied upon for strong isolation.</p>
	RequestStreamMode *string `json:"RequestStreamMode,omitnil,omitempty" name:"RequestStreamMode"`

	// <p>Streaming filter for the response direction: all (default at creation), streaming, or non_streaming. Enabling output review and selecting streaming can be used for SSE response review. This field does not set the window size or chunking step.</p>
	ResponseStreamMode *string `json:"ResponseStreamMode,omitnil,omitempty" name:"ResponseStreamMode"`

	// <p>Keywords that trigger request review. A maximum of 64 items is allowed. Each item must be non-empty and can contain up to 128 characters. Default []. When empty, no keyword filtering is applied. When non-empty, review is triggered only when the conditions of KeywordMatchMode are met. This is not a local blocklist of prohibited words.</p>
	RequestKeywords []*string `json:"RequestKeywords,omitnil,omitempty" name:"RequestKeywords"`

	// <p>Keywords that trigger response review. A maximum of 64 items is allowed. Each item must be non-empty and can contain up to 128 characters. Default []. When empty, no keyword filtering is applied. Streaming review performs filtering by incremental review units, and does not mean waiting for the complete response before making a unified judgment.</p>
	ResponseKeywords []*string `json:"ResponseKeywords,omitnil,omitempty" name:"ResponseKeywords"`

	// <p>Keyword match mode: any means any keyword is matched (default at creation); all means all keywords are matched. Matching is performed by literal substring, not regular expressions.</p>
	KeywordMatchMode *string `json:"KeywordMatchMode,omitnil,omitempty" name:"KeywordMatchMode"`

	// <p>Whether keyword matching is case-sensitive. Default value at creation: false.</p>
	KeywordCaseSensitive *bool `json:"KeywordCaseSensitive,omitnil,omitempty" name:"KeywordCaseSensitive"`

	// <p>Whether to enable review sampling. Default value at creation: false (no skipping based on the sampling rate). Sampling is applied together with direction, streaming, and keyword filtering. Enabling low-rate sampling means that content not selected by sampling will not be sent for review.</p>
	SamplingEnabled *bool `json:"SamplingEnabled,omitnil,omitempty" name:"SamplingEnabled"`

	// <p>Sampling ratio for request review. Value range: 0–1. Default value at creation: 1. Used when SamplingEnabled=true. 0 means no sampling, 1 means full sampling, and 0.1 means 10%. Do not enter the integer 10.</p>
	RequestSamplingRate *float64 `json:"RequestSamplingRate,omitnil,omitempty" name:"RequestSamplingRate"`

	// <p>Sampling ratio for response review. Value range: 0–1. Default value at creation: 1. Used when SamplingEnabled=true. The same sampling decision is maintained for the entire response stream of a request, rather than sampling each SSE network chunk independently.</p>
	ResponseSamplingRate *float64 `json:"ResponseSamplingRate,omitnil,omitempty" name:"ResponseSamplingRate"`
}

type CustomGuardrailFilterConfigPatch struct {
	// <p>Streaming filter for the request direction: all (default at creation), streaming, or non_streaming. It is identified based on the streaming intent/protocol of the request. When it cannot be reliably determined, the request conservatively remains eligible for review. This field should not be relied upon for strong isolation.</p><p>If this field is omitted during modification, the original value is retained.</p>
	RequestStreamMode *string `json:"RequestStreamMode,omitnil,omitempty" name:"RequestStreamMode"`

	// <p>Streaming filter for the response direction: all (default at creation), streaming, or non_streaming. Enabling output review and selecting streaming can be used for SSE response review. This field does not set the window size or chunking step.</p><p>If this field is omitted during modification, the original value is retained.</p>
	ResponseStreamMode *string `json:"ResponseStreamMode,omitnil,omitempty" name:"ResponseStreamMode"`

	// <p>Keywords that trigger request review. A maximum of 64 items is allowed. Each item must be non-empty and can contain up to 128 characters. Default []. When empty, no keyword filtering is applied. When non-empty, review is triggered only when the conditions of KeywordMatchMode are met. This is not a local blocklist of prohibited words.</p><p>If this field is omitted during modification, the original value is retained.</p>
	RequestKeywords []*string `json:"RequestKeywords,omitnil,omitempty" name:"RequestKeywords"`

	// <p>Keywords that trigger response review. A maximum of 64 items is allowed. Each item must be non-empty and can contain up to 128 characters. Default []. When empty, no keyword filtering is applied. Streaming review performs filtering by incremental review units, and does not mean waiting for the complete response before making a unified judgment.</p><p>If this field is omitted during modification, the original value is retained.</p>
	ResponseKeywords []*string `json:"ResponseKeywords,omitnil,omitempty" name:"ResponseKeywords"`

	// <p>Keyword match mode: any means any keyword is matched (default at creation); all means all keywords are matched. Matching is performed by literal substring, not regular expressions.</p><p>If this field is omitted during modification, the original value is retained.</p>
	KeywordMatchMode *string `json:"KeywordMatchMode,omitnil,omitempty" name:"KeywordMatchMode"`

	// <p>Whether keyword matching is case-sensitive. Default value at creation: false.</p><p>If this field is omitted during modification, the original value is retained.</p>
	KeywordCaseSensitive *bool `json:"KeywordCaseSensitive,omitnil,omitempty" name:"KeywordCaseSensitive"`

	// <p>Whether to enable review sampling. Default value at creation: false (no skipping based on the sampling rate). Sampling is applied together with direction, streaming, and keyword filtering. Enabling low-rate sampling means that content not selected by sampling will not be sent for review.</p><p>If this field is omitted during modification, the original value is retained.</p>
	SamplingEnabled *bool `json:"SamplingEnabled,omitnil,omitempty" name:"SamplingEnabled"`

	// <p>Sampling ratio for request review. Value range: 0–1. Default value at creation: 1. Used when SamplingEnabled=true. 0 means no sampling, 1 means full sampling, and 0.1 means 10%. Do not enter the integer 10.</p><p>If this field is omitted during modification, the original value is retained.</p>
	RequestSamplingRate *float64 `json:"RequestSamplingRate,omitnil,omitempty" name:"RequestSamplingRate"`

	// <p>Sampling ratio for response review. Value range: 0–1. Default value at creation: 1. Used when SamplingEnabled=true. The same sampling decision is maintained for the entire response stream of a request, rather than sampling each SSE network chunk independently.</p><p>If this field is omitted during modification, the original value is retained.</p>
	ResponseSamplingRate *float64 `json:"ResponseSamplingRate,omitnil,omitempty" name:"ResponseSamplingRate"`
}

type CustomGuardrailHit struct {
	// <p>Business gateway request ID. This is not the RequestId of the current TencentCloud API response. Multiple moderation records may be generated for the same streaming business request.</p>
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`

	// <p>Unix timestamp of the moderation record in milliseconds. Note that the StartTime/EndTime query parameters are in seconds.</p>
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Policy ID.</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>Policy name.</p>
	PolicyName *string `json:"PolicyName,omitnil,omitempty" name:"PolicyName"`

	// <p>Business resource type.</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Business resource ID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Kong Route ID</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>Business protocol.</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>Moderation direction: request or response.</p>
	Direction *string `json:"Direction,omitnil,omitempty" name:"Direction"`

	// <p>Indicates whether it is streaming review.</p>
	Streaming *bool `json:"Streaming,omitnil,omitempty" name:"Streaming"`

	// <p>Indicates whether this moderation unit is marked as the final unit. It is not the basis for determining whether a match occurs or whether the connection ends normally.</p>
	Final *bool `json:"Final,omitnil,omitempty" name:"Final"`

	// <p>Normalized moderation decision, which can be allow, block, replace, or error. It is not an arbitrary value of the original custom field. In observe mode, hit decisions can still be recorded.</p>
	Decision *string `json:"Decision,omitnil,omitempty" name:"Decision"`

	// <p>Policy configuration action.</p>
	ConfiguredAction *string `json:"ConfiguredAction,omitnil,omitempty" name:"ConfiguredAction"`

	// <p>Policy processing result of this moderation record, such as allow, block, replace, or error. It must be analyzed together with Decision, ConfiguredAction, and ErrorCode. The record does not mean that the client has successfully received all responses.</p>
	EffectiveAction *string `json:"EffectiveAction,omitnil,omitempty" name:"EffectiveAction"`

	// <p>Whether the content is rewritten.</p>
	Rewritten *bool `json:"Rewritten,omitnil,omitempty" name:"Rewritten"`

	// <p>Whether the request or response is blocked.</p>
	Blocked *bool `json:"Blocked,omitnil,omitempty" name:"Blocked"`

	// <p>Indicates whether this moderation record is degraded due to fail-open. If true, the content cannot be considered as having passed moderation.</p>
	Downgraded *bool `json:"Downgraded,omitnil,omitempty" name:"Downgraded"`

	// <p>HTTP status code of the review service.</p>
	ProviderStatusCode *int64 `json:"ProviderStatusCode,omitnil,omitempty" name:"ProviderStatusCode"`

	// <p>Duration of this review call, in milliseconds, which can include decimals. It is not the total model request duration or the client's time to first token.</p>
	LatencyMs *float64 `json:"LatencyMs,omitnil,omitempty" name:"LatencyMs"`

	// <p>Stable error code.</p>
	ErrorCode *string `json:"ErrorCode,omitnil,omitempty" name:"ErrorCode"`

	// <p>Review reason or error summary.</p>
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`
}

type CustomGuardrailHitFilter struct {
	// <p>Supports PolicyId, Direction, Decision, EffectiveAction, ResourceType, ResourceId, Protocol, RouteId, RequestId, and ErrorCode. Direction uses request/response. Protocol should use the protocol name in the actual moderation log, such as mcp-streamable-http.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Each filter item supports only one non-empty string value. Multiple values within the same item are not supported for OR. Different filter items are ANDed.</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type CustomGuardrailPolicy struct {
	// <p>Policy ID.</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>Policy name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Policy description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Expected enablement status of the policy. To check whether it actually takes effect, check EffectiveEnabled and SyncStatus.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Current control plane calculated value. It is true when Enabled=true and SyncStatus=synced. It does not mean that a real service request has passed review, nor does it replace DP synchronization/link verification.</p>
	EffectiveEnabled *bool `json:"EffectiveEnabled,omitnil,omitempty" name:"EffectiveEnabled"`

	// <p>Review service configuration.</p>
	ServiceConfig *CustomGuardrailServiceConfig `json:"ServiceConfig,omitnil,omitempty" name:"ServiceConfig"`

	// <p>Desensitized view for review engine authentication. Only the authentication type, Header name, and key existence status are returned. ApiKey is not returned.</p>
	AuthConfig *CustomGuardrailAuthConfig `json:"AuthConfig,omitnil,omitempty" name:"AuthConfig"`

	// <p>Review response determination configuration.</p>
	DecisionConfig *CustomGuardrailDecisionConfig `json:"DecisionConfig,omitnil,omitempty" name:"DecisionConfig"`

	// <p>Processing action configuration.</p>
	BehaviorConfig *CustomGuardrailBehaviorConfig `json:"BehaviorConfig,omitnil,omitempty" name:"BehaviorConfig"`

	// <p>Filtering and sampling configuration.</p>
	FilterConfig *CustomGuardrailFilterConfig `json:"FilterConfig,omitnil,omitempty" name:"FilterConfig"`

	// <p>Effective scope.</p>
	Scope *CustomGuardrailScope `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Binding and plugin projection information from the business resource to Kong Route. One business resource may correspond to multiple Routes.</p>
	Bindings []*CustomGuardrailPolicyBinding `json:"Bindings,omitnil,omitempty" name:"Bindings"`

	// <p>Synchronization status. pending: pending synchronization. synced: this configuration synchronization is completed. partial: some resources failed. failed: failed. This field needs to be used together with FailedResources/SyncError. synced does not mean that end-to-end service verification is completed for all data plane instances.</p>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`

	// <p>Summary of configuration synchronization errors. This field may be omitted if there are no errors.</p>
	SyncError *string `json:"SyncError,omitnil,omitempty" name:"SyncError"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Last modification time.</p>
	ModificationTime *string `json:"ModificationTime,omitnil,omitempty" name:"ModificationTime"`
}

type CustomGuardrailPolicyBinding struct {
	// <p>Business resource type.</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Business resource ID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Business resource name.</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>Resource access path.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>Data plane parsing protocol.</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>Underlying Kong Route ID.</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>ID of the cngw-ai-custom-guardrail plugin instance bound to the Route. This field may not exist if the plugin is not projected, disabled, or fails to synchronize.</p>
	PluginId *string `json:"PluginId,omitnil,omitempty" name:"PluginId"`

	// <p>Synchronization status. pending: pending synchronization. synced: this configuration synchronization is completed. partial: some resources failed. failed: failed. This field needs to be used together with FailedResources/SyncError. synced does not mean that end-to-end service verification is completed for all data plane instances.</p>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`

	// <p>Summary of the last synchronization error.</p>
	SyncError *string `json:"SyncError,omitnil,omitempty" name:"SyncError"`
}

type CustomGuardrailPolicyFilter struct {
	// <p>Filter fields: Enabled, Direction, HandleAction, BindType, and SyncStatus. Names are case-sensitive. Direction uses input/output/both.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>At least one string value. Within the same filter item, multiple values are ORed; different filter items are ANDed. For example, the value of Enabled is the string "true", not a boolean.</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type CustomGuardrailResourceRef struct {
	// <p>Business resource type to be reviewed: model_api (Model API); mcp_server (MCP Server, currently supporting Streamable HTTP); agent_api (Agent API, currently supporting A2A).</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>ID of the managed business resource of the above type. It can be obtained from DescribeAIGWCustomGuardrailBindableResources. It is neither the review engine ServiceId nor the Kong RouteId. Use the ID returned by the API as is.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type CustomGuardrailResourceRefInput struct {
	// <p>Business resource type to be reviewed: model_api (Model API); mcp_server (MCP Server, currently supporting Streamable HTTP); agent_api (Agent API, currently supporting A2A).</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>ID of the managed business resource of the above type. It can be obtained from DescribeAIGWCustomGuardrailBindableResources. It is neither the review engine ServiceId nor the Kong RouteId. Use the ID returned by the API as is.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type CustomGuardrailScope struct {
	// <p>Binding method: resource explicitly specifies the business resource; global covers the currently supported business resources in the gateway, is associated by the platform to its Kong Route, and coordinates binding as supported resources change. It does not create an independent Kong global plugin. The same Route cannot be occupied by multiple custom guardrail policies at the same time.</p>
	BindType *string `json:"BindType,omitnil,omitempty" name:"BindType"`

	// <p>Required when BindType=resource. 1 to 200 resources. The ResourceType/ResourceId combination must not be duplicated. When BindType=global, do not specify resources or pass []. When Scope is passed in Modify, the entire scope is replaced, not incrementally appended. Dify/Custom Agent and Legacy SSE MCP are not included for now.</p>
	Resources []*CustomGuardrailResourceRef `json:"Resources,omitnil,omitempty" name:"Resources"`
}

type CustomGuardrailScopeInput struct {
	// <p>Binding method: resource explicitly specifies the business resource; global covers the currently supported business resources in the gateway, is associated by the platform to its Kong Route, and coordinates binding as supported resources change. It does not create an independent Kong global plugin. The same Route cannot be occupied by multiple custom guardrail policies at the same time.</p>
	BindType *string `json:"BindType,omitnil,omitempty" name:"BindType"`

	// <p>Required when BindType=resource. 1 to 200 resources. The ResourceType/ResourceId combination must not be duplicated. When BindType=global, do not specify resources or pass []. When Scope is passed in Modify, the entire scope is replaced, not incrementally appended. Dify/Custom Agent and Legacy SSE MCP are not included for now.</p>
	Resources []*CustomGuardrailResourceRefInput `json:"Resources,omitnil,omitempty" name:"Resources"`
}

type CustomGuardrailServiceConfig struct {
	// <p>Source of the moderation service address: manual means manually entering a complete URL, and service means referencing a Kong Service in gateway service management. The two options are mutually exclusive. You must explicitly pass this parameter as required by the API when creating.</p>
	AddressMode *string `json:"AddressMode,omitnil,omitempty" name:"AddressMode"`

	// <p>Required when AddressMode=service. Enter the Kong Service ID corresponding to the moderation engine, not the ID of the model API, MCP Server, or Agent API being moderated. The moderation URL is constructed based on the protocol, host, port, and path of this service. The URL is requested directly, not through the gateway Route of this service, and does not automatically inherit its Route plugins or business authentication. Do not enter this parameter in manual mode.</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>Required when AddressMode=manual. The complete HTTP/HTTPS URL that the moderation engine accepts POST requests on, for example, https://audit.example.com/v2/audit. The path is subject to the actual engine and will not be automatically appended with /v2/audit. Do not enter this parameter in service mode. Enter the URL as plain text, not as a Markdown link.</p>
	Endpoint *string `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// <p>Indicates whether to verify the HTTPS certificate of the moderation engine. Default value upon creation: true. This only affects moderation HTTP calls, not the TLS settings for client access to the gateway.</p>
	SSLVerify *bool `json:"SSLVerify,omitnil,omitempty" name:"SSLVerify"`

	// <p>Indicates whether to include the complete Query string of the original business request in the moderation request body. Default value upon creation: false. If enabled, credentials or personal information in the Query string may be sent to the moderation service. Ensure that the receiving party is trusted. This is not a switch for the Query string of the moderation service URL itself.</p>
	QueryPassthroughEnabled *bool `json:"QueryPassthroughEnabled,omitnil,omitempty" name:"QueryPassthroughEnabled"`

	// <p>Names of original HTTP headers that are allowed to be additionally written into the moderation request body. Up to 64 entries, each up to 128 bytes. Names are case-insensitive. Default value: []. Built-in reserved headers include content-type, accept, mcp-protocol-version, and a2a-version. Restricted headers such as Authorization, Cookie, API Key, MCP session identifiers, and internal Relay headers will not be allowed even if added to this list. Use AuthConfig for authentication of the moderation service itself.</p>
	HeaderAllowList []*string `json:"HeaderAllowList,omitnil,omitempty" name:"HeaderAllowList"`
}

type CustomGuardrailServiceConfigInput struct {
	// <p>Source of the moderation service address. You must explicitly select service (existing service) or manual (manual URL). It cannot be omitted, empty, or null. If service is selected, ServiceId is required. If manual is selected, Endpoint is required. The two address types are mutually exclusive.</p>
	AddressMode *string `json:"AddressMode,omitnil,omitempty" name:"AddressMode"`

	// <p>Required when AddressMode=service. Enter the Kong Service ID corresponding to the moderation engine, not the ID of the model API, MCP Server, or Agent API being moderated. The moderation URL is constructed based on the protocol, host, port, and path of this service. The URL is requested directly, not through the gateway Route of this service, and does not automatically inherit its Route plugins or business authentication. Do not enter this parameter in manual mode.</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>Required when AddressMode=manual. The complete HTTP/HTTPS URL that the moderation engine accepts POST requests on, for example, https://audit.example.com/v2/audit. The path is subject to the actual engine and will not be automatically appended with /v2/audit. Do not enter this parameter in service mode. Enter the URL as plain text, not as a Markdown link.</p>
	Endpoint *string `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// <p>Indicates whether to verify the HTTPS certificate of the moderation engine. Default value upon creation: true. This only affects moderation HTTP calls, not the TLS settings for client access to the gateway.</p>
	SSLVerify *bool `json:"SSLVerify,omitnil,omitempty" name:"SSLVerify"`

	// <p>Indicates whether to include the complete Query string of the original business request in the moderation request body. Default value upon creation: false. If enabled, credentials or personal information in the Query string may be sent to the moderation service. Ensure that the receiving party is trusted. This is not a switch for the Query string of the moderation service URL itself.</p>
	QueryPassthroughEnabled *bool `json:"QueryPassthroughEnabled,omitnil,omitempty" name:"QueryPassthroughEnabled"`

	// <p>Names of original HTTP headers that are allowed to be additionally written into the moderation request body. Up to 64 entries, each up to 128 bytes. Names are case-insensitive. Default value: []. Built-in reserved headers include content-type, accept, mcp-protocol-version, and a2a-version. Restricted headers such as Authorization, Cookie, API Key, MCP session identifiers, and internal Relay headers will not be allowed even if added to this list. Use AuthConfig for authentication of the moderation service itself.</p>
	HeaderAllowList []*string `json:"HeaderAllowList,omitnil,omitempty" name:"HeaderAllowList"`
}

type CustomGuardrailServiceConfigPatch struct {
	// <p>Partial update: If this field is omitted, the original value is retained. If explicitly specified, it must meet the enum and conditional required constraints. Source of the moderation service address. You must explicitly select service (existing service) or manual (manual URL). It cannot be omitted, empty, or null. If service is selected, ServiceId is required. If manual is selected, Endpoint is required. The two address types are mutually exclusive.</p>
	AddressMode *string `json:"AddressMode,omitnil,omitempty" name:"AddressMode"`

	// <p>Required when AddressMode=service. Enter the Kong Service ID corresponding to the moderation engine, not the ID of the model API, MCP Server, or Agent API being moderated. The moderation URL is constructed based on the protocol, host, port, and path of this service. The URL is requested directly, not through the gateway Route of this service, and does not automatically inherit its Route plugins or business authentication. Do not enter this parameter in manual mode.</p><p>If this field is omitted during modification, the original value is retained.</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>Required when AddressMode=manual. The complete HTTP/HTTPS URL that the moderation engine accepts POST requests on, for example, https://audit.example.com/v2/audit. The path is subject to the actual engine and will not be automatically appended with /v2/audit. Do not enter this parameter in service mode. Enter the URL as plain text, not as a Markdown link.</p><p>If this field is omitted during modification, the original value is retained.</p>
	Endpoint *string `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// <p>Indicates whether to verify the HTTPS certificate of the moderation engine. Default value upon creation: true. This only affects moderation HTTP calls, not the TLS settings for client access to the gateway.</p><p>If this field is omitted during modification, the original value is retained.</p>
	SSLVerify *bool `json:"SSLVerify,omitnil,omitempty" name:"SSLVerify"`

	// <p>Indicates whether to include the complete Query string of the original business request in the moderation request body. Default value upon creation: false. If enabled, credentials or personal information in the Query string may be sent to the moderation service. Ensure that the receiving party is trusted. This is not a switch for the Query string of the moderation service URL itself.</p><p>If this field is omitted during modification, the original value is retained.</p>
	QueryPassthroughEnabled *bool `json:"QueryPassthroughEnabled,omitnil,omitempty" name:"QueryPassthroughEnabled"`

	// <p>Names of original HTTP headers that are allowed to be additionally written into the moderation request body. Up to 64 entries, each up to 128 bytes. Names are case-insensitive. Default value: []. Built-in reserved headers include content-type, accept, mcp-protocol-version, and a2a-version. Restricted headers such as Authorization, Cookie, API Key, MCP session identifiers, and internal Relay headers will not be allowed even if added to this list. Use AuthConfig for authentication of the moderation service itself.</p><p>If this field is omitted during modification, the original value is retained.</p>
	HeaderAllowList []*string `json:"HeaderAllowList,omitnil,omitempty" name:"HeaderAllowList"`
}

type CustomGuardrailSyncFailure struct {
	// <p>Resource type. If the error is at the policy level, this value is policy.</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Resource ID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Underlying Kong Route ID.</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>Error summary.</p>
	Error *string `json:"Error,omitnil,omitempty" name:"Error"`
}

type DefaultKongRoute struct {
	// <p>Service name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Service ID.</p>
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>HTTP Method</p>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>Http Path</p>
	Paths []*string `json:"Paths,omitnil,omitempty" name:"Paths"`
}

// Predefined struct for user
type DeleteAIGWCustomGuardrailPolicyRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Policy ID.</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`
}

type DeleteAIGWCustomGuardrailPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Policy ID.</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`
}

func (r *DeleteAIGWCustomGuardrailPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAIGWCustomGuardrailPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "PolicyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAIGWCustomGuardrailPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAIGWCustomGuardrailPolicyResponseParams struct {
	// <p>API business result, located in Response.Result of the complete TencentCloud API response. Even if Success is present, it must be determined separately. Response.RequestId is the identifier of this TencentCloud API request.</p>
	Result *DeleteAIGWCustomGuardrailPolicyResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAIGWCustomGuardrailPolicyResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAIGWCustomGuardrailPolicyResponseParams `json:"Response"`
}

func (r *DeleteAIGWCustomGuardrailPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAIGWCustomGuardrailPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteAIGWCustomGuardrailPolicyResult struct {
	// <p>Whether plugin projection cleanup is completed and the policy is deleted. If false, the policy is retained for retry, and FailedResources should be checked.</p>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`

	// <p>Business resources that failed projection cleanup.</p>
	FailedResources []*CustomGuardrailSyncFailure `json:"FailedResources,omitnil,omitempty" name:"FailedResources"`
}

// Predefined struct for user
type DeleteAIGWLLMCustomModelRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Custom model ID. It starts with cm- and the rest can only contain letters, digits, hyphens (-), underscores (_), and periods (.), and it must belong to this instance. The ID returned by the create API is cm- plus 8 hexadecimal characters.</p>
	CustomModelId *string `json:"CustomModelId,omitnil,omitempty" name:"CustomModelId"`
}

type DeleteAIGWLLMCustomModelRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Custom model ID. It starts with cm- and the rest can only contain letters, digits, hyphens (-), underscores (_), and periods (.), and it must belong to this instance. The ID returned by the create API is cm- plus 8 hexadecimal characters.</p>
	CustomModelId *string `json:"CustomModelId,omitnil,omitempty" name:"CustomModelId"`
}

func (r *DeleteAIGWLLMCustomModelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAIGWLLMCustomModelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "CustomModelId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAIGWLLMCustomModelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAIGWLLMCustomModelResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAIGWLLMCustomModelResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAIGWLLMCustomModelResponseParams `json:"Response"`
}

func (r *DeleteAIGWLLMCustomModelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAIGWLLMCustomModelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAIGWMAGRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MAG ID</p>
	MagId *string `json:"MagId,omitnil,omitempty" name:"MagId"`
}

type DeleteAIGWMAGRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MAG ID</p>
	MagId *string `json:"MagId,omitnil,omitempty" name:"MagId"`
}

func (r *DeleteAIGWMAGRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAIGWMAGRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "MagId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAIGWMAGRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAIGWMAGResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAIGWMAGResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAIGWMAGResponseParams `json:"Response"`
}

func (r *DeleteAIGWMAGResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAIGWMAGResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayAIQuotaRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Quota id.</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type DeleteCloudNativeAPIGatewayAIQuotaRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Quota id.</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DeleteCloudNativeAPIGatewayAIQuotaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayAIQuotaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayAIQuotaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayAIQuotaResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayAIQuotaResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayAIQuotaResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayAIQuotaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayAIQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayAIServiceSourceRequestParams struct {
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Service source id.</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>Service source type.</p><p>Enumeration values:</p><ul><li>Registry: Common registry</li><li>MCPRegistry: MCP registry</li><li>DNS: Domain name service</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
}

type DeleteCloudNativeAPIGatewayAIServiceSourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Service source id.</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>Service source type.</p><p>Enumeration values:</p><ul><li>Registry: Common registry</li><li>MCPRegistry: MCP registry</li><li>DNS: Domain name service</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
}

func (r *DeleteCloudNativeAPIGatewayAIServiceSourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayAIServiceSourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SourceId")
	delete(f, "SourceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayAIServiceSourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayAIServiceSourceResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayAIServiceSourceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayAIServiceSourceResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayAIServiceSourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayAIServiceSourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayConsumerGroupRequestParams struct {
	// Gateway instance ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Consumer group ID.
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>Call business source. Valid values: Legacy and CustomOrganization. If omitted or an empty string, Legacy is used. Legacy retains the original behavior. CustomOrganization is used for custom organization structures. This field does not replace authentication, does not change resource ownership, and does not override RequestSource. The source is stored in the request content of the operation record.</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`
}

type DeleteCloudNativeAPIGatewayConsumerGroupRequest struct {
	*tchttp.BaseRequest
	
	// Gateway instance ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Consumer group ID.
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>Call business source. Valid values: Legacy and CustomOrganization. If omitted or an empty string, Legacy is used. Legacy retains the original behavior. CustomOrganization is used for custom organization structures. This field does not replace authentication, does not change resource ownership, and does not override RequestSource. The source is stored in the request content of the operation record.</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`
}

func (r *DeleteCloudNativeAPIGatewayConsumerGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayConsumerGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerGroupId")
	delete(f, "OperationSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayConsumerGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayConsumerGroupResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayConsumerGroupResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayConsumerGroupResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayConsumerGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayConsumerGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayConsumerRequestParams struct {
	// Gateway instance ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Consumer ID.
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>Call business source. Valid values: Legacy and CustomOrganization. If omitted or an empty string, Legacy is used. Legacy retains the original behavior. CustomOrganization is used for custom organization structures. This field does not replace authentication, does not change resource ownership, and does not override RequestSource. The source is stored in the request content of the operation record.</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`
}

type DeleteCloudNativeAPIGatewayConsumerRequest struct {
	*tchttp.BaseRequest
	
	// Gateway instance ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Consumer ID.
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>Call business source. Valid values: Legacy and CustomOrganization. If omitted or an empty string, Legacy is used. Legacy retains the original behavior. CustomOrganization is used for custom organization structures. This field does not replace authentication, does not change resource ownership, and does not override RequestSource. The source is stored in the request content of the operation record.</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`
}

func (r *DeleteCloudNativeAPIGatewayConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerId")
	delete(f, "OperationSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayConsumerResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayConsumerResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayConsumerResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayIPRestrictionRequestParams struct {
	// Gateway ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// id of the route or service.
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// Type of the resource bound to the access control plugin: route|service.
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
}

type DeleteCloudNativeAPIGatewayIPRestrictionRequest struct {
	*tchttp.BaseRequest
	
	// Gateway ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// id of the route or service.
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// Type of the resource bound to the access control plugin: route|service.
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
}

func (r *DeleteCloudNativeAPIGatewayIPRestrictionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayIPRestrictionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SourceId")
	delete(f, "SourceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayIPRestrictionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayIPRestrictionResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayIPRestrictionResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayIPRestrictionResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayIPRestrictionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayIPRestrictionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayLLMCacheRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>ModelAPI: model API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Resource ID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type DeleteCloudNativeAPIGatewayLLMCacheRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>ModelAPI: model API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Resource ID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *DeleteCloudNativeAPIGatewayLLMCacheRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMCacheRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayLLMCacheRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayLLMCacheResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayLLMCacheResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayLLMCacheResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayLLMCacheResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMCacheResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayLLMModelAPIRequestParams struct {
	// Gateway ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// ModelAPI ID, which is a globally unique identifier.
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`
}

type DeleteCloudNativeAPIGatewayLLMModelAPIRequest struct {
	*tchttp.BaseRequest
	
	// Gateway ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// ModelAPI ID, which is a globally unique identifier.
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`
}

func (r *DeleteCloudNativeAPIGatewayLLMModelAPIRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMModelAPIRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelAPIId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayLLMModelAPIRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayLLMModelAPIResponseParams struct {
	// <p>Whether it is successful.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayLLMModelAPIResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayLLMModelAPIResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayLLMModelAPIResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMModelAPIResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayLLMModelPriceRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Model price ID.</p>
	//
	// Deprecated: Id is deprecated.
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>Model unit price configuration UUID.</p>
	ModelPriceId *string `json:"ModelPriceId,omitnil,omitempty" name:"ModelPriceId"`
}

type DeleteCloudNativeAPIGatewayLLMModelPriceRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Model price ID.</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>Model unit price configuration UUID.</p>
	ModelPriceId *string `json:"ModelPriceId,omitnil,omitempty" name:"ModelPriceId"`
}

func (r *DeleteCloudNativeAPIGatewayLLMModelPriceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMModelPriceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	delete(f, "ModelPriceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayLLMModelPriceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayLLMModelPriceResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayLLMModelPriceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayLLMModelPriceResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayLLMModelPriceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMModelPriceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayLLMModelServiceRequestParams struct {
	// Gateway ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// ModelService ID, which is a globally unique identifier.
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`
}

type DeleteCloudNativeAPIGatewayLLMModelServiceRequest struct {
	*tchttp.BaseRequest
	
	// Gateway ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// ModelService ID, which is a globally unique identifier.
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`
}

func (r *DeleteCloudNativeAPIGatewayLLMModelServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMModelServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelServiceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayLLMModelServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayLLMModelServiceResponseParams struct {
	// <p>Whether it is successful.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayLLMModelServiceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayLLMModelServiceResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayLLMModelServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMModelServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayMCPRouteRequestParams struct {
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Route ID.</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

type DeleteCloudNativeAPIGatewayMCPRouteRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Route ID.</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

func (r *DeleteCloudNativeAPIGatewayMCPRouteRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPRouteRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "RouteId")
	delete(f, "ServerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayMCPRouteRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayMCPRouteResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayMCPRouteResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayMCPRouteResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayMCPRouteResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPRouteResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayMCPServerRequestParams struct {
	// <p>Cloud Native Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service ID.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

type DeleteCloudNativeAPIGatewayMCPServerRequest struct {
	*tchttp.BaseRequest
	
	// <p>Cloud Native Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service ID.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

func (r *DeleteCloudNativeAPIGatewayMCPServerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPServerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayMCPServerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayMCPServerResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayMCPServerResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayMCPServerResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayMCPServerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPServerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayMCPToolRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>MCP service id.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

type DeleteCloudNativeAPIGatewayMCPToolRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>MCP service id.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

func (r *DeleteCloudNativeAPIGatewayMCPToolRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPToolRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ToolId")
	delete(f, "ServerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayMCPToolRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayMCPToolResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayMCPToolResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayMCPToolResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayMCPToolResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPToolResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayMCPToolVersionRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>mcp tool version.</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

type DeleteCloudNativeAPIGatewayMCPToolVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>mcp tool version.</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

func (r *DeleteCloudNativeAPIGatewayMCPToolVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPToolVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ToolId")
	delete(f, "ToolVersion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayMCPToolVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayMCPToolVersionResponseParams struct {
	// <p>Result of deleting the mcp tool version.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayMCPToolVersionResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayMCPToolVersionResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayMCPToolVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPToolVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewaySecretKeyRequestParams struct {
	// Gateway ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Key id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

type DeleteCloudNativeAPIGatewaySecretKeyRequest struct {
	*tchttp.BaseRequest
	
	// Gateway ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Key id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

func (r *DeleteCloudNativeAPIGatewaySecretKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewaySecretKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SecretKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewaySecretKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewaySecretKeyResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewaySecretKeyResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewaySecretKeyResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewaySecretKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewaySecretKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWConsumerGroupAIQuotaAllocationRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Organization UUID of the current consumer group, which is the same as ResourceId of the quota with ResourceType=ConsumerGroup.</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>Quota type: RequestCount, TotalToken, Cost.</p>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>Quota period: Day, Week, Month, Year, or Unlimit (not reset by period; does not mean unlimited quota).</p>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`
}

type DescribeAIGWConsumerGroupAIQuotaAllocationRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Organization UUID of the current consumer group, which is the same as ResourceId of the quota with ResourceType=ConsumerGroup.</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>Quota type: RequestCount, TotalToken, Cost.</p>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>Quota period: Day, Week, Month, Year, or Unlimit (not reset by period; does not mean unlimited quota).</p>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`
}

func (r *DescribeAIGWConsumerGroupAIQuotaAllocationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWConsumerGroupAIQuotaAllocationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerGroupId")
	delete(f, "QuotaType")
	delete(f, "PeriodUnit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWConsumerGroupAIQuotaAllocationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWConsumerGroupAIQuotaAllocationResponseParams struct {
	// <p>Result of querying quota allocation suggestions for consumer groups.</p>
	Result *AIGWConsumerGroupAIQuotaAllocationResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWConsumerGroupAIQuotaAllocationResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWConsumerGroupAIQuotaAllocationResponseParams `json:"Response"`
}

func (r *DescribeAIGWConsumerGroupAIQuotaAllocationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWConsumerGroupAIQuotaAllocationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWConsumerGroupAIQuotaListRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Organization UUID of the current consumer group, which is the same as ResourceId of the quota with ResourceType=ConsumerGroup.</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>Relationship scope. CurrentAndAncestors: the current group and all ancestors reachable along parent edges. DescendantsAndDirectConsumers: all descendant groups reachable along child edges, and all direct consumers of the current group that exist and are not soft-deleted, excluding members of descendant groups. Neither custom nor synchronized organizations are filtered by IsPrimary. Duplicate resources are deduplicated by type and UUID.</p>
	RelationType *string `json:"RelationType,omitnil,omitempty" name:"RelationType"`

	// <p>Number of rules per page. This parameter is required. Value range: 1–100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Optional. Valid values: RequestCount, TotalToken, Cost. If omitted, all types are queried.</p>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>Quota period: Day, Week, Month, Year, or Unlimit (not reset by period; does not mean unlimited quota). Optional. If omitted, all periods are queried.</p>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>Filter by alarm level. Optional. Valid values: Normal, Warning, NearLimit, Exceeded. Up to 4 items. This only filters the list and does not affect the full-range AlarmStatistics.</p>
	AlarmLevels []*string `json:"AlarmLevels,omitnil,omitempty" name:"AlarmLevels"`

	// <p>Pagination offset. Optional. Default value: 0. The value cannot be less than 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeAIGWConsumerGroupAIQuotaListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Organization UUID of the current consumer group, which is the same as ResourceId of the quota with ResourceType=ConsumerGroup.</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>Relationship scope. CurrentAndAncestors: the current group and all ancestors reachable along parent edges. DescendantsAndDirectConsumers: all descendant groups reachable along child edges, and all direct consumers of the current group that exist and are not soft-deleted, excluding members of descendant groups. Neither custom nor synchronized organizations are filtered by IsPrimary. Duplicate resources are deduplicated by type and UUID.</p>
	RelationType *string `json:"RelationType,omitnil,omitempty" name:"RelationType"`

	// <p>Number of rules per page. This parameter is required. Value range: 1–100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Optional. Valid values: RequestCount, TotalToken, Cost. If omitted, all types are queried.</p>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>Quota period: Day, Week, Month, Year, or Unlimit (not reset by period; does not mean unlimited quota). Optional. If omitted, all periods are queried.</p>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>Filter by alarm level. Optional. Valid values: Normal, Warning, NearLimit, Exceeded. Up to 4 items. This only filters the list and does not affect the full-range AlarmStatistics.</p>
	AlarmLevels []*string `json:"AlarmLevels,omitnil,omitempty" name:"AlarmLevels"`

	// <p>Pagination offset. Optional. Default value: 0. The value cannot be less than 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeAIGWConsumerGroupAIQuotaListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWConsumerGroupAIQuotaListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerGroupId")
	delete(f, "RelationType")
	delete(f, "Limit")
	delete(f, "QuotaType")
	delete(f, "PeriodUnit")
	delete(f, "AlarmLevels")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWConsumerGroupAIQuotaListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWConsumerGroupAIQuotaListResponseParams struct {
	// <p>Result of querying the quota list associated with consumer groups.</p>
	Result *AIGWConsumerGroupAIQuotaListResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWConsumerGroupAIQuotaListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWConsumerGroupAIQuotaListResponseParams `json:"Response"`
}

func (r *DescribeAIGWConsumerGroupAIQuotaListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWConsumerGroupAIQuotaListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailBindableResourcesRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Resource type: model_api, mcp_server, or agent_api.</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Current policy ID, used to exclude its own occupation.</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>Fuzzy search by resource name or path.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Pagination offset. Minimum value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Number of items per page. Value range: 1–100. Default value: 20.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeAIGWCustomGuardrailBindableResourcesRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Resource type: model_api, mcp_server, or agent_api.</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Current policy ID, used to exclude its own occupation.</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>Fuzzy search by resource name or path.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Pagination offset. Minimum value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Number of items per page. Value range: 1–100. Default value: 20.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeAIGWCustomGuardrailBindableResourcesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailBindableResourcesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "PolicyId")
	delete(f, "Keyword")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWCustomGuardrailBindableResourcesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailBindableResourcesResponseParams struct {
	// <p>API business result, located in Response.Result of the complete TencentCloud API response. Even if Success is present, it must be determined separately. Response.RequestId is the identifier of this TencentCloud API request.</p>
	Result *DescribeAIGWCustomGuardrailBindableResourcesResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWCustomGuardrailBindableResourcesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWCustomGuardrailBindableResourcesResponseParams `json:"Response"`
}

func (r *DescribeAIGWCustomGuardrailBindableResourcesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailBindableResourcesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAIGWCustomGuardrailBindableResourcesResult struct {
	// <p>Total number of resources that meet the criteria.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>List of bindable resources.</p>
	DataList []*CustomGuardrailBindableResource `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailCapabilitiesRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`
}

type DescribeAIGWCustomGuardrailCapabilitiesRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`
}

func (r *DescribeAIGWCustomGuardrailCapabilitiesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailCapabilitiesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWCustomGuardrailCapabilitiesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailCapabilitiesResponseParams struct {
	// <p>API business result, located in Response.Result of the complete TencentCloud API response. Even if Success is present, it must be determined separately. Response.RequestId is the identifier of this TencentCloud API request.</p>
	Result *DescribeAIGWCustomGuardrailCapabilitiesResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWCustomGuardrailCapabilitiesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWCustomGuardrailCapabilitiesResponseParams `json:"Response"`
}

func (r *DescribeAIGWCustomGuardrailCapabilitiesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailCapabilitiesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAIGWCustomGuardrailCapabilitiesResult struct {
	// <p>Minimum gateway version that supports this capability. Currently, it is 3.9.6.</p>
	MinGatewayVersion *string `json:"MinGatewayVersion,omitnil,omitempty" name:"MinGatewayVersion"`

	// <p>Business resource types that can be bound.</p>
	SupportedResourceTypes []*string `json:"SupportedResourceTypes,omitnil,omitempty" name:"SupportedResourceTypes"`

	// <p>Protocol categories that the current control plane allows to bind, subject to the returned values. It does not mean that every protocol variant is available. Dify, Custom Agent, and Legacy SSE MCP are not open currently.</p>
	SupportedProtocols []*string `json:"SupportedProtocols,omitnil,omitempty" name:"SupportedProtocols"`

	// <p>Audit directions that can be configured currently. Valid values: input and both.</p>
	SupportedDirections []*string `json:"SupportedDirections,omitnil,omitempty" name:"SupportedDirections"`

	// <p>Indicates whether streaming request and response review is supported.</p>
	SupportsStreaming *bool `json:"SupportsStreaming,omitnil,omitempty" name:"SupportsStreaming"`

	// <p>Indicates whether custom review response field mapping is supported.</p>
	SupportsFieldMapping *bool `json:"SupportsFieldMapping,omitnil,omitempty" name:"SupportsFieldMapping"`

	// <p>Default system block message.</p>
	DefaultBlockMessage *string `json:"DefaultBlockMessage,omitnil,omitempty" name:"DefaultBlockMessage"`

	// <p>Maximum characters of the block message.</p>
	MaxBlockMessageLength *int64 `json:"MaxBlockMessageLength,omitnil,omitempty" name:"MaxBlockMessageLength"`

	// <p>Capability limits/default values published by the control plane. They are not configuration objects that can be modified in the current request, nor are they values read from each DP in real time. Window size, concurrent review count, and other parameters are not exposed as policy API input parameters.</p>
	Limits *CustomGuardrailCapabilityLimits `json:"Limits,omitnil,omitempty" name:"Limits"`
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailHitsRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Query start time, Unix timestamp in seconds.</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Query end time, Unix timestamp in seconds.</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Pagination offset. Minimum value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Number of items per page. Value range: 1–100. Default value: 20.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Filter conditions for audit records.</p>
	Filters []*CustomGuardrailHitFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeAIGWCustomGuardrailHitsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Query start time, Unix timestamp in seconds.</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Query end time, Unix timestamp in seconds.</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Pagination offset. Minimum value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Number of items per page. Value range: 1–100. Default value: 20.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Filter conditions for audit records.</p>
	Filters []*CustomGuardrailHitFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeAIGWCustomGuardrailHitsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailHitsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWCustomGuardrailHitsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailHitsResponseParams struct {
	// <p>API business result, located in Response.Result of the complete TencentCloud API response. Even if Success is present, it must be determined separately. Response.RequestId is the identifier of this TencentCloud API request.</p>
	Result *DescribeAIGWCustomGuardrailHitsResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWCustomGuardrailHitsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWCustomGuardrailHitsResponseParams `json:"Response"`
}

func (r *DescribeAIGWCustomGuardrailHitsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailHitsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAIGWCustomGuardrailHitsResult struct {
	// <p>Total number of audit logs that match the time range and filter conditions, counted before pagination. It is no longer limited to a maximum of 1,000 entries. Abnormal log entries may fail to be parsed as Hits.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Audit records on the current page, in reverse chronological order. Multiple submissions of the same business request generate multiple records, so the number of records cannot be directly treated as the number of business requests.</p>
	Hits []*CustomGuardrailHit `json:"Hits,omitnil,omitempty" name:"Hits"`

	// <p>Compatibility field. The current paginated query returns false. Use Offset, Limit, and TotalCount for pagination. The limit of 1,000 entries applies only to export APIs.</p>
	Truncated *bool `json:"Truncated,omitnil,omitempty" name:"Truncated"`
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailPolicyListRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Number of items per page. Value range: 1–100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Fuzzy search by policy name or description.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Policy filter conditions.</p>
	Filters []*CustomGuardrailPolicyFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Pagination offset. Minimum value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeAIGWCustomGuardrailPolicyListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Number of items per page. Value range: 1–100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Fuzzy search by policy name or description.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Policy filter conditions.</p>
	Filters []*CustomGuardrailPolicyFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Pagination offset. Minimum value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeAIGWCustomGuardrailPolicyListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailPolicyListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Keyword")
	delete(f, "Filters")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWCustomGuardrailPolicyListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailPolicyListResponseParams struct {
	// <p>API business result, located in Response.Result of the complete TencentCloud API response. Even if Success is present, it must be determined separately. Response.RequestId is the identifier of this TencentCloud API request.</p>
	Result *DescribeAIGWCustomGuardrailPolicyListResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWCustomGuardrailPolicyListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWCustomGuardrailPolicyListResponseParams `json:"Response"`
}

func (r *DescribeAIGWCustomGuardrailPolicyListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailPolicyListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAIGWCustomGuardrailPolicyListResult struct {
	// <p>Total number of policies that meet the criteria.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Policy list.</p>
	DataList []*CustomGuardrailPolicy `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailPolicyRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Policy ID.</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`
}

type DescribeAIGWCustomGuardrailPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Policy ID.</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`
}

func (r *DescribeAIGWCustomGuardrailPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "PolicyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWCustomGuardrailPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailPolicyResponseParams struct {
	// <p>API business result, located in Response.Result of the complete TencentCloud API response. Even if Success is present, it must be determined separately. Response.RequestId is the identifier of this TencentCloud API request.</p>
	Result *DescribeAIGWCustomGuardrailPolicyResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWCustomGuardrailPolicyResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWCustomGuardrailPolicyResponseParams `json:"Response"`
}

func (r *DescribeAIGWCustomGuardrailPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAIGWCustomGuardrailPolicyResult struct {
	// <p>Policy ID.</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>Policy name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Policy description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Expected enablement status of the policy. To check whether it actually takes effect, check EffectiveEnabled and SyncStatus.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Current control plane calculated value. It is true when Enabled=true and SyncStatus=synced. It does not mean that a real service request has passed review, nor does it replace DP synchronization/link verification.</p>
	EffectiveEnabled *bool `json:"EffectiveEnabled,omitnil,omitempty" name:"EffectiveEnabled"`

	// <p>Review service configuration.</p>
	ServiceConfig *CustomGuardrailServiceConfig `json:"ServiceConfig,omitnil,omitempty" name:"ServiceConfig"`

	// <p>Desensitized view for review engine authentication. Only the authentication type, Header name, and key existence status are returned. ApiKey is not returned.</p>
	AuthConfig *CustomGuardrailAuthConfig `json:"AuthConfig,omitnil,omitempty" name:"AuthConfig"`

	// <p>Review response determination configuration.</p>
	DecisionConfig *CustomGuardrailDecisionConfig `json:"DecisionConfig,omitnil,omitempty" name:"DecisionConfig"`

	// <p>Processing action configuration.</p>
	BehaviorConfig *CustomGuardrailBehaviorConfig `json:"BehaviorConfig,omitnil,omitempty" name:"BehaviorConfig"`

	// <p>Filtering and sampling configuration.</p>
	FilterConfig *CustomGuardrailFilterConfig `json:"FilterConfig,omitnil,omitempty" name:"FilterConfig"`

	// <p>Effective scope.</p>
	Scope *CustomGuardrailScope `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Binding and plugin projection information from the business resource to Kong Route. One business resource may correspond to multiple Routes.</p>
	Bindings []*CustomGuardrailPolicyBinding `json:"Bindings,omitnil,omitempty" name:"Bindings"`

	// <p>Synchronization status. pending: pending synchronization. synced: this configuration synchronization is completed. partial: some resources failed. failed: failed. This field needs to be used together with FailedResources/SyncError. synced does not mean that end-to-end service verification is completed for all data plane instances.</p>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`

	// <p>Summary of configuration synchronization errors. This field may be omitted if there are no errors.</p>
	SyncError *string `json:"SyncError,omitnil,omitempty" name:"SyncError"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Last modification time.</p>
	ModificationTime *string `json:"ModificationTime,omitnil,omitempty" name:"ModificationTime"`
}

// Predefined struct for user
type DescribeAIGWLLMModelAPIIPRestrictionRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>ModelAPI ID.</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`
}

type DescribeAIGWLLMModelAPIIPRestrictionRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>ModelAPI ID.</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`
}

func (r *DescribeAIGWLLMModelAPIIPRestrictionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWLLMModelAPIIPRestrictionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelAPIId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWLLMModelAPIIPRestrictionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWLLMModelAPIIPRestrictionResponseParams struct {
	// <p>IP allowlist and blocklist configuration.</p>
	Result *AIGWLLMIPRestrictionResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWLLMModelAPIIPRestrictionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWLLMModelAPIIPRestrictionResponseParams `json:"Response"`
}

func (r *DescribeAIGWLLMModelAPIIPRestrictionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWLLMModelAPIIPRestrictionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWLLMModelBillingCatalogsRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Provider type. The maximum length is 64 characters.</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Up to 6 items: Embedding / Rerank / Video / ASR / TTS / Image.</p>
	SceneTypes []*string `json:"SceneTypes,omitnil,omitempty" name:"SceneTypes"`

	// <p>Filters by catalog ID. The maximum length is 64 characters. The new ID is a 32-bit UUID without hyphens.</p>
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// <p>Matches model ID and catalog model display name. The maximum length is 128 characters.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Number of items per page. Default value: 20. Maximum value: 200.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Pagination offset. Default value: 0.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeAIGWLLMModelBillingCatalogsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Provider type. The maximum length is 64 characters.</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Up to 6 items: Embedding / Rerank / Video / ASR / TTS / Image.</p>
	SceneTypes []*string `json:"SceneTypes,omitnil,omitempty" name:"SceneTypes"`

	// <p>Filters by catalog ID. The maximum length is 64 characters. The new ID is a 32-bit UUID without hyphens.</p>
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// <p>Matches model ID and catalog model display name. The maximum length is 128 characters.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Number of items per page. Default value: 20. Maximum value: 200.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Pagination offset. Default value: 0.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeAIGWLLMModelBillingCatalogsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWLLMModelBillingCatalogsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Provider")
	delete(f, "SceneTypes")
	delete(f, "CatalogId")
	delete(f, "Keyword")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWLLMModelBillingCatalogsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWLLMModelBillingCatalogsResponseParams struct {
	// <p>Query result of the model billing catalog.</p>
	Result *AIGWLLMModelBillingCatalogsResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWLLMModelBillingCatalogsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWLLMModelBillingCatalogsResponseParams `json:"Response"`
}

func (r *DescribeAIGWLLMModelBillingCatalogsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWLLMModelBillingCatalogsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWMAGListRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Number of entries per page.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Start position.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Filtering criteria: Supports Name (MAG name) / ModelName (model name, such as gpt-4o) / Provider.</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeAIGWMAGListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Number of entries per page.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Start position.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Filtering criteria: Supports Name (MAG name) / ModelName (model name, such as gpt-4o) / Provider.</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeAIGWMAGListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWMAGListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWMAGListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWMAGListResponseParams struct {
	// <p>Group list.</p>
	Result *AIGWMAGList `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWMAGListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWMAGListResponseParams `json:"Response"`
}

func (r *DescribeAIGWMAGListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWMAGListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWMAGRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MAG ID</p>
	MagId *string `json:"MagId,omitnil,omitempty" name:"MagId"`
}

type DescribeAIGWMAGRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MAG ID</p>
	MagId *string `json:"MagId,omitnil,omitempty" name:"MagId"`
}

func (r *DescribeAIGWMAGRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWMAGRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "MagId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWMAGRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWMAGResponseParams struct {
	// <p>MAG details.</p>
	Result *AIGWMAGDetail `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWMAGResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWMAGResponseParams `json:"Response"`
}

func (r *DescribeAIGWMAGResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWMAGResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCNGWServicesWithRoutesRequestParams struct {
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Number of items in the list.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>List offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Filtering criteria. Multiple filtering criteria are combined with an AND relationship. Supported filters: name and upstreamType.</p>
	Filters []*ListFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeCNGWServicesWithRoutesRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Number of items in the list.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>List offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Filtering criteria. Multiple filtering criteria are combined with an AND relationship. Supported filters: name and upstreamType.</p>
	Filters []*ListFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeCNGWServicesWithRoutesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCNGWServicesWithRoutesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCNGWServicesWithRoutesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCNGWServicesWithRoutesResponseParams struct {
	// <p>Service and route query result.</p>
	Result *KongServiceWithRoutes `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCNGWServicesWithRoutesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCNGWServicesWithRoutesResponseParams `json:"Response"`
}

func (r *DescribeCNGWServicesWithRoutesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCNGWServicesWithRoutesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayAIQuotaListRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Number of items per page.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Start position.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>When ResourceType=User, a case-sensitive literal substring match is performed by user ID, with a maximum length of 128 bytes. Only rules for the specified user are matched. An empty string does not filter. For other principals, the original keyword search is used, with a maximum length of 60 characters.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Filter conditions.</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Quota alert level.</p><p>Enumeration values:</p><ul><li>Normal: Normal</li><li>Warning: Warning</li><li>NearLimit: Near limit</li><li>Exceeded: Limit exceeded</li></ul>
	AlarmLevels []*string `json:"AlarmLevels,omitnil,omitempty" name:"AlarmLevels"`
}

type DescribeCloudNativeAPIGatewayAIQuotaListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Number of items per page.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Start position.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>When ResourceType=User, a case-sensitive literal substring match is performed by user ID, with a maximum length of 128 bytes. Only rules for the specified user are matched. An empty string does not filter. For other principals, the original keyword search is used, with a maximum length of 60 characters.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Filter conditions.</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Quota alert level.</p><p>Enumeration values:</p><ul><li>Normal: Normal</li><li>Warning: Warning</li><li>NearLimit: Near limit</li><li>Exceeded: Limit exceeded</li></ul>
	AlarmLevels []*string `json:"AlarmLevels,omitnil,omitempty" name:"AlarmLevels"`
}

func (r *DescribeCloudNativeAPIGatewayAIQuotaListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayAIQuotaListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Keyword")
	delete(f, "Filters")
	delete(f, "AlarmLevels")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayAIQuotaListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayAIQuotaListResponseParams struct {
	// <p>Quota list.</p>
	Result *AIGWQuotaList `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayAIQuotaListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayAIQuotaListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayAIQuotaListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayAIQuotaListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayAIQuotaRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Quota id.</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type DescribeCloudNativeAPIGatewayAIQuotaRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Quota id.</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DescribeCloudNativeAPIGatewayAIQuotaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayAIQuotaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayAIQuotaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayAIQuotaResponseParams struct {
	// <p>Quota details.</p>
	Result *AIGWQuotaDetail `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayAIQuotaResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayAIQuotaResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayAIQuotaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayAIQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayAIServiceSourceListRequestParams struct {
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Page size.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Pagination offset.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Search keyword.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Filter conditions.</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeCloudNativeAPIGatewayAIServiceSourceListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Page size.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Pagination offset.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Search keyword.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Filter conditions.</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeCloudNativeAPIGatewayAIServiceSourceListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayAIServiceSourceListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Keyword")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayAIServiceSourceListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayAIServiceSourceListResponseParams struct {
	// <p>MCP Server list result.</p>
	Result *CNAPIGwAIServiceSourceList `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayAIServiceSourceListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayAIServiceSourceListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayAIServiceSourceListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayAIServiceSourceListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayConsumerGroupRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Consumer group ID.</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`
}

type DescribeCloudNativeAPIGatewayConsumerGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Consumer group ID.</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`
}

func (r *DescribeCloudNativeAPIGatewayConsumerGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayConsumerGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerGroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayConsumerGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayConsumerGroupResponseParams struct {
	// <p>Consumer group details.</p>
	Result *CNAPIGwConsumerGroup `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayConsumerGroupResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayConsumerGroupResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayConsumerGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayConsumerGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayConsumerRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Consumer ID.</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`
}

type DescribeCloudNativeAPIGatewayConsumerRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Consumer ID.</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`
}

func (r *DescribeCloudNativeAPIGatewayConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayConsumerResponseParams struct {
	// <p>Consumer details.</p>
	Result *CNAPIGwConsumer `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayConsumerResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayConsumerResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayIPRestrictionRequestParams struct {
	// Gateway ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// id of the route or service.
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// Type of the resource bound to the access control plugin: route|service.
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
}

type DescribeCloudNativeAPIGatewayIPRestrictionRequest struct {
	*tchttp.BaseRequest
	
	// Gateway ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// id of the route or service.
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// Type of the resource bound to the access control plugin: route|service.
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
}

func (r *DescribeCloudNativeAPIGatewayIPRestrictionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayIPRestrictionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SourceId")
	delete(f, "SourceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayIPRestrictionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayIPRestrictionResponseParams struct {
	// Response parameter.
	Result *DescribeKongIpRestrictionResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayIPRestrictionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayIPRestrictionResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayIPRestrictionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayIPRestrictionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMCacheListRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Page size.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeCloudNativeAPIGatewayLLMCacheListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Page size.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeCloudNativeAPIGatewayLLMCacheListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMCacheListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMCacheListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMCacheListResponseParams struct {
	// <p>Request result.</p>
	Result *AIGWLLMCacheConfigList `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMCacheListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMCacheListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMCacheListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMCacheListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMCacheOverviewRequestParams struct {
	// <p>Gateway instance.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`
}

type DescribeCloudNativeAPIGatewayLLMCacheOverviewRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`
}

func (r *DescribeCloudNativeAPIGatewayLLMCacheOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMCacheOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMCacheOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMCacheOverviewResponseParams struct {
	// <p>Summary of AI cache configuration.</p>
	Result *AIGWLLMCacheConfigStatistics `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMCacheOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMCacheOverviewResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMCacheOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMCacheOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMCacheRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>ModelAPI: model API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Resource ID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type DescribeCloudNativeAPIGatewayLLMCacheRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Resource type.</p><p>Enumeration values:</p><ul><li>ModelAPI: model API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Resource ID.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *DescribeCloudNativeAPIGatewayLLMCacheRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMCacheRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMCacheRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMCacheResponseParams struct {
	// <p>AI cache configuration.</p>
	Result *AIGWLLMCacheConfig `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMCacheResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMCacheResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMCacheResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMCacheResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelAPIRequestParams struct {
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>ModelAPI ID, which is a globally unique identifier.</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`
}

type DescribeCloudNativeAPIGatewayLLMModelAPIRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>ModelAPI ID, which is a globally unique identifier.</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelAPIRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelAPIRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelAPIId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMModelAPIRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelAPIResponseParams struct {
	// <p>ModelAPI information.</p>
	Result *CloudNativeAPIGatewayLLMModelAPI `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMModelAPIResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMModelAPIResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelAPIResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelAPIResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelAPIsRequestParams struct {
	// Gateway ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Number of items per page. Value range: [1, 1000]. Default value: 10.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Start position, starting from 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Filter conditions. No specific fields are enabled currently.</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Fuzzy match by modelAPI name.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Consumer group ID (starting with cg-), used together with UseToBind.</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>Indicates whether the model API is used for binding scenarios. If true, only model APIs that can be bound to the specified consumer group are returned.</p>
	UseToBind *bool `json:"UseToBind,omitnil,omitempty" name:"UseToBind"`

	// <p>Consumer ID (starting with consumer-).</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>Secret key ID.</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

type DescribeCloudNativeAPIGatewayLLMModelAPIsRequest struct {
	*tchttp.BaseRequest
	
	// Gateway ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Number of items per page. Value range: [1, 1000]. Default value: 10.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Start position, starting from 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Filter conditions. No specific fields are enabled currently.</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Fuzzy match by modelAPI name.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Consumer group ID (starting with cg-), used together with UseToBind.</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>Indicates whether the model API is used for binding scenarios. If true, only model APIs that can be bound to the specified consumer group are returned.</p>
	UseToBind *bool `json:"UseToBind,omitnil,omitempty" name:"UseToBind"`

	// <p>Consumer ID (starting with consumer-).</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>Secret key ID.</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelAPIsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelAPIsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	delete(f, "Keyword")
	delete(f, "ConsumerGroupId")
	delete(f, "UseToBind")
	delete(f, "ConsumerId")
	delete(f, "SecretKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMModelAPIsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelAPIsResponseParams struct {
	// ModelAPI list.
	Result *ListCloudNativeAPIGatewayLLMModelAPI `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMModelAPIsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMModelAPIsResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelAPIsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelAPIsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelPriceListRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Filtering criteria. Name supports Provider, PriceType, PriceUnit, CustomProviderName, CustomProviderId, and SceneType. SceneType is used only for classification and does not change the unique identity of a price.
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Fuzzy search by keyword for model service/model provider.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Pagination query limit.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Pagination query offset.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Indicates whether to return only unit prices to which official prices can be applied. Optional, with no default value set. An explicitly passed value takes precedence over the legacy spelling OnlyAppliableOfficialPrice, including false.
	OnlyApplicableOfficialPrice *bool `json:"OnlyApplicableOfficialPrice,omitnil,omitempty" name:"OnlyApplicableOfficialPrice"`
}

type DescribeCloudNativeAPIGatewayLLMModelPriceListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Filtering criteria. Name supports Provider, PriceType, PriceUnit, CustomProviderName, CustomProviderId, and SceneType. SceneType is used only for classification and does not change the unique identity of a price.
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Fuzzy search by keyword for model service/model provider.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Pagination query limit.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Pagination query offset.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Indicates whether to return only unit prices to which official prices can be applied. Optional, with no default value set. An explicitly passed value takes precedence over the legacy spelling OnlyAppliableOfficialPrice, including false.
	OnlyApplicableOfficialPrice *bool `json:"OnlyApplicableOfficialPrice,omitnil,omitempty" name:"OnlyApplicableOfficialPrice"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelPriceListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelPriceListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Filters")
	delete(f, "Keyword")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "OnlyApplicableOfficialPrice")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMModelPriceListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelPriceListResponseParams struct {
	// <p>Query result of the model unit price configuration list.</p>
	Result *AIGWLLMModelPriceListResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMModelPriceListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMModelPriceListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelPriceListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelPriceListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelServiceRequestParams struct {
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>ModelService ID, which is a globally unique identifier.</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`
}

type DescribeCloudNativeAPIGatewayLLMModelServiceRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>ModelService ID, which is a globally unique identifier.</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelServiceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMModelServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelServiceResponseParams struct {
	// <p>Model service.</p>
	Result *CloudNativeAPIGatewayLLMModelService `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMModelServiceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMModelServiceResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelServicesRequestParams struct {
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Number of returned items. The default value is 10, and the maximum value is 1000.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Offset. Default value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Filtering criteria. Multiple filtering criteria are combined with an AND relationship. Supported filter: Name.</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Filter ModelServices by ModelAPI.</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// <p>Query bound ModelServices by secret key.</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// <p>Keyword for searching. Fuzzy match is performed based on the name and description.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

type DescribeCloudNativeAPIGatewayLLMModelServicesRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Number of returned items. The default value is 10, and the maximum value is 1000.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Offset. Default value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Filtering criteria. Multiple filtering criteria are combined with an AND relationship. Supported filter: Name.</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Filter ModelServices by ModelAPI.</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// <p>Query bound ModelServices by secret key.</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// <p>Keyword for searching. Fuzzy match is performed based on the name and description.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelServicesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelServicesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	delete(f, "ModelAPIId")
	delete(f, "SecretKeyId")
	delete(f, "Keyword")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMModelServicesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelServicesResponseParams struct {
	// <p>List of ModelServices.</p>
	Result *ListCloudNativeAPIGatewayLLMModelService `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMModelServicesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMModelServicesResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelServicesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelServicesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMTokenUsageListRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Query start timestamp.</p><p>Unit: seconds</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Query end timestamp.</p><p>Unit: seconds</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Aggregation dimension. Valid values:</p><ul><li>SecretKey: Secret key</li><li>Model: Model</li><li>ModelAPI: Model API</li><li>ModelService: Model service</li><li>Consumer: Consumer</li><li>ConsumerGroup: Consumer group (organization node)</li></ul><p>When the gateway version is 3.9.8 or later, ConsumerGroup indicates the consumer group (organization node), and the query is performed based on the organization to which the consumer belonged at the time of the request, including the node itself and all its descendants. Only CLS is supported. In earlier versions, ConsumerGroup retains the original consumer group query. OrganizationNode has been removed, and InvalidParameterValue is returned if it is passed in.</p><p>Optional. If not specified, aggregation is performed by the two dimensions of consumer and model service.</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// <p>Query filter conditions. Name can be ConsumerId or ConsumerGroupId.</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Pagination condition. Number of entries per page.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Pagination condition. Pagination offset.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeCloudNativeAPIGatewayLLMTokenUsageListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Query start timestamp.</p><p>Unit: seconds</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Query end timestamp.</p><p>Unit: seconds</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Aggregation dimension. Valid values:</p><ul><li>SecretKey: Secret key</li><li>Model: Model</li><li>ModelAPI: Model API</li><li>ModelService: Model service</li><li>Consumer: Consumer</li><li>ConsumerGroup: Consumer group (organization node)</li></ul><p>When the gateway version is 3.9.8 or later, ConsumerGroup indicates the consumer group (organization node), and the query is performed based on the organization to which the consumer belonged at the time of the request, including the node itself and all its descendants. Only CLS is supported. In earlier versions, ConsumerGroup retains the original consumer group query. OrganizationNode has been removed, and InvalidParameterValue is returned if it is passed in.</p><p>Optional. If not specified, aggregation is performed by the two dimensions of consumer and model service.</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// <p>Query filter conditions. Name can be ConsumerId or ConsumerGroupId.</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Pagination condition. Number of entries per page.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Pagination condition. Pagination offset.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeCloudNativeAPIGatewayLLMTokenUsageListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMTokenUsageListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Dimension")
	delete(f, "Filters")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMTokenUsageListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMTokenUsageListResponseParams struct {
	// <p>Result of querying Token usage details.</p>
	Result *AIGWLLMTokenUsageListResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMTokenUsageListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMTokenUsageListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMTokenUsageListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMTokenUsageListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Query start timestamp.</p><p>Unit: seconds</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Query end timestamp.</p><p>Unit: seconds</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Aggregation dimension. Valid values:</p><ul><li>SecretKey: Secret key</li><li>Model: Model</li><li>ModelAPI: Model API</li><li>ModelService: Model service</li><li>Consumer: Consumer</li><li>ConsumerGroup: Consumer group (organization node)</li></ul><p>When the gateway version is 3.9.8 or later, ConsumerGroup indicates the consumer group (organization node), and the query is performed based on the organization to which the consumer belonged at the time of the request, including the node itself and all its descendants. Only CLS is supported. In earlier versions, ConsumerGroup retains the original consumer group query. OrganizationNode has been removed, and InvalidParameterValue is returned if it is passed in.</p><p>Optional. If not specified, the original summary and TopConsumers are retained. If specified, TopConsumers is [].</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// <p>Query filter conditions.</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Query start timestamp.</p><p>Unit: seconds</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Query end timestamp.</p><p>Unit: seconds</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Aggregation dimension. Valid values:</p><ul><li>SecretKey: Secret key</li><li>Model: Model</li><li>ModelAPI: Model API</li><li>ModelService: Model service</li><li>Consumer: Consumer</li><li>ConsumerGroup: Consumer group (organization node)</li></ul><p>When the gateway version is 3.9.8 or later, ConsumerGroup indicates the consumer group (organization node), and the query is performed based on the organization to which the consumer belonged at the time of the request, including the node itself and all its descendants. Only CLS is supported. In earlier versions, ConsumerGroup retains the original consumer group query. OrganizationNode has been removed, and InvalidParameterValue is returned if it is passed in.</p><p>Optional. If not specified, the original summary and TopConsumers are retained. If specified, TopConsumers is [].</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// <p>Query filter conditions.</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Dimension")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsResponseParams struct {
	// <p>Request result.</p>
	Result *AIGWLLMTokenUsageStatisticsResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPRouteListRequestParams struct {
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Pagination limit.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Pagination offset.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeCloudNativeAPIGatewayMCPRouteListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Pagination limit.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Pagination offset.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeCloudNativeAPIGatewayMCPRouteListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPRouteListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPRouteListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPRouteListResponseParams struct {
	// <p>Route list information.</p>
	Result *AIGWMCPRouteListResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPRouteListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPRouteListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPRouteListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPRouteListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPServerACLRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service ID.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

type DescribeCloudNativeAPIGatewayMCPServerACLRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service ID.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

func (r *DescribeCloudNativeAPIGatewayMCPServerACLRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPServerACLRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPServerACLRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPServerACLResponseParams struct {
	// <p>MCP service ACL list result.</p>
	Result *AIGWMCPServerACLResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPServerACLResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPServerACLResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPServerACLResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPServerACLResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPServerAuthRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service ID.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

type DescribeCloudNativeAPIGatewayMCPServerAuthRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service ID.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

func (r *DescribeCloudNativeAPIGatewayMCPServerAuthRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPServerAuthRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPServerAuthRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPServerAuthResponseParams struct {
	// <p>MCP service authentication query result.</p>
	Result *AIGWMCPServerAuthResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPServerAuthResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPServerAuthResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPServerAuthResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPServerAuthResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPServerListRequestParams struct {
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Page size.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Pagination offset.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Secret key credential ID.</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

type DescribeCloudNativeAPIGatewayMCPServerListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Page size.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Pagination offset.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Secret key credential ID.</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

func (r *DescribeCloudNativeAPIGatewayMCPServerListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPServerListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "SecretKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPServerListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPServerListResponseParams struct {
	// <p>MCP Server list result.</p>
	Result *AIGWMCPServerList `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPServerListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPServerListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPServerListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPServerListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPServerRequestParams struct {
	// <p>Cloud Native Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service ID.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

type DescribeCloudNativeAPIGatewayMCPServerRequest struct {
	*tchttp.BaseRequest
	
	// <p>Cloud Native Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service ID.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

func (r *DescribeCloudNativeAPIGatewayMCPServerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPServerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPServerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPServerResponseParams struct {
	// <p>mcp server details.</p>
	Result *AIGWMCPServer `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPServerResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPServerResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPServerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPServerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolACLListRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service ID.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Page size.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Pagination offset.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Search keyword.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

type DescribeCloudNativeAPIGatewayMCPToolACLListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service ID.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Page size.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Pagination offset.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Search keyword.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolACLListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolACLListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Keyword")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPToolACLListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolACLListResponseParams struct {
	// <p>MCP service Tool ACL list result.</p>
	Result *AIGWMCPToolACLListResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPToolACLListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPToolACLListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolACLListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolACLListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolImportTaskRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	MCPServerId *string `json:"MCPServerId,omitnil,omitempty" name:"MCPServerId"`
}

type DescribeCloudNativeAPIGatewayMCPToolImportTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	MCPServerId *string `json:"MCPServerId,omitnil,omitempty" name:"MCPServerId"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolImportTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolImportTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "MCPServerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPToolImportTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolImportTaskResponseParams struct {
	// <p>Progress of the import task.</p>
	Result *CNAPIGwMCPToolImportTaskResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPToolImportTaskResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPToolImportTaskResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolImportTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolImportTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolListRequestParams struct {
	// <p>Instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service id.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Number of items.</p><p>Value range: [1, 100].</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Start position.</p><p>Value range: [1, 100000].</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Filters Tool types. If not specified, no filtering is performed.</p><p>Enumeration values:</p><ul><li>DB: Database table mapping</li><li>HTTP: Others</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type DescribeCloudNativeAPIGatewayMCPToolListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service id.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Number of items.</p><p>Value range: [1, 100].</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Start position.</p><p>Value range: [1, 100000].</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Filters Tool types. If not specified, no filtering is performed.</p><p>Enumeration values:</p><ul><li>DB: Database table mapping</li><li>HTTP: Others</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Type")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPToolListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolListResponseParams struct {
	// <p>tool list.</p>
	Result *CNAPIGwMCPToolList `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPToolListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPToolListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`
}

type DescribeCloudNativeAPIGatewayMCPToolRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ToolId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPToolRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPToolResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPToolResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolVersionListRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>Pagination query limit.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Pagination query offset.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeCloudNativeAPIGatewayMCPToolVersionListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>Pagination query limit.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Pagination query offset.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolVersionListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolVersionListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ToolId")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPToolVersionListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolVersionListResponseParams struct {
	// <p>List of tool versions.</p>
	Result *AIGWMCPToolVersionList `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPToolVersionListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPToolVersionListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolVersionListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolVersionListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolVersionRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>tool version id.</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

type DescribeCloudNativeAPIGatewayMCPToolVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>tool version id.</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ToolId")
	delete(f, "ToolVersion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPToolVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolVersionResponseParams struct {
	// <p>json snapshot of the tool version.</p>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPToolVersionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPToolVersionResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolsFromFileRequestParams struct {
	// <p>OpenAPI file content.</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>File content format.</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	MCPServerId *string `json:"MCPServerId,omitnil,omitempty" name:"MCPServerId"`
}

type DescribeCloudNativeAPIGatewayMCPToolsFromFileRequest struct {
	*tchttp.BaseRequest
	
	// <p>OpenAPI file content.</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>File content format.</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	MCPServerId *string `json:"MCPServerId,omitnil,omitempty" name:"MCPServerId"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolsFromFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolsFromFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Content")
	delete(f, "Format")
	delete(f, "GatewayId")
	delete(f, "MCPServerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPToolsFromFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolsFromFileResponseParams struct {
	// <p>Parsing result.</p>
	Result *CNAPIGwParseMCPToolsResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPToolsFromFileResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPToolsFromFileResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolsFromFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolsFromFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewaySecretKeyListRequestParams struct {
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Number of items per page. Value range: [1, 100]. Default value: 10.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Start position, starting from 0.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Filter conditions. Supports Status, GenerateType, SecretType, CredentialGenerateType, CreationSource, and ExpirationStatus. ExpirationStatus values: Permanent, Valid, ExpiringSoon, and Expired. Values cannot be empty. NotApplicable is not accepted. Only supported when ResourceType=Consumer or omitted. Different fields are combined with AND, and multiple values for the same field are combined with OR.</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Fuzzy match by secret key name.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>ID of the corresponding resource (consumer ID or model service ID).</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Resource type to which the key belongs. Required when UseToBind=true.</p><p>Enumeration values:</p><ul><li>Consumer: Consumer</li><li>ModelService: Model service</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Indicates whether the key is used for binding scenarios. If true, returns keys that can be bound to the specified resource.</p>
	UseToBind *bool `json:"UseToBind,omitnil,omitempty" name:"UseToBind"`

	// <p>Optional Boolean. Default value: false. Only when true is passed and the returned record has ResourceType=Consumer, CredentialGenerateType, CreationSource, and BatchId are additionally returned. If omitted or false, these three fields are not returned, and the original fields and response structure remain unchanged. This parameter only controls the displayed fields and does not control whether Filters take effect.</p>
	IncludeCreationInfo *bool `json:"IncludeCreationInfo,omitnil,omitempty" name:"IncludeCreationInfo"`
}

type DescribeCloudNativeAPIGatewaySecretKeyListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Number of items per page. Value range: [1, 100]. Default value: 10.</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Start position, starting from 0.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Filter conditions. Supports Status, GenerateType, SecretType, CredentialGenerateType, CreationSource, and ExpirationStatus. ExpirationStatus values: Permanent, Valid, ExpiringSoon, and Expired. Values cannot be empty. NotApplicable is not accepted. Only supported when ResourceType=Consumer or omitted. Different fields are combined with AND, and multiple values for the same field are combined with OR.</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Fuzzy match by secret key name.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>ID of the corresponding resource (consumer ID or model service ID).</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Resource type to which the key belongs. Required when UseToBind=true.</p><p>Enumeration values:</p><ul><li>Consumer: Consumer</li><li>ModelService: Model service</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Indicates whether the key is used for binding scenarios. If true, returns keys that can be bound to the specified resource.</p>
	UseToBind *bool `json:"UseToBind,omitnil,omitempty" name:"UseToBind"`

	// <p>Optional Boolean. Default value: false. Only when true is passed and the returned record has ResourceType=Consumer, CredentialGenerateType, CreationSource, and BatchId are additionally returned. If omitted or false, these three fields are not returned, and the original fields and response structure remain unchanged. This parameter only controls the displayed fields and does not control whether Filters take effect.</p>
	IncludeCreationInfo *bool `json:"IncludeCreationInfo,omitnil,omitempty" name:"IncludeCreationInfo"`
}

func (r *DescribeCloudNativeAPIGatewaySecretKeyListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewaySecretKeyListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	delete(f, "Keyword")
	delete(f, "ResourceId")
	delete(f, "ResourceType")
	delete(f, "UseToBind")
	delete(f, "IncludeCreationInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewaySecretKeyListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewaySecretKeyListResponseParams struct {
	// <p>List of secret keys.</p>
	Result *CNAPIGwSecretKeyList `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewaySecretKeyListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewaySecretKeyListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewaySecretKeyListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewaySecretKeyListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewaySecretKeyRequestParams struct {
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Secret key id.</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// <p>Optional Boolean. Default value: false. Only when true is passed and the returned record has ResourceType=Consumer, CredentialGenerateType, CreationSource, and BatchId are additionally returned. If omitted or false, these three fields are not returned, and the original fields and response structure remain unchanged. This parameter only controls the displayed fields and does not control whether Filters take effect.</p>
	IncludeCreationInfo *bool `json:"IncludeCreationInfo,omitnil,omitempty" name:"IncludeCreationInfo"`
}

type DescribeCloudNativeAPIGatewaySecretKeyRequest struct {
	*tchttp.BaseRequest
	
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Secret key id.</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// <p>Optional Boolean. Default value: false. Only when true is passed and the returned record has ResourceType=Consumer, CredentialGenerateType, CreationSource, and BatchId are additionally returned. If omitted or false, these three fields are not returned, and the original fields and response structure remain unchanged. This parameter only controls the displayed fields and does not control whether Filters take effect.</p>
	IncludeCreationInfo *bool `json:"IncludeCreationInfo,omitnil,omitempty" name:"IncludeCreationInfo"`
}

func (r *DescribeCloudNativeAPIGatewaySecretKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewaySecretKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SecretKeyId")
	delete(f, "IncludeCreationInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewaySecretKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewaySecretKeyResponseParams struct {
	// <p>Secret key details.</p>
	Result *CNAPIGwSecretKey `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewaySecretKeyResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewaySecretKeyResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewaySecretKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewaySecretKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewaySecretKeyValueRequestParams struct {
	// Instance ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Key id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// Specifies which half of the AKSK or CAM paired credential to return. Valid values: AccessKey (returns AccessKeyId for AKSK and SecretId for CAM) and SecretKey (returns SecretAccessKey for AKSK and SecretKey for CAM). If not specified, the original behavior is retained, returning only AccessKeyId or SecretId.
	SecretValueType *string `json:"SecretValueType,omitnil,omitempty" name:"SecretValueType"`
}

type DescribeCloudNativeAPIGatewaySecretKeyValueRequest struct {
	*tchttp.BaseRequest
	
	// Instance ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Key id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// Specifies which half of the AKSK or CAM paired credential to return. Valid values: AccessKey (returns AccessKeyId for AKSK and SecretId for CAM) and SecretKey (returns SecretAccessKey for AKSK and SecretKey for CAM). If not specified, the original behavior is retained, returning only AccessKeyId or SecretId.
	SecretValueType *string `json:"SecretValueType,omitnil,omitempty" name:"SecretValueType"`
}

func (r *DescribeCloudNativeAPIGatewaySecretKeyValueRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewaySecretKeyValueRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SecretKeyId")
	delete(f, "SecretValueType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewaySecretKeyValueRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewaySecretKeyValueResponseParams struct {
	// Key value
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewaySecretKeyValueResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewaySecretKeyValueResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewaySecretKeyValueResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewaySecretKeyValueResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeKongIpRestrictionResult struct {
	// cidr｜ip
	AddressList []*string `json:"AddressList,omitnil,omitempty" name:"AddressList"`

	// Whether to enable the plugin.
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// Access control type. Valid values: whiteList and blackList.
	RestrictionType *string `json:"RestrictionType,omitnil,omitempty" name:"RestrictionType"`

	// id of the route or service.
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// Type of the resource bound to the access control plugin: route | service.
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
}

// Predefined struct for user
type ExportAIGWCustomGuardrailHitsRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Export start time, Unix timestamp in seconds.</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Export end time, Unix timestamp in seconds.</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Filter conditions for audit records.</p>
	Filters []*CustomGuardrailHitFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Export format: csv or json. Default value: csv.</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`
}

type ExportAIGWCustomGuardrailHitsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Export start time, Unix timestamp in seconds.</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Export end time, Unix timestamp in seconds.</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Filter conditions for audit records.</p>
	Filters []*CustomGuardrailHitFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Export format: csv or json. Default value: csv.</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`
}

func (r *ExportAIGWCustomGuardrailHitsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExportAIGWCustomGuardrailHitsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Filters")
	delete(f, "Format")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ExportAIGWCustomGuardrailHitsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ExportAIGWCustomGuardrailHitsResponseParams struct {
	// <p>API business result, located in Response.Result of the complete TencentCloud API response. Even if Success is present, it must be determined separately. Response.RequestId is the identifier of this TencentCloud API request.</p>
	Result *ExportAIGWCustomGuardrailHitsResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ExportAIGWCustomGuardrailHitsResponse struct {
	*tchttp.BaseResponse
	Response *ExportAIGWCustomGuardrailHitsResponseParams `json:"Response"`
}

func (r *ExportAIGWCustomGuardrailHitsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExportAIGWCustomGuardrailHitsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ExportAIGWCustomGuardrailHitsResult struct {
	// <p>Actual export format.</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// <p>Number of moderation records actually encoded into the exported content, up to 1000.</p>
	RowCount *int64 `json:"RowCount,omitnil,omitempty" name:"RowCount"`

	// <p>Whether the export truncation condition of up to 1000 records per export is reached. If true, more records may exist. Narrow the time range and export them separately.</p>
	Truncated *bool `json:"Truncated,omitnil,omitempty" name:"Truncated"`

	// <p>Base64-encoded string of the CSV/JSON file content. Decode it with Base64 before saving. It is not a download URL.</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`
}

type Filter struct {
	// <p>Filter parameter name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Filter parameter value.</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type KVMapping struct {
	// Key of the key-value mapping.
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// Value of the key-value mapping.
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type KeyValue struct {
	// Key of the condition.
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// Value of the condition.
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type KongRoutePreview struct {
	// <p>Service ID.</p>
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>Service name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>List of request methods.</p>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>List of route Paths.</p>
	Paths []*string `json:"Paths,omitnil,omitempty" name:"Paths"`

	// <p>List of route Hosts.</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`

	// <p>Protocol list.</p>
	Protocols []*string `json:"Protocols,omitnil,omitempty" name:"Protocols"`

	// <p>Whether to retain the Host header.</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>HTTPS redirect status code.</p>
	HttpsRedirectStatusCode *int64 `json:"HttpsRedirectStatusCode,omitnil,omitempty" name:"HttpsRedirectStatusCode"`

	// <p>Whether to remove the path prefix.</p>
	StripPath *bool `json:"StripPath,omitnil,omitempty" name:"StripPath"`

	// <p>Creation time.</p>
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// <p>Force https redirect.</p>
	//
	// Deprecated: ForceHttps is deprecated.
	ForceHttps *bool `json:"ForceHttps,omitnil,omitempty" name:"ForceHttps"`

	// <p>Service name.</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>Service ID.</p>
	ServiceID *string `json:"ServiceID,omitnil,omitempty" name:"ServiceID"`

	// <p>Destination port.</p>
	DestinationPorts []*uint64 `json:"DestinationPorts,omitnil,omitempty" name:"DestinationPorts"`

	// <p>headers</p>
	Headers []*KVMapping `json:"Headers,omitnil,omitempty" name:"Headers"`

	// <p>Whether to cache the request body. Default value: true.</p>
	RequestBuffering *bool `json:"RequestBuffering,omitnil,omitempty" name:"RequestBuffering"`

	// <p>Whether to cache the response body. Default value: true.</p>
	ResponseBuffering *bool `json:"ResponseBuffering,omitnil,omitempty" name:"ResponseBuffering"`

	// <p>Regular expression priority.</p>
	RegexPriority *int64 `json:"RegexPriority,omitnil,omitempty" name:"RegexPriority"`

	// <p>Query string parameter.</p>
	QueryStringParameters []*KVMapping `json:"QueryStringParameters,omitnil,omitempty" name:"QueryStringParameters"`

	// <p>Route source.</p>
	RouteSource *string `json:"RouteSource,omitnil,omitempty" name:"RouteSource"`

	// <p>Business tags bound to the user (route/service tag grouping capability, excluding Kong internal tags). If no tags are bound, this field is an empty array or is not returned. Associated requirement: Route/service tag grouping management.</p>
	Tags []*KongUserTagKV `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>Timeout period, in milliseconds.</p>
	Timeout *int64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// <p>Source of the route timeout configuration.</p>
	TimeoutSource *string `json:"TimeoutSource,omitnil,omitempty" name:"TimeoutSource"`
}

type KongServicePreview struct {
	// Service ID.
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// Creation time.
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// Whether it is editable.
	Editable *bool `json:"Editable,omitnil,omitempty" name:"Editable"`

	// Service name.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// Request path.
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// Tag.
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// Backend configuration.
	UpstreamInfo *KongUpstreamInfo `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// Backend type.
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`
}

type KongServiceRoute struct {
	// <p>Service information.</p>
	Service *KongServicePreview `json:"Service,omitnil,omitempty" name:"Service"`

	// <p>Total number of routes.</p>
	RouteTotalCount *int64 `json:"RouteTotalCount,omitnil,omitempty" name:"RouteTotalCount"`

	// <p>Indicates whether there are more routes.</p>
	RouteHasMore *bool `json:"RouteHasMore,omitnil,omitempty" name:"RouteHasMore"`

	// <p>List of routes.</p>
	Routes []*KongRoutePreview `json:"Routes,omitnil,omitempty" name:"Routes"`
}

type KongServiceWithRoutes struct {
	// List of services and routes.
	ServiceList []*KongServiceRoute `json:"ServiceList,omitnil,omitempty" name:"ServiceList"`

	// Total number.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type KongTarget struct {
	// <p>Destination host address.</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>Port.</p>
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>Weight.</p>
	Weight *int64 `json:"Weight,omitnil,omitempty" name:"Weight"`

	// <p>Creation time.</p>
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// <p>CVM instance ID.</p>
	CvmInstanceId *string `json:"CvmInstanceId,omitnil,omitempty" name:"CvmInstanceId"`

	// <p>CVM instance name.</p>
	CvmInstanceName *string `json:"CvmInstanceName,omitnil,omitempty" name:"CvmInstanceName"`

	// <p>Health status.</p>
	Health *string `json:"Health,omitnil,omitempty" name:"Health"`

	// <p>Target ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>Source of the Target.</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>target tag.</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type KongUpstreamInfo struct {
	// Load balancing algorithm. Default value: round-robin. Other supported values: least-connections and consisten_hashing.
	Algorithm *string `json:"Algorithm,omitnil,omitempty" name:"Algorithm"`

	// Port of the CVM AS group.
	AutoScalingCvmPort *uint64 `json:"AutoScalingCvmPort,omitnil,omitempty" name:"AutoScalingCvmPort"`

	// ID of the CVM AS group.
	AutoScalingGroupID *string `json:"AutoScalingGroupID,omitnil,omitempty" name:"AutoScalingGroupID"`

	// Lifecycle hook status of the CVM AS group.
	AutoScalingHookStatus *string `json:"AutoScalingHookStatus,omitnil,omitempty" name:"AutoScalingHookStatus"`

	// Status of the CVM TAT command used by the CVM AS group.
	AutoScalingTatCmdStatus *string `json:"AutoScalingTatCmdStatus,omitnil,omitempty" name:"AutoScalingTatCmdStatus"`

	// upstream health status. Valid values: HEALTHY, UNHEALTHY, HEALTHCHECKS_OFF, and NONE.
	HealthStatus *string `json:"HealthStatus,omitnil,omitempty" name:"HealthStatus"`

	// IP or domain name.
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// Namespace.
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// Port.
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// Exact type of the service source. Pass in the type when creating a service source.
	RealSourceType *string `json:"RealSourceType,omitnil,omitempty" name:"RealSourceType"`

	// Indicates whether CAM authentication is enabled for SCF. If this parameter is not specified, CAM authentication is enabled by default (true).
	ScfCamAuthEnable *bool `json:"ScfCamAuthEnable,omitnil,omitempty" name:"ScfCamAuthEnable"`

	// Indicates whether Base64 encoding is enabled for SCF. The default value is false.
	ScfIsBase64Encoded *bool `json:"ScfIsBase64Encoded,omitnil,omitempty" name:"ScfIsBase64Encoded"`

	// Indicates whether response integration is enabled for SCF. The default value is false.
	ScfIsIntegratedResponse *bool `json:"ScfIsIntegratedResponse,omitnil,omitempty" name:"ScfIsIntegratedResponse"`

	// SCF function name.
	ScfLambdaName *string `json:"ScfLambdaName,omitnil,omitempty" name:"ScfLambdaName"`

	// SCF function version.
	ScfLambdaQualifier *string `json:"ScfLambdaQualifier,omitnil,omitempty" name:"ScfLambdaQualifier"`

	// SCF function namespace.
	ScfNamespace *string `json:"ScfNamespace,omitnil,omitempty" name:"ScfNamespace"`

	// SCF function type.
	ScfType *string `json:"ScfType,omitnil,omitempty" name:"ScfType"`

	// Name of the service in the registry or Kubernetes.
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// Cold start time, in seconds.
	SlowStart *int64 `json:"SlowStart,omitnil,omitempty" name:"SlowStart"`

	// Service source ID.
	SourceID *string `json:"SourceID,omitnil,omitempty" name:"SourceID"`

	// Name of the service source.
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// Service source type.
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// Provided when the service backend type is IPList.
	Targets []*KongTarget `json:"Targets,omitnil,omitempty" name:"Targets"`
}

type KongUserTagKV struct {
	// <p>Tag ID.</p>
	TagId *uint64 `json:"TagId,omitnil,omitempty" name:"TagId"`

	// <p>Tag Key.</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>Tag Value.</p>
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type ListCloudNativeAPIGatewayLLMModelAPI struct {
	// Total number.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// List of AI gateway model APIs.
	DataList []*CloudNativeAPIGatewayLLMModelAPI `json:"DataList,omitnil,omitempty" name:"DataList"`
}

type ListCloudNativeAPIGatewayLLMModelService struct {
	// Number of ModelServices.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// List of ModelServices.
	DataList []*CloudNativeAPIGatewayLLMModelService `json:"DataList,omitnil,omitempty" name:"DataList"`
}

type ListFilter struct {
	// Filter field
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// Values after filtering
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type ModifyAIGWCustomGuardrailPolicyRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Policy ID.</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>Policy name, 1 to 64 characters in length.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Policy description, up to 200 characters. Pass an empty string to clear it.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Whether to enable the policy.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Partial update configuration for the review service.</p>
	ServiceConfig *CustomGuardrailServiceConfigPatch `json:"ServiceConfig,omitnil,omitempty" name:"ServiceConfig"`

	// <p>Partial update configuration for review service authentication.</p>
	AuthConfig *CustomGuardrailAuthConfigPatch `json:"AuthConfig,omitnil,omitempty" name:"AuthConfig"`

	// <p>Partial update configuration for review response determination.</p>
	DecisionConfig *CustomGuardrailDecisionConfigPatch `json:"DecisionConfig,omitnil,omitempty" name:"DecisionConfig"`

	// <p>Partial update configuration for processing actions.</p>
	BehaviorConfig *CustomGuardrailBehaviorConfigPatch `json:"BehaviorConfig,omitnil,omitempty" name:"BehaviorConfig"`

	// <p>Partial update configuration for filtering and sampling.</p>
	FilterConfig *CustomGuardrailFilterConfigPatch `json:"FilterConfig,omitnil,omitempty" name:"FilterConfig"`

	// <p>Resource binding scope: global or resource. When modifying, pass the new complete scope instead of appending incrementally.</p>
	Scope *CustomGuardrailScopeInput `json:"Scope,omitnil,omitempty" name:"Scope"`
}

type ModifyAIGWCustomGuardrailPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Policy ID.</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>Policy name, 1 to 64 characters in length.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Policy description, up to 200 characters. Pass an empty string to clear it.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Whether to enable the policy.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Partial update configuration for the review service.</p>
	ServiceConfig *CustomGuardrailServiceConfigPatch `json:"ServiceConfig,omitnil,omitempty" name:"ServiceConfig"`

	// <p>Partial update configuration for review service authentication.</p>
	AuthConfig *CustomGuardrailAuthConfigPatch `json:"AuthConfig,omitnil,omitempty" name:"AuthConfig"`

	// <p>Partial update configuration for review response determination.</p>
	DecisionConfig *CustomGuardrailDecisionConfigPatch `json:"DecisionConfig,omitnil,omitempty" name:"DecisionConfig"`

	// <p>Partial update configuration for processing actions.</p>
	BehaviorConfig *CustomGuardrailBehaviorConfigPatch `json:"BehaviorConfig,omitnil,omitempty" name:"BehaviorConfig"`

	// <p>Partial update configuration for filtering and sampling.</p>
	FilterConfig *CustomGuardrailFilterConfigPatch `json:"FilterConfig,omitnil,omitempty" name:"FilterConfig"`

	// <p>Resource binding scope: global or resource. When modifying, pass the new complete scope instead of appending incrementally.</p>
	Scope *CustomGuardrailScopeInput `json:"Scope,omitnil,omitempty" name:"Scope"`
}

func (r *ModifyAIGWCustomGuardrailPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAIGWCustomGuardrailPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "PolicyId")
	delete(f, "Name")
	delete(f, "Description")
	delete(f, "Enabled")
	delete(f, "ServiceConfig")
	delete(f, "AuthConfig")
	delete(f, "DecisionConfig")
	delete(f, "BehaviorConfig")
	delete(f, "FilterConfig")
	delete(f, "Scope")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAIGWCustomGuardrailPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAIGWCustomGuardrailPolicyResponseParams struct {
	// <p>API business result, located in Response.Result of the complete TencentCloud API response. Even if Success is present, it must be determined separately. Response.RequestId is the identifier of this TencentCloud API request.</p>
	Result *ModifyAIGWCustomGuardrailPolicyResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAIGWCustomGuardrailPolicyResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAIGWCustomGuardrailPolicyResponseParams `json:"Response"`
}

func (r *ModifyAIGWCustomGuardrailPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAIGWCustomGuardrailPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyAIGWCustomGuardrailPolicyResult struct {
	// <p>Whether this configuration synchronization is fully successful. Even if the TencentCloud API does not return Response.Error, you still need to check this value, SyncStatus, and FailedResources.</p>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`

	// <p>Updated policy.</p>
	Policy *CustomGuardrailPolicy `json:"Policy,omitnil,omitempty" name:"Policy"`

	// <p>Business resource references successfully synchronized this time. The Modify response does not return a strict incremental difference set.</p>
	AddedResources []*CustomGuardrailResourceRef `json:"AddedResources,omitnil,omitempty" name:"AddedResources"`

	// <p>Number of Route bindings removed compared with those before modification. A business resource can have multiple routes, so this number is not equal to the number of business resources.</p>
	RemovedCount *int64 `json:"RemovedCount,omitnil,omitempty" name:"RemovedCount"`

	// <p>Failed resources and reasons. If this field is not empty, configuration synchronization still needs to be processed. Do not determine that all operations are successful based on HTTP 200.</p>
	FailedResources []*CustomGuardrailSyncFailure `json:"FailedResources,omitnil,omitempty" name:"FailedResources"`

	// <p>Synchronization status. pending: pending synchronization. synced: this configuration synchronization is completed. partial: some resources failed. failed: failed. This field needs to be used together with FailedResources/SyncError. synced does not mean that end-to-end service verification is completed for all data plane instances.</p>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`
}

// Predefined struct for user
type ModifyAIGWLLMModelAPIIPRestrictionRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>ModelAPI ID.</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// <p>Whether to enable the IP allowlist and blocklist. If omitted, it is enabled by default. Pass false to disable it. When enabled, RestrictionType and AddressList must also be passed in.</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>Restriction type.</p><p>Enumeration values:</p><ul><li>whiteList: allowlist</li><li>blackList: blocklist</li></ul>
	RestrictionType *string `json:"RestrictionType,omitnil,omitempty" name:"RestrictionType"`

	// <p>List of IPs or CIDRs. Each item must be a valid IP/CIDR (IPv4/IPv6 supported), with a length of [1,400].</p>
	AddressList []*string `json:"AddressList,omitnil,omitempty" name:"AddressList"`
}

type ModifyAIGWLLMModelAPIIPRestrictionRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>ModelAPI ID.</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// <p>Whether to enable the IP allowlist and blocklist. If omitted, it is enabled by default. Pass false to disable it. When enabled, RestrictionType and AddressList must also be passed in.</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>Restriction type.</p><p>Enumeration values:</p><ul><li>whiteList: allowlist</li><li>blackList: blocklist</li></ul>
	RestrictionType *string `json:"RestrictionType,omitnil,omitempty" name:"RestrictionType"`

	// <p>List of IPs or CIDRs. Each item must be a valid IP/CIDR (IPv4/IPv6 supported), with a length of [1,400].</p>
	AddressList []*string `json:"AddressList,omitnil,omitempty" name:"AddressList"`
}

func (r *ModifyAIGWLLMModelAPIIPRestrictionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAIGWLLMModelAPIIPRestrictionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelAPIId")
	delete(f, "Enable")
	delete(f, "RestrictionType")
	delete(f, "AddressList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAIGWLLMModelAPIIPRestrictionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAIGWLLMModelAPIIPRestrictionResponseParams struct {
	// <p>Result.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAIGWLLMModelAPIIPRestrictionResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAIGWLLMModelAPIIPRestrictionResponseParams `json:"Response"`
}

func (r *ModifyAIGWLLMModelAPIIPRestrictionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAIGWLLMModelAPIIPRestrictionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAIGWMAGRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MAG ID</p>
	MagId *string `json:"MagId,omitnil,omitempty" name:"MagId"`

	// <p>MAG name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>List of model names.</p>
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// <p>MAG description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Model and provider details.</p>
	AllowedModels []*AIGWAllowedModel `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`
}

type ModifyAIGWMAGRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MAG ID</p>
	MagId *string `json:"MagId,omitnil,omitempty" name:"MagId"`

	// <p>MAG name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>List of model names.</p>
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// <p>MAG description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Model and provider details.</p>
	AllowedModels []*AIGWAllowedModel `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`
}

func (r *ModifyAIGWMAGRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAIGWMAGRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "MagId")
	delete(f, "Name")
	delete(f, "ModelNames")
	delete(f, "Description")
	delete(f, "AllowedModels")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAIGWMAGRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAIGWMAGResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAIGWMAGResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAIGWMAGResponseParams `json:"Response"`
}

func (r *ModifyAIGWMAGResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAIGWMAGResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayAIQuotaRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Quota id.</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>Quota type.</p><p>Enumeration values:</p><ul><li>RequestCount: number of requests</li><li>TotalToken: number of tokens</li><li>Cost: cost</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>Quota period unit.</p><p>Enumeration values:</p><ul><li>Day: day</li><li>Week: week</li><li>Month: month</li></ul>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>Quota.</p>
	QuotaLimit *uint64 `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>Enable.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Quota exceeded behavior.</p><p>Enumeration values:</p><ul><li>Reject: rejects requests</li><li>AllowOverage: allows requests to exceed the quota</li></ul>
	ExceedAction *string `json:"ExceedAction,omitnil,omitempty" name:"ExceedAction"`

	// <p>Whether cache is counted.</p>
	CacheHitStat *string `json:"CacheHitStat,omitnil,omitempty" name:"CacheHitStat"`

	// <p>Sub-resource scope of a resource.</p><p>Enumeration values:</p><ul><li>All: all sub-resources of a resource</li><li>Specified: specified sub-resources of a resource</li></ul><p>Default value: All</p><p>Required when switching the scope (All/Specified). If not passed, the scope is not switched.</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Resource name.</p><p>Enumeration values:</p><ul><li>ModelService: model service</li></ul>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>Sub-resource information.</p>
	SubResources []*AIGWQuotaSubItem `json:"SubResources,omitnil,omitempty" name:"SubResources"`

	// <p>Whether to set the overage percentage. This parameter is available only in the AllowOverage scenario for consumers. It must be set to false for Consumer groups.</p>
	SetExceedPercentage *bool `json:"SetExceedPercentage,omitnil,omitempty" name:"SetExceedPercentage"`

	// <p>Overage percentage. This parameter is set only when SetExceedPercentage is enabled for consumers. Value range: 1–100. Consumer groups do not support overage percentage.</p>
	ExceedPercentage *uint64 `json:"ExceedPercentage,omitnil,omitempty" name:"ExceedPercentage"`

	// <p>Monthly carryover switch. Default value: false. It can be set to true only when PeriodUnit is Month, ResourceType is Consumer, SubResourceType is ModelService, and Scope is All.</p>
	QuotaCarryOverEnabled *bool `json:"QuotaCarryOverEnabled,omitnil,omitempty" name:"QuotaCarryOverEnabled"`

	// <p>Monthly carryover switch. Default value: false. It can be set to true only when PeriodUnit is Month, ResourceType is Consumer, SubResourceType is ModelService, and Scope is All.</p>
	QuotaCarryOverLimit *uint64 `json:"QuotaCarryOverLimit,omitnil,omitempty" name:"QuotaCarryOverLimit"`
}

type ModifyCloudNativeAPIGatewayAIQuotaRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Quota id.</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>Quota type.</p><p>Enumeration values:</p><ul><li>RequestCount: number of requests</li><li>TotalToken: number of tokens</li><li>Cost: cost</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>Quota period unit.</p><p>Enumeration values:</p><ul><li>Day: day</li><li>Week: week</li><li>Month: month</li></ul>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>Quota.</p>
	QuotaLimit *uint64 `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>Enable.</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Quota exceeded behavior.</p><p>Enumeration values:</p><ul><li>Reject: rejects requests</li><li>AllowOverage: allows requests to exceed the quota</li></ul>
	ExceedAction *string `json:"ExceedAction,omitnil,omitempty" name:"ExceedAction"`

	// <p>Whether cache is counted.</p>
	CacheHitStat *string `json:"CacheHitStat,omitnil,omitempty" name:"CacheHitStat"`

	// <p>Sub-resource scope of a resource.</p><p>Enumeration values:</p><ul><li>All: all sub-resources of a resource</li><li>Specified: specified sub-resources of a resource</li></ul><p>Default value: All</p><p>Required when switching the scope (All/Specified). If not passed, the scope is not switched.</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Resource name.</p><p>Enumeration values:</p><ul><li>ModelService: model service</li></ul>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>Sub-resource information.</p>
	SubResources []*AIGWQuotaSubItem `json:"SubResources,omitnil,omitempty" name:"SubResources"`

	// <p>Whether to set the overage percentage. This parameter is available only in the AllowOverage scenario for consumers. It must be set to false for Consumer groups.</p>
	SetExceedPercentage *bool `json:"SetExceedPercentage,omitnil,omitempty" name:"SetExceedPercentage"`

	// <p>Overage percentage. This parameter is set only when SetExceedPercentage is enabled for consumers. Value range: 1–100. Consumer groups do not support overage percentage.</p>
	ExceedPercentage *uint64 `json:"ExceedPercentage,omitnil,omitempty" name:"ExceedPercentage"`

	// <p>Monthly carryover switch. Default value: false. It can be set to true only when PeriodUnit is Month, ResourceType is Consumer, SubResourceType is ModelService, and Scope is All.</p>
	QuotaCarryOverEnabled *bool `json:"QuotaCarryOverEnabled,omitnil,omitempty" name:"QuotaCarryOverEnabled"`

	// <p>Monthly carryover switch. Default value: false. It can be set to true only when PeriodUnit is Month, ResourceType is Consumer, SubResourceType is ModelService, and Scope is All.</p>
	QuotaCarryOverLimit *uint64 `json:"QuotaCarryOverLimit,omitnil,omitempty" name:"QuotaCarryOverLimit"`
}

func (r *ModifyCloudNativeAPIGatewayAIQuotaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayAIQuotaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	delete(f, "QuotaType")
	delete(f, "PeriodUnit")
	delete(f, "QuotaLimit")
	delete(f, "Enabled")
	delete(f, "ExceedAction")
	delete(f, "CacheHitStat")
	delete(f, "Scope")
	delete(f, "SubResourceType")
	delete(f, "SubResources")
	delete(f, "SetExceedPercentage")
	delete(f, "ExceedPercentage")
	delete(f, "QuotaCarryOverEnabled")
	delete(f, "QuotaCarryOverLimit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayAIQuotaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayAIQuotaResponseParams struct {
	// <p>Response result of quota modification.</p>
	Result *AIGWModifyAIQuotaResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayAIQuotaResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayAIQuotaResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayAIQuotaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayAIQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayAIServiceSourceRequestParams struct {
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Service source name.</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>Service source type.</p><p>Enumeration values:</p><ul><li>Registry: Common registry</li><li>MCPRegistry: MCP registry</li><li>DNS: Domain name service</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>Service source id.</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Source information.</p>
	SourceInfo *CNAPIGwAIServiceSourceInfo `json:"SourceInfo,omitnil,omitempty" name:"SourceInfo"`
}

type ModifyCloudNativeAPIGatewayAIServiceSourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Service source name.</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>Service source type.</p><p>Enumeration values:</p><ul><li>Registry: Common registry</li><li>MCPRegistry: MCP registry</li><li>DNS: Domain name service</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>Service source id.</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Source information.</p>
	SourceInfo *CNAPIGwAIServiceSourceInfo `json:"SourceInfo,omitnil,omitempty" name:"SourceInfo"`
}

func (r *ModifyCloudNativeAPIGatewayAIServiceSourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayAIServiceSourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SourceName")
	delete(f, "SourceType")
	delete(f, "SourceId")
	delete(f, "Description")
	delete(f, "SourceInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayAIServiceSourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayAIServiceSourceResponseParams struct {
	// <p>Response result of service source modification.</p>
	Result *AIGWModifyAIServiceSourceResult `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayAIServiceSourceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayAIServiceSourceResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayAIServiceSourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayAIServiceSourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayConsumerGroupRequestParams struct {
	// Gateway instance ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Consumer group ID (starting with cg-).</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>Consumer group name, up to 60 characters.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Enablement status.</p><p>Enumeration values:</p><ul><li>Enable: Enable</li><li>Disable: Disable</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Consumer group description, up to 200 characters.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type ModifyCloudNativeAPIGatewayConsumerGroupRequest struct {
	*tchttp.BaseRequest
	
	// Gateway instance ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Consumer group ID (starting with cg-).</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>Consumer group name, up to 60 characters.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Enablement status.</p><p>Enumeration values:</p><ul><li>Enable: Enable</li><li>Disable: Disable</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Consumer group description, up to 200 characters.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *ModifyCloudNativeAPIGatewayConsumerGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayConsumerGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerGroupId")
	delete(f, "Name")
	delete(f, "Status")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayConsumerGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayConsumerGroupResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayConsumerGroupResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayConsumerGroupResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayConsumerGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayConsumerGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayConsumerRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Consumer ID.</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>Consumer name, up to 60 characters.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Consumer priority.</p><p>Enumeration values:</p><ul><li>High: High priority</li><li>Medium: Medium priority</li><li>Low: Low priority</li></ul>
	Priority *string `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>Consumer description, up to 200 characters.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type ModifyCloudNativeAPIGatewayConsumerRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Consumer ID.</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>Consumer name, up to 60 characters.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Consumer priority.</p><p>Enumeration values:</p><ul><li>High: High priority</li><li>Medium: Medium priority</li><li>Low: Low priority</li></ul>
	Priority *string `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>Consumer description, up to 200 characters.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *ModifyCloudNativeAPIGatewayConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerId")
	delete(f, "Name")
	delete(f, "Priority")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayConsumerResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayConsumerResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayConsumerResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayLLMModelAPIRequestParams struct {
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>ModelAPI ID, which is a globally unique identifier.</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// <p>Model API name, containing up to 60 characters.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Unified prefix path (optional). For example, /v1/openai.</p>
	BasePath *string `json:"BasePath,omitnil,omitempty" name:"BasePath"`

	// <p>Model API description, containing up to 200 characters.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>List of associated ModelService IDs, 1 to 10 items. When modifying ModelService routes, you must pass in both non-empty ListModelServiceId and ModelServiceRoute, or omit both fields at the same time.</p>
	ListModelServiceId []*string `json:"ListModelServiceId,omitnil,omitempty" name:"ListModelServiceId"`

	// <p>Multi-model service routing policy. AUTO intelligent compression is controlled by AutoRouteConfig.CompressionEnabled. Route modification is a full replacement, and if this switch is not passed, intelligent compression is considered disabled. When modifying ModelService routes, you must pass in both ModelServiceRoute and non-empty ListModelServiceId, or omit both fields at the same time.</p>
	ModelServiceRoute *CloudNativeAPIGatewayLLMModelServiceRoute `json:"ModelServiceRoute,omitnil,omitempty" name:"ModelServiceRoute"`

	// <p>Header route matching rule. Currently, only Operator=exact is supported.</p>
	MatchHeaders []*AIGWKVMatch `json:"MatchHeaders,omitnil,omitempty" name:"MatchHeaders"`

	// <p>Full final state configuration for matching the model API by the top-level model field in the request body. To retain the current value, you must submit the complete object. Omission or null indicates clearing.</p>
	ModelNameRoute *AIGWModelNameRoute `json:"ModelNameRoute,omitnil,omitempty" name:"ModelNameRoute"`

	// <p>Whether to enable cross-service Fallback.</p>
	EnableCrossServiceFallback *bool `json:"EnableCrossServiceFallback,omitnil,omitempty" name:"EnableCrossServiceFallback"`

	// <p>Cross-service Fallback configuration. Required when EnableCrossServiceFallback=true.</p>
	CrossServiceFallbackConfig *AIGWCrossServiceFallbackConfig `json:"CrossServiceFallbackConfig,omitnil,omitempty" name:"CrossServiceFallbackConfig"`

	// <p>Tag filtering policy. Requires gateway version 3.9.4 or later.</p>
	TagFilter *AIGWTagFilter `json:"TagFilter,omitnil,omitempty" name:"TagFilter"`

	// <p>Log output configuration. Requires gateway version 3.9.4 or later.</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>Configuration for the maximum document count limit in the AI Gateway Rerank scenario.</p>
	MaxDocumentsConfig *AIGWRerankMaxDocumentsConfig `json:"MaxDocumentsConfig,omitnil,omitempty" name:"MaxDocumentsConfig"`

	// Sensitive information routing configuration. PolicyIds can select up to 10 unique content security policies that are enabled and whose effective scope covers this model API.
	SensitiveWordRoute *AIGWSensitiveWordRoute `json:"SensitiveWordRoute,omitnil,omitempty" name:"SensitiveWordRoute"`

	// <p>Request priority configuration.</p>
	PriorityScheduleConfig *AIGWPriorityScheduleConfig `json:"PriorityScheduleConfig,omitnil,omitempty" name:"PriorityScheduleConfig"`

	// <p>Top-level standard model name of a single-model API. If not passed, the original value is retained. Pass an empty string to clear it, or pass a non-empty string to set a new value. It can be set only in single-model scenarios. If a top-level standard model name is already configured, clear this field before switching to multi-model routing. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

type ModifyCloudNativeAPIGatewayLLMModelAPIRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>ModelAPI ID, which is a globally unique identifier.</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// <p>Model API name, containing up to 60 characters.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Unified prefix path (optional). For example, /v1/openai.</p>
	BasePath *string `json:"BasePath,omitnil,omitempty" name:"BasePath"`

	// <p>Model API description, containing up to 200 characters.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>List of associated ModelService IDs, 1 to 10 items. When modifying ModelService routes, you must pass in both non-empty ListModelServiceId and ModelServiceRoute, or omit both fields at the same time.</p>
	ListModelServiceId []*string `json:"ListModelServiceId,omitnil,omitempty" name:"ListModelServiceId"`

	// <p>Multi-model service routing policy. AUTO intelligent compression is controlled by AutoRouteConfig.CompressionEnabled. Route modification is a full replacement, and if this switch is not passed, intelligent compression is considered disabled. When modifying ModelService routes, you must pass in both ModelServiceRoute and non-empty ListModelServiceId, or omit both fields at the same time.</p>
	ModelServiceRoute *CloudNativeAPIGatewayLLMModelServiceRoute `json:"ModelServiceRoute,omitnil,omitempty" name:"ModelServiceRoute"`

	// <p>Header route matching rule. Currently, only Operator=exact is supported.</p>
	MatchHeaders []*AIGWKVMatch `json:"MatchHeaders,omitnil,omitempty" name:"MatchHeaders"`

	// <p>Full final state configuration for matching the model API by the top-level model field in the request body. To retain the current value, you must submit the complete object. Omission or null indicates clearing.</p>
	ModelNameRoute *AIGWModelNameRoute `json:"ModelNameRoute,omitnil,omitempty" name:"ModelNameRoute"`

	// <p>Whether to enable cross-service Fallback.</p>
	EnableCrossServiceFallback *bool `json:"EnableCrossServiceFallback,omitnil,omitempty" name:"EnableCrossServiceFallback"`

	// <p>Cross-service Fallback configuration. Required when EnableCrossServiceFallback=true.</p>
	CrossServiceFallbackConfig *AIGWCrossServiceFallbackConfig `json:"CrossServiceFallbackConfig,omitnil,omitempty" name:"CrossServiceFallbackConfig"`

	// <p>Tag filtering policy. Requires gateway version 3.9.4 or later.</p>
	TagFilter *AIGWTagFilter `json:"TagFilter,omitnil,omitempty" name:"TagFilter"`

	// <p>Log output configuration. Requires gateway version 3.9.4 or later.</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>Configuration for the maximum document count limit in the AI Gateway Rerank scenario.</p>
	MaxDocumentsConfig *AIGWRerankMaxDocumentsConfig `json:"MaxDocumentsConfig,omitnil,omitempty" name:"MaxDocumentsConfig"`

	// Sensitive information routing configuration. PolicyIds can select up to 10 unique content security policies that are enabled and whose effective scope covers this model API.
	SensitiveWordRoute *AIGWSensitiveWordRoute `json:"SensitiveWordRoute,omitnil,omitempty" name:"SensitiveWordRoute"`

	// <p>Request priority configuration.</p>
	PriorityScheduleConfig *AIGWPriorityScheduleConfig `json:"PriorityScheduleConfig,omitnil,omitempty" name:"PriorityScheduleConfig"`

	// <p>Top-level standard model name of a single-model API. If not passed, the original value is retained. Pass an empty string to clear it, or pass a non-empty string to set a new value. It can be set only in single-model scenarios. If a top-level standard model name is already configured, clear this field before switching to multi-model routing. It can be configured only for TIONE model services. A non-empty value can contain up to 256 bytes and supports Chinese characters, English letters, digits, underscores, and hyphens. It must start with a Chinese character, English letter, or digit. Different model APIs within the same gateway cannot use the same standard model name. If the same model service is configured in multiple places within the same model API, the standard model name must be consistent.</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

func (r *ModifyCloudNativeAPIGatewayLLMModelAPIRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayLLMModelAPIRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelAPIId")
	delete(f, "Name")
	delete(f, "BasePath")
	delete(f, "Description")
	delete(f, "ListModelServiceId")
	delete(f, "ModelServiceRoute")
	delete(f, "MatchHeaders")
	delete(f, "ModelNameRoute")
	delete(f, "EnableCrossServiceFallback")
	delete(f, "CrossServiceFallbackConfig")
	delete(f, "TagFilter")
	delete(f, "LogConfig")
	delete(f, "MaxDocumentsConfig")
	delete(f, "SensitiveWordRoute")
	delete(f, "PriorityScheduleConfig")
	delete(f, "StandardModelName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayLLMModelAPIRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayLLMModelAPIResponseParams struct {
	// <p>Whether it is successful.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayLLMModelAPIResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayLLMModelAPIResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayLLMModelAPIResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayLLMModelAPIResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayLLMModelPriceRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Model unit price configuration Id.</p>
	//
	// Deprecated: Id is deprecated.
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>Model unit price configuration UUID.</p>
	ModelPriceId *string `json:"ModelPriceId,omitnil,omitempty" name:"ModelPriceId"`

	// <p>Model input unit price.</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>Model output unit price.</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`

	// <p>Supported unit price types include Fixed, Tiered, and TimeBased. Multimodal pricing supports only Fixed.</p>
	PriceType *string `json:"PriceType,omitnil,omitempty" name:"PriceType"`

	// <p>Supported pricing units include Per1KTokens, Per1MTokens, PerSecond, PerMinute, Per1KCharacters, Per10KCharacters, PerImage, PerRequest, and PerCredit. All billable items in the new format share one unit from the PriceUnits catalog.</p>
	PriceUnit *string `json:"PriceUnit,omitnil,omitempty" name:"PriceUnit"`

	// <p>Currency unit. Currently, only CNY is supported.</p><p>Valid values:</p><ul><li>CNY: Chinese Yuan</li></ul>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// <p>Model cache hit input unit price.</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`

	// <p>Model tiered price configuration.</p>
	Tiers []*AIGWLLMModelPriceTier `json:"Tiers,omitnil,omitempty" name:"Tiers"`

	// <p>Model provider type.</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Model name.</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>Custom model provider name.</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>Custom provider ID. Only IDs with the provider- prefix are bound. If this parameter is not passed or is an empty string, no binding is performed. Other values are ignored and are neither stored nor delivered.</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>List of additional information.</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>Time-based unit price configuration.</p>
	TimePeriods []*AIGWModelPriceTimePeriodItem `json:"TimePeriods,omitnil,omitempty" name:"TimePeriods"`

	// <p>Default unit price when time-based billing hits any time period.</p>
	DefaultPrice *AIGWModelPriceDefaultPrice `json:"DefaultPrice,omitnil,omitempty" name:"DefaultPrice"`

	// <p>For models with existing multimodal unit prices, the value passed in must be consistent with the original value.</p>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>Catalog ID bound to existing multimodal unit prices. The value passed in must be consistent with the original value.</p>
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// <p>Catalog version bound to existing multimodal unit prices. The value passed in must be consistent with the original value.</p>
	CatalogVersion *uint64 `json:"CatalogVersion,omitnil,omitempty" name:"CatalogVersion"`

	// <p>When passed in, the original list is completely replaced with 1 to 256 catalog billable items, with a maximum of 65535 bytes after serialization.</p>
	PriceItems []*AIGWLLMModelPriceBillingItem `json:"PriceItems,omitnil,omitempty" name:"PriceItems"`
}

type ModifyCloudNativeAPIGatewayLLMModelPriceRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Model unit price configuration Id.</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>Model unit price configuration UUID.</p>
	ModelPriceId *string `json:"ModelPriceId,omitnil,omitempty" name:"ModelPriceId"`

	// <p>Model input unit price.</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>Model output unit price.</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`

	// <p>Supported unit price types include Fixed, Tiered, and TimeBased. Multimodal pricing supports only Fixed.</p>
	PriceType *string `json:"PriceType,omitnil,omitempty" name:"PriceType"`

	// <p>Supported pricing units include Per1KTokens, Per1MTokens, PerSecond, PerMinute, Per1KCharacters, Per10KCharacters, PerImage, PerRequest, and PerCredit. All billable items in the new format share one unit from the PriceUnits catalog.</p>
	PriceUnit *string `json:"PriceUnit,omitnil,omitempty" name:"PriceUnit"`

	// <p>Currency unit. Currently, only CNY is supported.</p><p>Valid values:</p><ul><li>CNY: Chinese Yuan</li></ul>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// <p>Model cache hit input unit price.</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`

	// <p>Model tiered price configuration.</p>
	Tiers []*AIGWLLMModelPriceTier `json:"Tiers,omitnil,omitempty" name:"Tiers"`

	// <p>Model provider type.</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Model name.</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>Custom model provider name.</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>Custom provider ID. Only IDs with the provider- prefix are bound. If this parameter is not passed or is an empty string, no binding is performed. Other values are ignored and are neither stored nor delivered.</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>List of additional information.</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>Time-based unit price configuration.</p>
	TimePeriods []*AIGWModelPriceTimePeriodItem `json:"TimePeriods,omitnil,omitempty" name:"TimePeriods"`

	// <p>Default unit price when time-based billing hits any time period.</p>
	DefaultPrice *AIGWModelPriceDefaultPrice `json:"DefaultPrice,omitnil,omitempty" name:"DefaultPrice"`

	// <p>For models with existing multimodal unit prices, the value passed in must be consistent with the original value.</p>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>Catalog ID bound to existing multimodal unit prices. The value passed in must be consistent with the original value.</p>
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// <p>Catalog version bound to existing multimodal unit prices. The value passed in must be consistent with the original value.</p>
	CatalogVersion *uint64 `json:"CatalogVersion,omitnil,omitempty" name:"CatalogVersion"`

	// <p>When passed in, the original list is completely replaced with 1 to 256 catalog billable items, with a maximum of 65535 bytes after serialization.</p>
	PriceItems []*AIGWLLMModelPriceBillingItem `json:"PriceItems,omitnil,omitempty" name:"PriceItems"`
}

func (r *ModifyCloudNativeAPIGatewayLLMModelPriceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayLLMModelPriceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	delete(f, "ModelPriceId")
	delete(f, "InputPrice")
	delete(f, "OutputPrice")
	delete(f, "PriceType")
	delete(f, "PriceUnit")
	delete(f, "Currency")
	delete(f, "CachedInputPrice")
	delete(f, "Tiers")
	delete(f, "Provider")
	delete(f, "ModelName")
	delete(f, "CustomProviderName")
	delete(f, "CustomProviderId")
	delete(f, "ExtParams")
	delete(f, "TimePeriods")
	delete(f, "DefaultPrice")
	delete(f, "SceneType")
	delete(f, "CatalogId")
	delete(f, "CatalogVersion")
	delete(f, "PriceItems")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayLLMModelPriceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayLLMModelPriceResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayLLMModelPriceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayLLMModelPriceResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayLLMModelPriceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayLLMModelPriceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayLLMModelServiceRequestParams struct {
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>ModelService ID, which is a globally unique identifier.</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>Modifies the service name, which contains 2 to 50 characters, including Chinese characters, English letters, digits, and underscores.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Modifies the default model. This parameter is required when the model selection method is `Specify`.</p>
	DefaultModel *string `json:"DefaultModel,omitnil,omitempty" name:"DefaultModel"`

	// <p>Modifies the model selection method. Options: Specify (specified model), and PassThrough (pass-through request model).</p>
	ModelSelector *string `json:"ModelSelector,omitnil,omitempty" name:"ModelSelector"`

	// <p>Modifies whether to enable model downgrade. This parameter is required when the model selection method is `Specify`.</p>
	EnableModelFallback *bool `json:"EnableModelFallback,omitnil,omitempty" name:"EnableModelFallback"`

	// <p>Modifies the fallback model rule that can be configured. This field is required when EnableSpecifyModelFallback is set to true.</p>
	ModelFallbackRule *CloudNativeAPIGatewayLLMModelFallbackRule `json:"ModelFallbackRule,omitnil,omitempty" name:"ModelFallbackRule"`

	// <p>Modifies whether to enable model parameter validation and validate the model parameter passed by the client. This field is required when the model selection mode is PassThrough.</p>
	EnableModelParamCheck *bool `json:"EnableModelParamCheck,omitnil,omitempty" name:"EnableModelParamCheck"`

	// <p>Modifies the model validation information. This field is required when EnableModelParamCheck is set to true.</p>
	ModelParamCheckRule *CloudNativeAPIGatewayLLMModelParamCheckInfo `json:"ModelParamCheckRule,omitnil,omitempty" name:"ModelParamCheckRule"`

	// <p>Modifies the description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Modifies the model service endpoint.</p>
	UpstreamURL *string `json:"UpstreamURL,omitnil,omitempty" name:"UpstreamURL"`

	// <p>Connection timeout period. Value range: [1, 3600000]. Unit: Milliseconds. Default value: 10000.</p>
	ConnectTimeout *int64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>Write timeout period. Value range: [1, 3600000]. Unit: Milliseconds. Default value: 60000.</p>
	WriteTimeout *int64 `json:"WriteTimeout,omitnil,omitempty" name:"WriteTimeout"`

	// <p>Read timeout period. Value range: [1, 3600000]. Unit: Milliseconds. Default value: 60000.</p>
	ReadTimeout *int64 `json:"ReadTimeout,omitnil,omitempty" name:"ReadTimeout"`

	// <p>Number of retries. Value range: [0, 5]. Unit: count. Default value: 0.</p>
	Retries *int64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// <p>Path concatenation mode. Valid values: FixedPath: fixed path; AutoConcat: automatic concatenation.</p>
	UpstreamUrlMode *string `json:"UpstreamUrlMode,omitnil,omitempty" name:"UpstreamUrlMode"`

	// <p>SNI</p>
	SNI *string `json:"SNI,omitnil,omitempty" name:"SNI"`

	// <p>Model service-level quota limit (RPM/TPM). Requires gateway version 3.9.4 or later.</p>
	QuotaLimit *AIGWLLMQuotaLimit `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>Tag.</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>Parameter rewrite rule.</p>
	ModelRewriteRules []*AIGWModelRewriteRule `json:"ModelRewriteRules,omitnil,omitempty" name:"ModelRewriteRules"`

	// <p>External service source ID.</p>
	ExternalInstanceId *string `json:"ExternalInstanceId,omitnil,omitempty" name:"ExternalInstanceId"`

	// <p>Other parameters.</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>Key rotation switch.</p>
	KeyRotationEnabled *bool `json:"KeyRotationEnabled,omitnil,omitempty" name:"KeyRotationEnabled"`

	// <p>Key rotation period. Unit: Days.</p>
	KeyRotationPeriodDays *uint64 `json:"KeyRotationPeriodDays,omitnil,omitempty" name:"KeyRotationPeriodDays"`

	// <p>Source service ID.</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>Namespace.</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>Service name.</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>Protocol type, such as OpenAI and Custom.</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>Custom provider name.</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>Custom model provider ID.</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>CLB configuration.</p>
	LoadBalanceConfig *AIGWLoadBalanceConfig `json:"LoadBalanceConfig,omitnil,omitempty" name:"LoadBalanceConfig"`

	// <p>Intelligent CLB configuration.</p>
	SmartBalance *AIGWSmartBalanceConfig `json:"SmartBalance,omitnil,omitempty" name:"SmartBalance"`

	// <p>Content length limit configuration.</p>
	LengthLimitConfig *AIGWLengthLimitConfig `json:"LengthLimitConfig,omitnil,omitempty" name:"LengthLimitConfig"`
}

type ModifyCloudNativeAPIGatewayLLMModelServiceRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>ModelService ID, which is a globally unique identifier.</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>Modifies the service name, which contains 2 to 50 characters, including Chinese characters, English letters, digits, and underscores.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Modifies the default model. This parameter is required when the model selection method is `Specify`.</p>
	DefaultModel *string `json:"DefaultModel,omitnil,omitempty" name:"DefaultModel"`

	// <p>Modifies the model selection method. Options: Specify (specified model), and PassThrough (pass-through request model).</p>
	ModelSelector *string `json:"ModelSelector,omitnil,omitempty" name:"ModelSelector"`

	// <p>Modifies whether to enable model downgrade. This parameter is required when the model selection method is `Specify`.</p>
	EnableModelFallback *bool `json:"EnableModelFallback,omitnil,omitempty" name:"EnableModelFallback"`

	// <p>Modifies the fallback model rule that can be configured. This field is required when EnableSpecifyModelFallback is set to true.</p>
	ModelFallbackRule *CloudNativeAPIGatewayLLMModelFallbackRule `json:"ModelFallbackRule,omitnil,omitempty" name:"ModelFallbackRule"`

	// <p>Modifies whether to enable model parameter validation and validate the model parameter passed by the client. This field is required when the model selection mode is PassThrough.</p>
	EnableModelParamCheck *bool `json:"EnableModelParamCheck,omitnil,omitempty" name:"EnableModelParamCheck"`

	// <p>Modifies the model validation information. This field is required when EnableModelParamCheck is set to true.</p>
	ModelParamCheckRule *CloudNativeAPIGatewayLLMModelParamCheckInfo `json:"ModelParamCheckRule,omitnil,omitempty" name:"ModelParamCheckRule"`

	// <p>Modifies the description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Modifies the model service endpoint.</p>
	UpstreamURL *string `json:"UpstreamURL,omitnil,omitempty" name:"UpstreamURL"`

	// <p>Connection timeout period. Value range: [1, 3600000]. Unit: Milliseconds. Default value: 10000.</p>
	ConnectTimeout *int64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>Write timeout period. Value range: [1, 3600000]. Unit: Milliseconds. Default value: 60000.</p>
	WriteTimeout *int64 `json:"WriteTimeout,omitnil,omitempty" name:"WriteTimeout"`

	// <p>Read timeout period. Value range: [1, 3600000]. Unit: Milliseconds. Default value: 60000.</p>
	ReadTimeout *int64 `json:"ReadTimeout,omitnil,omitempty" name:"ReadTimeout"`

	// <p>Number of retries. Value range: [0, 5]. Unit: count. Default value: 0.</p>
	Retries *int64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// <p>Path concatenation mode. Valid values: FixedPath: fixed path; AutoConcat: automatic concatenation.</p>
	UpstreamUrlMode *string `json:"UpstreamUrlMode,omitnil,omitempty" name:"UpstreamUrlMode"`

	// <p>SNI</p>
	SNI *string `json:"SNI,omitnil,omitempty" name:"SNI"`

	// <p>Model service-level quota limit (RPM/TPM). Requires gateway version 3.9.4 or later.</p>
	QuotaLimit *AIGWLLMQuotaLimit `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>Tag.</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>Parameter rewrite rule.</p>
	ModelRewriteRules []*AIGWModelRewriteRule `json:"ModelRewriteRules,omitnil,omitempty" name:"ModelRewriteRules"`

	// <p>External service source ID.</p>
	ExternalInstanceId *string `json:"ExternalInstanceId,omitnil,omitempty" name:"ExternalInstanceId"`

	// <p>Other parameters.</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>Key rotation switch.</p>
	KeyRotationEnabled *bool `json:"KeyRotationEnabled,omitnil,omitempty" name:"KeyRotationEnabled"`

	// <p>Key rotation period. Unit: Days.</p>
	KeyRotationPeriodDays *uint64 `json:"KeyRotationPeriodDays,omitnil,omitempty" name:"KeyRotationPeriodDays"`

	// <p>Source service ID.</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>Namespace.</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>Service name.</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>Protocol type, such as OpenAI and Custom.</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>Custom provider name.</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>Custom model provider ID.</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>CLB configuration.</p>
	LoadBalanceConfig *AIGWLoadBalanceConfig `json:"LoadBalanceConfig,omitnil,omitempty" name:"LoadBalanceConfig"`

	// <p>Intelligent CLB configuration.</p>
	SmartBalance *AIGWSmartBalanceConfig `json:"SmartBalance,omitnil,omitempty" name:"SmartBalance"`

	// <p>Content length limit configuration.</p>
	LengthLimitConfig *AIGWLengthLimitConfig `json:"LengthLimitConfig,omitnil,omitempty" name:"LengthLimitConfig"`
}

func (r *ModifyCloudNativeAPIGatewayLLMModelServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayLLMModelServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelServiceId")
	delete(f, "Name")
	delete(f, "DefaultModel")
	delete(f, "ModelSelector")
	delete(f, "EnableModelFallback")
	delete(f, "ModelFallbackRule")
	delete(f, "EnableModelParamCheck")
	delete(f, "ModelParamCheckRule")
	delete(f, "Description")
	delete(f, "UpstreamURL")
	delete(f, "ConnectTimeout")
	delete(f, "WriteTimeout")
	delete(f, "ReadTimeout")
	delete(f, "Retries")
	delete(f, "UpstreamUrlMode")
	delete(f, "SNI")
	delete(f, "QuotaLimit")
	delete(f, "Tags")
	delete(f, "ModelRewriteRules")
	delete(f, "ExternalInstanceId")
	delete(f, "ExtParams")
	delete(f, "KeyRotationEnabled")
	delete(f, "KeyRotationPeriodDays")
	delete(f, "SourceId")
	delete(f, "Namespace")
	delete(f, "ServiceName")
	delete(f, "Protocol")
	delete(f, "CustomProviderName")
	delete(f, "CustomProviderId")
	delete(f, "LoadBalanceConfig")
	delete(f, "SmartBalance")
	delete(f, "LengthLimitConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayLLMModelServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayLLMModelServiceResponseParams struct {
	// <p>Whether it is successful.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayLLMModelServiceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayLLMModelServiceResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayLLMModelServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayLLMModelServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPRouteRequestParams struct {
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Route ID</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Header matching rule.</p>
	HeaderMatch []*AIGWHeaderRule `json:"HeaderMatch,omitnil,omitempty" name:"HeaderMatch"`

	// <p>http method</p>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>Path.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>Matching rule.</p><p>Enumeration values:</p><ul><li>Exact</li><li>Prefix</li><li>Regex</li></ul>
	PathMatchType *string `json:"PathMatchType,omitnil,omitempty" name:"PathMatchType"`

	// <p>Route priority.</p>
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

type ModifyCloudNativeAPIGatewayMCPRouteRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Route ID</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Header matching rule.</p>
	HeaderMatch []*AIGWHeaderRule `json:"HeaderMatch,omitnil,omitempty" name:"HeaderMatch"`

	// <p>http method</p>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>Path.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>Matching rule.</p><p>Enumeration values:</p><ul><li>Exact</li><li>Prefix</li><li>Regex</li></ul>
	PathMatchType *string `json:"PathMatchType,omitnil,omitempty" name:"PathMatchType"`

	// <p>Route priority.</p>
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

func (r *ModifyCloudNativeAPIGatewayMCPRouteRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPRouteRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "RouteId")
	delete(f, "ServerId")
	delete(f, "Description")
	delete(f, "HeaderMatch")
	delete(f, "Methods")
	delete(f, "Path")
	delete(f, "PathMatchType")
	delete(f, "Priority")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPRouteRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPRouteResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPRouteResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPRouteResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPRouteResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPRouteResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPRouteStatusRequestParams struct {
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Route ID.</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Enablement/disablement status.</p><p>Enumeration values:</p><ul><li>Enabled: Enable</li><li>Disabled: Disable</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyCloudNativeAPIGatewayMCPRouteStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Route ID.</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Enablement/disablement status.</p><p>Enumeration values:</p><ul><li>Enabled: Enable</li><li>Disabled: Disable</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyCloudNativeAPIGatewayMCPRouteStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPRouteStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "RouteId")
	delete(f, "ServerId")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPRouteStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPRouteStatusResponseParams struct {
	// <p>Operation result.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPRouteStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPRouteStatusResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPRouteStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPRouteStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPServerACLRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service ID.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>ACL type.</p><p>Enumeration values:</p><ul><li>None: Disable</li><li>Allow: Allowlist</li><li>Deny: Blocklist</li></ul><p>Default value: None</p>
	ACLType *string `json:"ACLType,omitnil,omitempty" name:"ACLType"`

	// <p>List of consumer IDs to associate.</p>
	ACLConsumerIds []*string `json:"ACLConsumerIds,omitnil,omitempty" name:"ACLConsumerIds"`

	// <p>List of consumer group IDs to associate.</p>
	ACLConsumerGroupIds []*string `json:"ACLConsumerGroupIds,omitnil,omitempty" name:"ACLConsumerGroupIds"`
}

type ModifyCloudNativeAPIGatewayMCPServerACLRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service ID.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>ACL type.</p><p>Enumeration values:</p><ul><li>None: Disable</li><li>Allow: Allowlist</li><li>Deny: Blocklist</li></ul><p>Default value: None</p>
	ACLType *string `json:"ACLType,omitnil,omitempty" name:"ACLType"`

	// <p>List of consumer IDs to associate.</p>
	ACLConsumerIds []*string `json:"ACLConsumerIds,omitnil,omitempty" name:"ACLConsumerIds"`

	// <p>List of consumer group IDs to associate.</p>
	ACLConsumerGroupIds []*string `json:"ACLConsumerGroupIds,omitnil,omitempty" name:"ACLConsumerGroupIds"`
}

func (r *ModifyCloudNativeAPIGatewayMCPServerACLRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPServerACLRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ACLType")
	delete(f, "ACLConsumerIds")
	delete(f, "ACLConsumerGroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPServerACLRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPServerACLResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPServerACLResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPServerACLResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPServerACLResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPServerACLResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPServerAuthRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service ID.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Authentication type.</p><p>Valid values:</p><ul><li>None: No authentication.</li><li>ApiKey: API Key authentication.</li></ul>
	AuthType *string `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>JWT authentication configuration.</p>
	JWTAuthConfig *AIGWJWTAuthPluginConfig `json:"JWTAuthConfig,omitnil,omitempty" name:"JWTAuthConfig"`

	// <p>OAuth authentication configuration.</p>
	OAuthAuthConfig *AIGWOAuthAuthPluginConfig `json:"OAuthAuthConfig,omitnil,omitempty" name:"OAuthAuthConfig"`

	// <p>OIDC authentication configuration.</p>
	OIDCAuthConfig *AIGWOIDCAuthPluginConfig `json:"OIDCAuthConfig,omitnil,omitempty" name:"OIDCAuthConfig"`
}

type ModifyCloudNativeAPIGatewayMCPServerAuthRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service ID.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Authentication type.</p><p>Valid values:</p><ul><li>None: No authentication.</li><li>ApiKey: API Key authentication.</li></ul>
	AuthType *string `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>JWT authentication configuration.</p>
	JWTAuthConfig *AIGWJWTAuthPluginConfig `json:"JWTAuthConfig,omitnil,omitempty" name:"JWTAuthConfig"`

	// <p>OAuth authentication configuration.</p>
	OAuthAuthConfig *AIGWOAuthAuthPluginConfig `json:"OAuthAuthConfig,omitnil,omitempty" name:"OAuthAuthConfig"`

	// <p>OIDC authentication configuration.</p>
	OIDCAuthConfig *AIGWOIDCAuthPluginConfig `json:"OIDCAuthConfig,omitnil,omitempty" name:"OIDCAuthConfig"`
}

func (r *ModifyCloudNativeAPIGatewayMCPServerAuthRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPServerAuthRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "AuthType")
	delete(f, "JWTAuthConfig")
	delete(f, "OAuthAuthConfig")
	delete(f, "OIDCAuthConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPServerAuthRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPServerAuthResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPServerAuthResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPServerAuthResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPServerAuthResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPServerAuthResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPServerRequestParams struct {
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Display name.</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>Service id.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Backend type.</p><p>Enumeration values:</p><ul><li>MCPRegistry: MCP registry</li><li>Registry: Common registry</li><li>HostIP: Domain name or ip</li><li>VirtualMCPServer: Virtual MCP server</li><li>DNS: Private domain name</li><li>Kubernetes: Kubernetes service</li><li>Database: Database</li></ul>
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// <p>Timeout period, in milliseconds. Maximum value: 60000.</p>
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// <p>Number of retries. Maximum value: 3.</p>
	RetryCount *uint64 `json:"RetryCount,omitnil,omitempty" name:"RetryCount"`

	// <p>Registry source information.</p>
	UpstreamInfo *AIGWMCPUpstreamInfo `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// <p>Session configuration.</p>
	SessionConfig *AIGWMCPSessionConfig `json:"SessionConfig,omitnil,omitempty" name:"SessionConfig"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Whether to enable health check.</p>
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// <p>Health check configuration.</p>
	HealthCheck *AIGWHealthCheckSetting `json:"HealthCheck,omitnil,omitempty" name:"HealthCheck"`

	// <p>Whether to enable the feature of retaining the original Host.</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>Log configuration.</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>Service-level parameter rewriting configuration.</p>
	ParamRewriteConfig *AIGWMCPServerParamRewriteConfig `json:"ParamRewriteConfig,omitnil,omitempty" name:"ParamRewriteConfig"`

	// <p>Response format of the Rest2MCP service.</p><p>Enumeration values:</p><ul><li>application/json: json format</li><li>text/event-stream: Streaming transmission</li></ul>
	ResponseContentType *string `json:"ResponseContentType,omitnil,omitempty" name:"ResponseContentType"`

	// <p>Database mapping configuration.</p>
	MappingConfig *AIGWDBMappingConfig `json:"MappingConfig,omitnil,omitempty" name:"MappingConfig"`
}

type ModifyCloudNativeAPIGatewayMCPServerRequest struct {
	*tchttp.BaseRequest
	
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Display name.</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>Service id.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Backend type.</p><p>Enumeration values:</p><ul><li>MCPRegistry: MCP registry</li><li>Registry: Common registry</li><li>HostIP: Domain name or ip</li><li>VirtualMCPServer: Virtual MCP server</li><li>DNS: Private domain name</li><li>Kubernetes: Kubernetes service</li><li>Database: Database</li></ul>
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// <p>Timeout period, in milliseconds. Maximum value: 60000.</p>
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// <p>Number of retries. Maximum value: 3.</p>
	RetryCount *uint64 `json:"RetryCount,omitnil,omitempty" name:"RetryCount"`

	// <p>Registry source information.</p>
	UpstreamInfo *AIGWMCPUpstreamInfo `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// <p>Session configuration.</p>
	SessionConfig *AIGWMCPSessionConfig `json:"SessionConfig,omitnil,omitempty" name:"SessionConfig"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Whether to enable health check.</p>
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// <p>Health check configuration.</p>
	HealthCheck *AIGWHealthCheckSetting `json:"HealthCheck,omitnil,omitempty" name:"HealthCheck"`

	// <p>Whether to enable the feature of retaining the original Host.</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>Log configuration.</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>Service-level parameter rewriting configuration.</p>
	ParamRewriteConfig *AIGWMCPServerParamRewriteConfig `json:"ParamRewriteConfig,omitnil,omitempty" name:"ParamRewriteConfig"`

	// <p>Response format of the Rest2MCP service.</p><p>Enumeration values:</p><ul><li>application/json: json format</li><li>text/event-stream: Streaming transmission</li></ul>
	ResponseContentType *string `json:"ResponseContentType,omitnil,omitempty" name:"ResponseContentType"`

	// <p>Database mapping configuration.</p>
	MappingConfig *AIGWDBMappingConfig `json:"MappingConfig,omitnil,omitempty" name:"MappingConfig"`
}

func (r *ModifyCloudNativeAPIGatewayMCPServerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPServerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "DisplayName")
	delete(f, "ServerId")
	delete(f, "UpstreamType")
	delete(f, "Timeout")
	delete(f, "RetryCount")
	delete(f, "UpstreamInfo")
	delete(f, "SessionConfig")
	delete(f, "Description")
	delete(f, "EnableHealthCheck")
	delete(f, "HealthCheck")
	delete(f, "PreserveHost")
	delete(f, "LogConfig")
	delete(f, "ParamRewriteConfig")
	delete(f, "ResponseContentType")
	delete(f, "MappingConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPServerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPServerResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPServerResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPServerResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPServerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPServerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPServerStatusRequestParams struct {
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>mcp server id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>mcp server status.</p><p>Enumeration values:</p><ul><li>Online: Online</li><li>Offline: Offline</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyCloudNativeAPIGatewayMCPServerStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>mcp server id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>mcp server status.</p><p>Enumeration values:</p><ul><li>Online: Online</li><li>Offline: Offline</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyCloudNativeAPIGatewayMCPServerStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPServerStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPServerStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPServerStatusResponseParams struct {
	// <p>Creation result.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPServerStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPServerStatusResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPServerStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPServerStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPToolACLRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service ID.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>MCP tool ID.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>Authentication type.</p><p>Valid values:</p><ul><li>None: Inherits the server authentication type.</li><li>Allow: Allowlist.</li><li>Deny: Blocklist.</li></ul>
	ACLType *string `json:"ACLType,omitnil,omitempty" name:"ACLType"`

	// <p>List of consumer IDs to associate.</p>
	ACLConsumerIds []*string `json:"ACLConsumerIds,omitnil,omitempty" name:"ACLConsumerIds"`

	// <p>List of consumer group IDs to associate.</p>
	ACLConsumerGroupIds []*string `json:"ACLConsumerGroupIds,omitnil,omitempty" name:"ACLConsumerGroupIds"`
}

type ModifyCloudNativeAPIGatewayMCPToolACLRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP service ID.</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>MCP tool ID.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>Authentication type.</p><p>Valid values:</p><ul><li>None: Inherits the server authentication type.</li><li>Allow: Allowlist.</li><li>Deny: Blocklist.</li></ul>
	ACLType *string `json:"ACLType,omitnil,omitempty" name:"ACLType"`

	// <p>List of consumer IDs to associate.</p>
	ACLConsumerIds []*string `json:"ACLConsumerIds,omitnil,omitempty" name:"ACLConsumerIds"`

	// <p>List of consumer group IDs to associate.</p>
	ACLConsumerGroupIds []*string `json:"ACLConsumerGroupIds,omitnil,omitempty" name:"ACLConsumerGroupIds"`
}

func (r *ModifyCloudNativeAPIGatewayMCPToolACLRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPToolACLRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ToolId")
	delete(f, "ACLType")
	delete(f, "ACLConsumerIds")
	delete(f, "ACLConsumerGroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPToolACLRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPToolACLResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPToolACLResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPToolACLResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPToolACLResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPToolACLResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPToolRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>Tool name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Path.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>Message format.</p>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>Request method.</p><p>Enumeration values:</p><ul><li>GET</li><li>PUT</li><li>POST</li><li>DELETE</li><li>PATCH</li></ul>
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>Display.</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>Input parameters.</p>
	InputParams []*CNAPIGwMCPToolParam `json:"InputParams,omitnil,omitempty" name:"InputParams"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>tool version.</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

type ModifyCloudNativeAPIGatewayMCPToolRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>Tool name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Path.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>Message format.</p>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>Request method.</p><p>Enumeration values:</p><ul><li>GET</li><li>PUT</li><li>POST</li><li>DELETE</li><li>PATCH</li></ul>
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>Display.</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>Input parameters.</p>
	InputParams []*CNAPIGwMCPToolParam `json:"InputParams,omitnil,omitempty" name:"InputParams"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>tool version.</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

func (r *ModifyCloudNativeAPIGatewayMCPToolRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPToolRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ToolId")
	delete(f, "Name")
	delete(f, "Path")
	delete(f, "ContentType")
	delete(f, "Method")
	delete(f, "DisplayName")
	delete(f, "InputParams")
	delete(f, "Description")
	delete(f, "ToolVersion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPToolRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPToolResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPToolResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPToolResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPToolResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPToolResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPToolStatusRequestParams struct {
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>mcp server id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>mcp tool status.</p><p>Enumeration values:</p><ul><li>Enable: enable</li><li>Disable: disable</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>mcp tool id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`
}

type ModifyCloudNativeAPIGatewayMCPToolStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>Instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>mcp server id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>mcp tool status.</p><p>Enumeration values:</p><ul><li>Enable: enable</li><li>Disable: disable</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>mcp tool id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`
}

func (r *ModifyCloudNativeAPIGatewayMCPToolStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPToolStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "Status")
	delete(f, "ToolId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPToolStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPToolStatusResponseParams struct {
	// <p>Creation result.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPToolStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPToolStatusResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPToolStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPToolStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewaySecretKeyRequestParams struct {
	// Instance ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Key name
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// Key id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// Description, within 200 characters.
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type ModifyCloudNativeAPIGatewaySecretKeyRequest struct {
	*tchttp.BaseRequest
	
	// Instance ID.
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Key name
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// Key id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// Description, within 200 characters.
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *ModifyCloudNativeAPIGatewaySecretKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewaySecretKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "SecretKeyId")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewaySecretKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewaySecretKeyResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewaySecretKeyResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewaySecretKeyResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewaySecretKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewaySecretKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveCloudNativeAPIGatewayConsumerGroupAuthRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Authorized resource type.</p><p>Enumeration values:</p><ul><li>ModelAPI: model API</li><li>MCPServer: MCP Server</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>ID of the corresponding resource.</p><ul><li>When ResourceType=ModelAPI, it is the model API ID.</li><li>When ResourceType=MCPServer, it is the MCP Server ID.</li></ul>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>List of consumer group IDs (each ID starting with cg-), with a length of 1 to 10.</p>
	ConsumerGroupIds []*string `json:"ConsumerGroupIds,omitnil,omitempty" name:"ConsumerGroupIds"`
}

type RemoveCloudNativeAPIGatewayConsumerGroupAuthRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Authorized resource type.</p><p>Enumeration values:</p><ul><li>ModelAPI: model API</li><li>MCPServer: MCP Server</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>ID of the corresponding resource.</p><ul><li>When ResourceType=ModelAPI, it is the model API ID.</li><li>When ResourceType=MCPServer, it is the MCP Server ID.</li></ul>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>List of consumer group IDs (each ID starting with cg-), with a length of 1 to 10.</p>
	ConsumerGroupIds []*string `json:"ConsumerGroupIds,omitnil,omitempty" name:"ConsumerGroupIds"`
}

func (r *RemoveCloudNativeAPIGatewayConsumerGroupAuthRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveCloudNativeAPIGatewayConsumerGroupAuthRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "ResourceId")
	delete(f, "ConsumerGroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RemoveCloudNativeAPIGatewayConsumerGroupAuthRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveCloudNativeAPIGatewayConsumerGroupAuthResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RemoveCloudNativeAPIGatewayConsumerGroupAuthResponse struct {
	*tchttp.BaseResponse
	Response *RemoveCloudNativeAPIGatewayConsumerGroupAuthResponseParams `json:"Response"`
}

func (r *RemoveCloudNativeAPIGatewayConsumerGroupAuthResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveCloudNativeAPIGatewayConsumerGroupAuthResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveCloudNativeAPIGatewayConsumerInGroupRequestParams struct {
	// Gateway instance ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Consumer group ID (starting with cg-).</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>List of consumer IDs, with a length of 1 to 10.</p>
	ConsumerIds []*string `json:"ConsumerIds,omitnil,omitempty" name:"ConsumerIds"`
}

type RemoveCloudNativeAPIGatewayConsumerInGroupRequest struct {
	*tchttp.BaseRequest
	
	// Gateway instance ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Consumer group ID (starting with cg-).</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>List of consumer IDs, with a length of 1 to 10.</p>
	ConsumerIds []*string `json:"ConsumerIds,omitnil,omitempty" name:"ConsumerIds"`
}

func (r *RemoveCloudNativeAPIGatewayConsumerInGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveCloudNativeAPIGatewayConsumerInGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerGroupId")
	delete(f, "ConsumerIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RemoveCloudNativeAPIGatewayConsumerInGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveCloudNativeAPIGatewayConsumerInGroupResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RemoveCloudNativeAPIGatewayConsumerInGroupResponse struct {
	*tchttp.BaseResponse
	Response *RemoveCloudNativeAPIGatewayConsumerInGroupResponseParams `json:"Response"`
}

func (r *RemoveCloudNativeAPIGatewayConsumerInGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveCloudNativeAPIGatewayConsumerInGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RollbackCloudNativeAPIGatewayMCPToolVersionRequestParams struct {
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>mcp tool version.</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

type RollbackCloudNativeAPIGatewayMCPToolVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance id.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Tool id.</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>mcp tool version.</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

func (r *RollbackCloudNativeAPIGatewayMCPToolVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RollbackCloudNativeAPIGatewayMCPToolVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ToolId")
	delete(f, "ToolVersion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RollbackCloudNativeAPIGatewayMCPToolVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RollbackCloudNativeAPIGatewayMCPToolVersionResponseParams struct {
	// <p>Operation result.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RollbackCloudNativeAPIGatewayMCPToolVersionResponse struct {
	*tchttp.BaseResponse
	Response *RollbackCloudNativeAPIGatewayMCPToolVersionResponseParams `json:"Response"`
}

func (r *RollbackCloudNativeAPIGatewayMCPToolVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RollbackCloudNativeAPIGatewayMCPToolVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnbindCloudNativeAPIGatewaySecretKeyRequestParams struct {
	// Gateway instance ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Resource type.
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// Resource ID. Currently, at most one is supported.
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// Key id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

type UnbindCloudNativeAPIGatewaySecretKeyRequest struct {
	*tchttp.BaseRequest
	
	// Gateway instance ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// Resource type.
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// Resource ID. Currently, at most one is supported.
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// Key id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

func (r *UnbindCloudNativeAPIGatewaySecretKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindCloudNativeAPIGatewaySecretKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "ResourceIds")
	delete(f, "SecretKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UnbindCloudNativeAPIGatewaySecretKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnbindCloudNativeAPIGatewaySecretKeyResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UnbindCloudNativeAPIGatewaySecretKeyResponse struct {
	*tchttp.BaseResponse
	Response *UnbindCloudNativeAPIGatewaySecretKeyResponseParams `json:"Response"`
}

func (r *UnbindCloudNativeAPIGatewaySecretKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindCloudNativeAPIGatewaySecretKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateCloudNativeAPIGatewayMCPToolsRequestParams struct {
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	MCPServerId *string `json:"MCPServerId,omitnil,omitempty" name:"MCPServerId"`

	// <p>List of MCP Tools to import.</p>
	Tools []*CNAPIGwMCPTool `json:"Tools,omitnil,omitempty" name:"Tools"`
}

type UpdateCloudNativeAPIGatewayMCPToolsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Gateway instance ID.</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	MCPServerId *string `json:"MCPServerId,omitnil,omitempty" name:"MCPServerId"`

	// <p>List of MCP Tools to import.</p>
	Tools []*CNAPIGwMCPTool `json:"Tools,omitnil,omitempty" name:"Tools"`
}

func (r *UpdateCloudNativeAPIGatewayMCPToolsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateCloudNativeAPIGatewayMCPToolsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "MCPServerId")
	delete(f, "Tools")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateCloudNativeAPIGatewayMCPToolsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateCloudNativeAPIGatewayMCPToolsResponseParams struct {
	// <p>ID of the import task.</p>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateCloudNativeAPIGatewayMCPToolsResponse struct {
	*tchttp.BaseResponse
	Response *UpdateCloudNativeAPIGatewayMCPToolsResponseParams `json:"Response"`
}

func (r *UpdateCloudNativeAPIGatewayMCPToolsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateCloudNativeAPIGatewayMCPToolsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}