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
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/json"
)

type AgentMetricChart struct {
	// <p>Chart ID</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Chart title</p>
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// <p>Unit</p>
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// <p>Whether multiple curves are displayed</p>
	IsMultiLine *bool `json:"IsMultiLine,omitnil,omitempty" name:"IsMultiLine"`

	// <p>List of time series data points</p>
	Series []*AgentMetricPoint `json:"Series,omitnil,omitempty" name:"Series"`
}

type AgentMetricPoint struct {
	// <p>Unix timestamp in seconds</p>
	Name *int64 `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Metric value</p>
	Data *float64 `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>Series name in multi-curve scenarios</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type AgentOverviewItem struct {
	// <p>Metric identifier, such as agent_call, model_call, model_error_rate, model_avg_latency, token_total, and avg_token_per_model.</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Metric display name.</p>
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// <p>Metric value.</p>
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>Unit, such as % and s.</p>
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// <p>Percentage change compared to the previous period or the same period last year.</p>
	Yoy *float64 `json:"Yoy,omitnil,omitempty" name:"Yoy"`

	// <p>Change semantics: higherIsBetter or lowerIsBetter.</p>
	DeltaSemantic *string `json:"DeltaSemantic,omitnil,omitempty" name:"DeltaSemantic"`
}

type AgentZoneProjectMetric struct {
	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Project name.</p>
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// <p>Number of Agent calls.</p>
	AgentCall *int64 `json:"AgentCall,omitnil,omitempty" name:"AgentCall"`

	// <p>Number of model calls.</p>
	ModelCall *int64 `json:"ModelCall,omitnil,omitempty" name:"ModelCall"`
}

type AnalysisFilter struct {
	// <p>Filter field name, such as domain, host, and functionName.</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Operator: equals, notEquals, include, notInclude, startWith, notStartWith, endWith, notEndWith.</p>
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// <p>List of filter values.</p>
	Value []*string `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type BindDatabaseRequestParams struct {
	// <p>Workspace ID. It must belong to the current account.</p><p>Makers site ID. The site guard is used to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the platform-managed PostgreSQL database. The database must be in the READY state.</p><p>Database ID. Only databases in the READY state can be bound.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Project ID.</p><p>Project ID. It must be in the same site as the database.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Environment variable prefix. It must start with a letter and contain only letters, digits, and underscores, with a maximum length of 63 characters. It must be unique within a project. Default value: MY_PG.</p><p>Environment variable prefix. Default value: MY_PG. It must match ^[A-Za-z][A-Za-z0-9_]{0,62}$ and be unique within a project.</p>
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`
}

type BindDatabaseRequest struct {
	*tchttp.BaseRequest
	
	// <p>Workspace ID. It must belong to the current account.</p><p>Makers site ID. The site guard is used to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the platform-managed PostgreSQL database. The database must be in the READY state.</p><p>Database ID. Only databases in the READY state can be bound.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Project ID.</p><p>Project ID. It must be in the same site as the database.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Environment variable prefix. It must start with a letter and contain only letters, digits, and underscores, with a maximum length of 63 characters. It must be unique within a project. Default value: MY_PG.</p><p>Environment variable prefix. Default value: MY_PG. It must match ^[A-Za-z][A-Za-z0-9_]{0,62}$ and be unique within a project.</p>
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`
}

func (r *BindDatabaseRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindDatabaseRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	delete(f, "ProjectId")
	delete(f, "Alias")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BindDatabaseRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindDatabaseResponseParams struct {
	// <p>Binding record ID, starting with pgbind-.</p><p>Binding record ID, starting with pgbind-</p>
	BindingId *string `json:"BindingId,omitnil,omitempty" name:"BindingId"`

	// <p>ID of the platform-managed PostgreSQL database.</p><p>Database ID</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Project ID.</p><p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Prefix of the bound environment variable.</p><p>Alias</p>
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// <p>Creation time.</p><p>Creation time, in ISO 8601 format</p>
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BindDatabaseResponse struct {
	*tchttp.BaseResponse
	Response *BindDatabaseResponseParams `json:"Response"`
}

func (r *BindDatabaseResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindDatabaseResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindKVNamespaceToProjectRequestParams struct {
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the KV namespace under the site. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>ID of the project under the same site. It must contain at least one non-whitespace character.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Binding variable name. It contains 1 to 63 letters, digits, or underscores, and cannot start with a digit. The exact name MAKERS_KV_CACHE is reserved for cache (case-sensitive).</p>
	VarName *string `json:"VarName,omitnil,omitempty" name:"VarName"`
}

type BindKVNamespaceToProjectRequest struct {
	*tchttp.BaseRequest
	
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the KV namespace under the site. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>ID of the project under the same site. It must contain at least one non-whitespace character.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Binding variable name. It contains 1 to 63 letters, digits, or underscores, and cannot start with a digit. The exact name MAKERS_KV_CACHE is reserved for cache (case-sensitive).</p>
	VarName *string `json:"VarName,omitnil,omitempty" name:"VarName"`
}

func (r *BindKVNamespaceToProjectRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindKVNamespaceToProjectRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	delete(f, "ProjectId")
	delete(f, "VarName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BindKVNamespaceToProjectRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindKVNamespaceToProjectResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BindKVNamespaceToProjectResponse struct {
	*tchttp.BaseResponse
	Response *BindKVNamespaceToProjectResponseParams `json:"Response"`
}

func (r *BindKVNamespaceToProjectResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindKVNamespaceToProjectResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type BlobStoragePoint struct {
	// <p>Snapshot time.</p>
	SnapshotTime *string `json:"SnapshotTime,omitnil,omitempty" name:"SnapshotTime"`

	// <p>Total storage size, in bytes.</p>
	TotalSizeBytes *int64 `json:"TotalSizeBytes,omitnil,omitempty" name:"TotalSizeBytes"`

	// <p>Total number of objects.</p>
	ObjectCount *int64 `json:"ObjectCount,omitnil,omitempty" name:"ObjectCount"`
}

type BlobTimeSeriesItem struct {
	// <p>Time bucket identifier.</p>
	TimeBucket *string `json:"TimeBucket,omitnil,omitempty" name:"TimeBucket"`

	// <p>Number of simple (read) operations.</p>
	SimpleOps *int64 `json:"SimpleOps,omitnil,omitempty" name:"SimpleOps"`

	// <p>Number of complex (write) operations.</p>
	ComplexOps *int64 `json:"ComplexOps,omitnil,omitempty" name:"ComplexOps"`

	// <p>Public network outbound traffic (bytes).</p>
	EgressBytes *int64 `json:"EgressBytes,omitnil,omitempty" name:"EgressBytes"`

	// <p>Inbound traffic (bytes).</p>
	IngressBytes *int64 `json:"IngressBytes,omitnil,omitempty" name:"IngressBytes"`
}

// Predefined struct for user
type BlockProjectRequestParams struct {
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Operation type. Currently, Ban indicates blocking a project, and Normal indicates unblocking a project.</p><p>Valid values:</p><ul><li>Ban: Block a project.</li><li>Normal: Unblock a project.</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type BlockProjectRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Operation type. Currently, Ban indicates blocking a project, and Normal indicates unblocking a project.</p><p>Valid values:</p><ul><li>Ban: Block a project.</li><li>Normal: Unblock a project.</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *BlockProjectRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BlockProjectRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BlockProjectRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BlockProjectResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BlockProjectResponse struct {
	*tchttp.BaseResponse
	Response *BlockProjectResponseParams `json:"Response"`
}

func (r *BlockProjectResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BlockProjectResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelDeploymentRequestParams struct {
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Deployment ID. Only deployments in Pending or Process status can be canceled.</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

type CancelDeploymentRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Deployment ID. Only deployments in Pending or Process status can be canceled.</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

func (r *CancelDeploymentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelDeploymentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "DeploymentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CancelDeploymentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelDeploymentResponseParams struct {
	// <p>ID of the canceled deployment</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CancelDeploymentResponse struct {
	*tchttp.BaseResponse
	Response *CancelDeploymentResponseParams `json:"Response"`
}

func (r *CancelDeploymentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelDeploymentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CloudFunctionErrorRatePoint struct {
	// <p>Bucket start time, UTC timestamp in milliseconds</p>
	Ts *int64 `json:"Ts,omitnil,omitempty" name:"Ts"`

	// <p>Number of failed requests</p>
	ErrorCount *int64 `json:"ErrorCount,omitnil,omitempty" name:"ErrorCount"`

	// <p>Total number of requests</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Error rate (0–1)</p>
	ErrorRate *float64 `json:"ErrorRate,omitnil,omitempty" name:"ErrorRate"`
}

type CloudFunctionMaxAvgPoint struct {
	// <p>Bucket start time in UTC milliseconds.</p>
	Ts *int64 `json:"Ts,omitnil,omitempty" name:"Ts"`

	// <p>Peak value in the interval.</p>
	Max *float64 `json:"Max,omitnil,omitempty" name:"Max"`

	// <p>Average value in the interval. If there are no invocations, the value is null.</p>
	Avg *float64 `json:"Avg,omitnil,omitempty" name:"Avg"`
}

type CloudFunctionMemDurationPoint struct {
	// <p>Bucket start time in UTC milliseconds timestamp.</p>
	Ts *int64 `json:"Ts,omitnil,omitempty" name:"Ts"`

	// <p>Resource usage (MB·ms).</p>
	Sum *float64 `json:"Sum,omitnil,omitempty" name:"Sum"`

	// <p>Billing unit: GB·s.</p>
	GbSeconds *float64 `json:"GbSeconds,omitnil,omitempty" name:"GbSeconds"`
}

type CloudFunctionMetricsData struct {
	// <p>Aggregation granularity: 5min, hour, and day.</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>Site region: mainland or intl.</p>
	Site *string `json:"Site,omitnil,omitempty" name:"Site"`

	// <p>Project type echo: cloud_function or agent. If not passed, the value is null.</p>
	ProjectType *string `json:"ProjectType,omitnil,omitempty" name:"ProjectType"`

	// <p>Query scope</p>
	Scope *CloudFunctionMetricsScope `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Aligned query start UTC timestamp in milliseconds</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Aligned query end UTC timestamp in milliseconds</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Time series data of each metric</p>
	Series *CloudFunctionMetricsSeries `json:"Series,omitnil,omitempty" name:"Series"`
}

type CloudFunctionMetricsScope struct {
	// <p>Account AppId.</p>
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>Site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type CloudFunctionMetricsSeries struct {
	// <p>Invocation count time series</p>
	RequestCount []*CloudFunctionRequestCountPoint `json:"RequestCount,omitnil,omitempty" name:"RequestCount"`

	// <p>Execution duration (ms) time series</p>
	Duration []*CloudFunctionMaxAvgPoint `json:"Duration,omitnil,omitempty" name:"Duration"`

	// <p>Memory usage time series</p>
	MemUsage []*CloudFunctionMaxAvgPoint `json:"MemUsage,omitnil,omitempty" name:"MemUsage"`

	// <p>Resource usage time series</p>
	MemDuration []*CloudFunctionMemDurationPoint `json:"MemDuration,omitnil,omitempty" name:"MemDuration"`

	// <p>Status code distribution time series</p>
	StatusCode []*CloudFunctionStatusCodePoint `json:"StatusCode,omitnil,omitempty" name:"StatusCode"`

	// <p>Top request paths</p>
	PathTop []*CloudFunctionPathTopItem `json:"PathTop,omitnil,omitempty" name:"PathTop"`

	// <p>Error rate time series</p>
	ErrorRate []*CloudFunctionErrorRatePoint `json:"ErrorRate,omitnil,omitempty" name:"ErrorRate"`
}

type CloudFunctionPathTopItem struct {
	// <p>Request path.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>Number of calls.</p>
	Calls *int64 `json:"Calls,omitnil,omitempty" name:"Calls"`
}

type CloudFunctionProjectRequestCountData struct {
	// <p>Site region. Valid values: mainland and intl.</p>
	Site *string `json:"Site,omitnil,omitempty" name:"Site"`

	// <p>Query scope.</p>
	Scope *CloudFunctionProjectRequestCountScope `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Aligned query start UTC timestamp in milliseconds.</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>Aligned query end UTC timestamp in milliseconds.</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>List of projects sorted by request count in descending order, with a maximum of 1,000 entries.</p>
	Items []*CloudFunctionProjectRequestCountItem `json:"Items,omitnil,omitempty" name:"Items"`
}

type CloudFunctionProjectRequestCountItem struct {
	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Total number of requests within the time range.</p>
	RequestCount *int64 `json:"RequestCount,omitnil,omitempty" name:"RequestCount"`
}

type CloudFunctionProjectRequestCountScope struct {
	// <p>Account AppId</p>
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>Site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project type: cloud_function or agent</p>
	ProjectType *string `json:"ProjectType,omitnil,omitempty" name:"ProjectType"`
}

type CloudFunctionRequestCountPoint struct {
	// <p>Bucket start UTC timestamp in milliseconds</p>
	Ts *int64 `json:"Ts,omitnil,omitempty" name:"Ts"`

	// <p>Number of calls</p>
	Value *int64 `json:"Value,omitnil,omitempty" name:"Value"`
}

type CloudFunctionStatusCodePoint struct {
	// <p>Bucket start UTC timestamp in milliseconds</p>
	Ts *int64 `json:"Ts,omitnil,omitempty" name:"Ts"`

	// <p>Number of 2xx responses</p>
	Code2xx *int64 `json:"Code2xx,omitnil,omitempty" name:"Code2xx"`

	// <p>Number of 3xx responses</p>
	Code3xx *int64 `json:"Code3xx,omitnil,omitempty" name:"Code3xx"`

	// <p>Number of 4xx responses</p>
	Code4xx *int64 `json:"Code4xx,omitnil,omitempty" name:"Code4xx"`

	// <p>Number of 5xx responses</p>
	Code5xx *int64 `json:"Code5xx,omitnil,omitempty" name:"Code5xx"`
}

type CosCredentials struct {
	// <p>Temporary SecretId</p>
	TmpSecretId *string `json:"TmpSecretId,omitnil,omitempty" name:"TmpSecretId"`

	// <p>Temporary SecretKey</p>
	TmpSecretKey *string `json:"TmpSecretKey,omitnil,omitempty" name:"TmpSecretKey"`

	// <p>Temporary Token</p>
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`
}

// Predefined struct for user
type CreateDatabaseRequestParams struct {
	// <p>Workspace ID. It must belong to the current account.</p><p>Makers site ID. The site guard is used to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Database name. It must be 1–31 characters long, start with a lowercase letter, and contain only lowercase letters, digits, or underscores. Reserved words are not allowed.</p><p>Database name. It can contain up to 31 characters and must match ^[a-z][a-z0-9_]{0,30}$. Reserved words are not allowed.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Database region: ap-guangzhou or ap-singapore. It cannot be replaced by the common parameter Region.</p><p>Region where the database resides. Valid values: ap-guangzhou and ap-singapore.</p>
	DatabaseRegion *string `json:"DatabaseRegion,omitnil,omitempty" name:"DatabaseRegion"`

	// <p>ID of the project to bind. If omitted, no project is bound.</p><p>Project ID. If not specified, no project is bound. If specified, the project is bound after the database becomes READY, and the alias defaults to Name.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Binding alias. It takes effect only when ProjectId is specified. Default value: Name. It must be unique within the same project.</p><p>It takes effect only when ProjectId is also specified. Default value: Name. It must match ^[A-Za-z][A-Za-z0-9_]{0,62}$ and be unique within the same project.</p>
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// <p>Display name. It can contain up to 128 characters. Default value: Name.</p><p>Display name. It can contain up to 128 characters. Default value: Name.</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`
}

type CreateDatabaseRequest struct {
	*tchttp.BaseRequest
	
	// <p>Workspace ID. It must belong to the current account.</p><p>Makers site ID. The site guard is used to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Database name. It must be 1–31 characters long, start with a lowercase letter, and contain only lowercase letters, digits, or underscores. Reserved words are not allowed.</p><p>Database name. It can contain up to 31 characters and must match ^[a-z][a-z0-9_]{0,30}$. Reserved words are not allowed.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Database region: ap-guangzhou or ap-singapore. It cannot be replaced by the common parameter Region.</p><p>Region where the database resides. Valid values: ap-guangzhou and ap-singapore.</p>
	DatabaseRegion *string `json:"DatabaseRegion,omitnil,omitempty" name:"DatabaseRegion"`

	// <p>ID of the project to bind. If omitted, no project is bound.</p><p>Project ID. If not specified, no project is bound. If specified, the project is bound after the database becomes READY, and the alias defaults to Name.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Binding alias. It takes effect only when ProjectId is specified. Default value: Name. It must be unique within the same project.</p><p>It takes effect only when ProjectId is also specified. Default value: Name. It must match ^[A-Za-z][A-Za-z0-9_]{0,62}$ and be unique within the same project.</p>
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// <p>Display name. It can contain up to 128 characters. Default value: Name.</p><p>Display name. It can contain up to 128 characters. Default value: Name.</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`
}

func (r *CreateDatabaseRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDatabaseRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Name")
	delete(f, "DatabaseRegion")
	delete(f, "ProjectId")
	delete(f, "Alias")
	delete(f, "DisplayName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDatabaseRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDatabaseResponseParams struct {
	// <p>ID of the platform-hosted PostgreSQL database.</p><p>ID of the platform-hosted PostgreSQL database, consisting of "makers-" plus 8 lowercase letters or digits.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Database name.</p><p>Database name</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Display name of the database.</p><p>Display name</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>Active plan based on which the quota is calculated.</p><p>Plan derived from the site. Valid values: plan-free, plan-makers-pro, and plan-makers-business. The maximum number of databases is calculated based on this plan.</p>
	Plan *string `json:"Plan,omitnil,omitempty" name:"Plan"`

	// <p>Region where the database resides, not the region for public request access.</p><p>Region where the database resides. Valid values: ap-guangzhou and ap-singapore. This is the database region, not the public parameter Region.</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>Workspace to which the database belongs.</p><p>Site to which the database belongs</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Database status. Valid values: CREATING, READY, MIGRATING, DELETING, DELETED, and FAILED.</p><p>Database status. Valid values: CREATING, READY, MIGRATING, DELETING, DELETED, and FAILED</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Error code for database creation failure, for example, ProvisionFailed. It is null when the operation succeeds.</p><p>Error code. It is empty when the operation succeeds</p>
	FailureCode *string `json:"FailureCode,omitnil,omitempty" name:"FailureCode"`

	// <p>Indicates whether the database is set to read-only due to storage exceeding the limit. It is false when the read fails.</p><p>It is true when the storage reaches the quota and the database has been set to read-only. It is false when the query fails.</p>
	StorageOverLimit *bool `json:"StorageOverLimit,omitnil,omitempty" name:"StorageOverLimit"`

	// <p>Data API hostname. It is not returned when unavailable.</p><p>Data API hostname. It is not returned when the region is unknown.</p>
	DataApiHost *string `json:"DataApiHost,omitnil,omitempty" name:"DataApiHost"`

	// <p>Data API URL. It is not returned when unavailable.</p><p>Data API URL, https://{DataApiHost}/rest/v1. It is not returned when the region is unknown.</p>
	DataApiUrl *string `json:"DataApiUrl,omitnil,omitempty" name:"DataApiUrl"`

	// <p>Public Data API key, starting with pk_. It is not returned when unavailable.</p><p>Public Data API key, starting with pk_. It is not returned when it is not in the ledger. The sk_ key is only issued in RevealDatabaseCredential.</p>
	PublishableKey *string `json:"PublishableKey,omitnil,omitempty" name:"PublishableKey"`

	// <p>Creation time.</p><p>Creation time, in ISO 8601 format.</p>
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// <p>Last modification time.</p><p>Last modification time, in ISO 8601 format.</p>
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDatabaseResponse struct {
	*tchttp.BaseResponse
	Response *CreateDatabaseResponseParams `json:"Response"`
}

func (r *CreateDatabaseResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDatabaseResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDeploymentRequestParams struct {
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Trigger source. Valid values: Github, ReDeploy, Api, Webhook, Upload, Coding, Gitee, and Gitlab.</p>
	ViaMeta *string `json:"ViaMeta,omitnil,omitempty" name:"ViaMeta"`

	// <p>Environment slug. Valid values: Production, Preview, or a custom environment.</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>Code source. Pass in Upload for uploaded artifacts.</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Artifact type. Valid values: Zip and Folder.</p>
	DistType *string `json:"DistType,omitnil,omitempty" name:"DistType"`

	// <p>Object path of the uploaded artifact in the temporary bucket.</p>
	TempBucketPath *string `json:"TempBucketPath,omitnil,omitempty" name:"TempBucketPath"`

	// <p>Build branch.</p>
	RepoBranch *string `json:"RepoBranch,omitnil,omitempty" name:"RepoBranch"`

	// <p>Commit hash.</p>
	RepoCommitHash *string `json:"RepoCommitHash,omitnil,omitempty" name:"RepoCommitHash"`

	// <p>Commit message.</p>
	RepoCommitMsg *string `json:"RepoCommitMsg,omitnil,omitempty" name:"RepoCommitMsg"`

	// <p>Build source.</p>
	BuildFrom *string `json:"BuildFrom,omitnil,omitempty" name:"BuildFrom"`

	// <p>Template ID.</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>Build specifications. Currently, the server still reads from edgeone.json. This field is reserved for now.</p>
	CiSpec *string `json:"CiSpec,omitnil,omitempty" name:"CiSpec"`
}

type CreateDeploymentRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Trigger source. Valid values: Github, ReDeploy, Api, Webhook, Upload, Coding, Gitee, and Gitlab.</p>
	ViaMeta *string `json:"ViaMeta,omitnil,omitempty" name:"ViaMeta"`

	// <p>Environment slug. Valid values: Production, Preview, or a custom environment.</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>Code source. Pass in Upload for uploaded artifacts.</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Artifact type. Valid values: Zip and Folder.</p>
	DistType *string `json:"DistType,omitnil,omitempty" name:"DistType"`

	// <p>Object path of the uploaded artifact in the temporary bucket.</p>
	TempBucketPath *string `json:"TempBucketPath,omitnil,omitempty" name:"TempBucketPath"`

	// <p>Build branch.</p>
	RepoBranch *string `json:"RepoBranch,omitnil,omitempty" name:"RepoBranch"`

	// <p>Commit hash.</p>
	RepoCommitHash *string `json:"RepoCommitHash,omitnil,omitempty" name:"RepoCommitHash"`

	// <p>Commit message.</p>
	RepoCommitMsg *string `json:"RepoCommitMsg,omitnil,omitempty" name:"RepoCommitMsg"`

	// <p>Build source.</p>
	BuildFrom *string `json:"BuildFrom,omitnil,omitempty" name:"BuildFrom"`

	// <p>Template ID.</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>Build specifications. Currently, the server still reads from edgeone.json. This field is reserved for now.</p>
	CiSpec *string `json:"CiSpec,omitnil,omitempty" name:"CiSpec"`
}

func (r *CreateDeploymentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDeploymentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "ViaMeta")
	delete(f, "Env")
	delete(f, "Provider")
	delete(f, "DistType")
	delete(f, "TempBucketPath")
	delete(f, "RepoBranch")
	delete(f, "RepoCommitHash")
	delete(f, "RepoCommitMsg")
	delete(f, "BuildFrom")
	delete(f, "TemplateId")
	delete(f, "CiSpec")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateDeploymentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateDeploymentResponseParams struct {
	// <p>Deployment ID.</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateDeploymentResponse struct {
	*tchttp.BaseResponse
	Response *CreateDeploymentResponseParams `json:"Response"`
}

func (r *CreateDeploymentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateDeploymentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEnvironmentRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Environment name, 2–32 characters</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Environment identifier, 2–32 characters. Only letters, digits, and hyphens are supported, and it must start and end with a letter or digit. It is unique within a project (case-insensitive). If not passed, it is automatically generated from Name.</p>
	Slug *string `json:"Slug,omitnil,omitempty" name:"Slug"`

	// <p>List of associated Git branch rules. glob wildcards are supported, and each rule can contain up to 255 characters. Branch rules cannot overlap with those of other environments in the project. If not passed, it is empty by default.</p>
	Branches []*string `json:"Branches,omitnil,omitempty" name:"Branches"`

	// <p>Whether to automatically deploy when a push is made to the associated branch. Default value: false.</p>
	AutoDeploy *bool `json:"AutoDeploy,omitnil,omitempty" name:"AutoDeploy"`

	// <p>Environment-specific environment variables. After creation, the scope is fixed to the current environment.</p>
	EnvVars []*EnvironmentVariableInput `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`
}

type CreateEnvironmentRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Environment name, 2–32 characters</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Environment identifier, 2–32 characters. Only letters, digits, and hyphens are supported, and it must start and end with a letter or digit. It is unique within a project (case-insensitive). If not passed, it is automatically generated from Name.</p>
	Slug *string `json:"Slug,omitnil,omitempty" name:"Slug"`

	// <p>List of associated Git branch rules. glob wildcards are supported, and each rule can contain up to 255 characters. Branch rules cannot overlap with those of other environments in the project. If not passed, it is empty by default.</p>
	Branches []*string `json:"Branches,omitnil,omitempty" name:"Branches"`

	// <p>Whether to automatically deploy when a push is made to the associated branch. Default value: false.</p>
	AutoDeploy *bool `json:"AutoDeploy,omitnil,omitempty" name:"AutoDeploy"`

	// <p>Environment-specific environment variables. After creation, the scope is fixed to the current environment.</p>
	EnvVars []*EnvironmentVariableInput `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`
}

func (r *CreateEnvironmentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEnvironmentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "Name")
	delete(f, "Slug")
	delete(f, "Branches")
	delete(f, "AutoDeploy")
	delete(f, "EnvVars")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateEnvironmentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEnvironmentResponseParams struct {
	// <p>ID of the created environment.</p>
	Slug *string `json:"Slug,omitnil,omitempty" name:"Slug"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateEnvironmentResponse struct {
	*tchttp.BaseResponse
	Response *CreateEnvironmentResponseParams `json:"Response"`
}

func (r *CreateEnvironmentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEnvironmentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEventSubscriptionsRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>List of subscribed event types, at least 1. Valid values: deployment.created (deployment created), deployment.building (deployment building), deployment.succeeded (deployment succeeded), deployment.failed (deployment failed), deployment.promoted (deployment promoted), project.created (project created), project.deleted (project deleted), project.updated (project updated), domain.added (domain added), domain.verified (domain verified), domain.ssl.issued (domain SSL certificate issued)</p>
	EventTypes []*string `json:"EventTypes,omitnil,omitempty" name:"EventTypes"`

	// <p>Notification method. Valid values: webhook (Webhook push) and internal (internal message)</p>
	NotificationType *string `json:"NotificationType,omitnil,omitempty" name:"NotificationType"`

	// <p>List of subscribed project IDs, with a length of 6 to 64 for each ID. If not passed, all projects under the site are subscribed (including projects created later)</p>
	ProjectIds []*string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>Webhook push URL. It must start with http:// or https:// and can contain up to 500 characters. Required when NotificationType is webhook.</p>
	TargetUrl *string `json:"TargetUrl,omitnil,omitempty" name:"TargetUrl"`

	// <p>Webhook authentication Token, with a length of 8 to 128. It is carried during push for the receiver to verify the source. If not passed, it is automatically generated and returned in the output parameters.</p>
	WebhookToken *string `json:"WebhookToken,omitnil,omitempty" name:"WebhookToken"`

	// <p>Whether to enable the subscription. Default value: true.</p>
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`
}

type CreateEventSubscriptionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>List of subscribed event types, at least 1. Valid values: deployment.created (deployment created), deployment.building (deployment building), deployment.succeeded (deployment succeeded), deployment.failed (deployment failed), deployment.promoted (deployment promoted), project.created (project created), project.deleted (project deleted), project.updated (project updated), domain.added (domain added), domain.verified (domain verified), domain.ssl.issued (domain SSL certificate issued)</p>
	EventTypes []*string `json:"EventTypes,omitnil,omitempty" name:"EventTypes"`

	// <p>Notification method. Valid values: webhook (Webhook push) and internal (internal message)</p>
	NotificationType *string `json:"NotificationType,omitnil,omitempty" name:"NotificationType"`

	// <p>List of subscribed project IDs, with a length of 6 to 64 for each ID. If not passed, all projects under the site are subscribed (including projects created later)</p>
	ProjectIds []*string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>Webhook push URL. It must start with http:// or https:// and can contain up to 500 characters. Required when NotificationType is webhook.</p>
	TargetUrl *string `json:"TargetUrl,omitnil,omitempty" name:"TargetUrl"`

	// <p>Webhook authentication Token, with a length of 8 to 128. It is carried during push for the receiver to verify the source. If not passed, it is automatically generated and returned in the output parameters.</p>
	WebhookToken *string `json:"WebhookToken,omitnil,omitempty" name:"WebhookToken"`

	// <p>Whether to enable the subscription. Default value: true.</p>
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`
}

func (r *CreateEventSubscriptionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEventSubscriptionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "EventTypes")
	delete(f, "NotificationType")
	delete(f, "ProjectIds")
	delete(f, "TargetUrl")
	delete(f, "WebhookToken")
	delete(f, "IsActive")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateEventSubscriptionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEventSubscriptionsResponseParams struct {
	// <p>Subscription ID.</p>
	SubscriptionId *string `json:"SubscriptionId,omitnil,omitempty" name:"SubscriptionId"`

	// <p>Webhook authentication Token. Keep it safe, as it will not be returned by query APIs.</p>
	WebhookToken *string `json:"WebhookToken,omitnil,omitempty" name:"WebhookToken"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateEventSubscriptionsResponse struct {
	*tchttp.BaseResponse
	Response *CreateEventSubscriptionsResponseParams `json:"Response"`
}

func (r *CreateEventSubscriptionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEventSubscriptionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateKVNamespaceRequestParams struct {
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Namespace name. It must contain 1 to 50 ASCII letters, digits, underscores, or hyphens. Hyphens cannot be at the beginning or end, or appear consecutively.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type CreateKVNamespaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Namespace name. It must contain 1 to 50 ASCII letters, digits, underscores, or hyphens. Hyphens cannot be at the beginning or end, or appear consecutively.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *CreateKVNamespaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateKVNamespaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateKVNamespaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateKVNamespaceResponseParams struct {
	// <p>ID of the newly created namespace</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateKVNamespaceResponse struct {
	*tchttp.BaseResponse
	Response *CreateKVNamespaceResponseParams `json:"Response"`
}

func (r *CreateKVNamespaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateKVNamespaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateProjectRequestParams struct {
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Creation source. Valid values: Template, Custom, CLI, and Guest.</p>
	Channel *string `json:"Channel,omitnil,omitempty" name:"Channel"`

	// <p>Code source. Valid values: Upload, Github, Gitee, Gitlab, and Coding.</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Access party identifier.</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>Acceleration region. Valid values: mainland, overseas, and global.</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>Node.js version. Valid values: 14.21.3, 16.20.2, 18.20.4, 20.18.0, 22.11.0, 22.17.1, 22.21.1, 24.5.0, 24.11.0, and 24.18.0.</p>
	NodeJsVersion *string `json:"NodeJsVersion,omitnil,omitempty" name:"NodeJsVersion"`

	// <p>Project root directory.</p>
	RootDir *string `json:"RootDir,omitnil,omitempty" name:"RootDir"`

	// <p>Build artifact directory.</p>
	OutputDir *string `json:"OutputDir,omitnil,omitempty" name:"OutputDir"`

	// <p>Build command.</p>
	BuildCmd *string `json:"BuildCmd,omitnil,omitempty" name:"BuildCmd"`

	// <p>Install command.</p>
	InstallCmd *string `json:"InstallCmd,omitnil,omitempty" name:"InstallCmd"`

	// <p>Framework.</p>
	Framework *string `json:"Framework,omitnil,omitempty" name:"Framework"`

	// <p>Template ID.</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>Repository URL.</p>
	RepoUrl *string `json:"RepoUrl,omitnil,omitempty" name:"RepoUrl"`

	// <p>Repository owner.</p>
	RepoOwner *string `json:"RepoOwner,omitnil,omitempty" name:"RepoOwner"`

	// <p>Repository name.</p>
	RepoName *string `json:"RepoName,omitnil,omitempty" name:"RepoName"`

	// <p>Production branch.</p>
	RepoBranch *string `json:"RepoBranch,omitnil,omitempty" name:"RepoBranch"`

	// <p>Initial environment variables.</p>
	EnvVars []*EnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`

	// <p>Coding namespace. Used when Provider is Coding.</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>Coding project ID. Used when Provider is Coding.</p>
	CodingProjectId *int64 `json:"CodingProjectId,omitnil,omitempty" name:"CodingProjectId"`

	// <p>Build specifications.</p><p>Valid values:</p><ul><li>standard: 4C6G, the default specification, available for all plans.</li><li>enhanced: 8C14G, available for Pro plan and above. If declared in a lower-tier plan, it will be processed as standard and a prompt to upgrade will be issued.</li></ul>
	BuildMachine *string `json:"BuildMachine,omitnil,omitempty" name:"BuildMachine"`
}

type CreateProjectRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Creation source. Valid values: Template, Custom, CLI, and Guest.</p>
	Channel *string `json:"Channel,omitnil,omitempty" name:"Channel"`

	// <p>Code source. Valid values: Upload, Github, Gitee, Gitlab, and Coding.</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Access party identifier.</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>Acceleration region. Valid values: mainland, overseas, and global.</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>Node.js version. Valid values: 14.21.3, 16.20.2, 18.20.4, 20.18.0, 22.11.0, 22.17.1, 22.21.1, 24.5.0, 24.11.0, and 24.18.0.</p>
	NodeJsVersion *string `json:"NodeJsVersion,omitnil,omitempty" name:"NodeJsVersion"`

	// <p>Project root directory.</p>
	RootDir *string `json:"RootDir,omitnil,omitempty" name:"RootDir"`

	// <p>Build artifact directory.</p>
	OutputDir *string `json:"OutputDir,omitnil,omitempty" name:"OutputDir"`

	// <p>Build command.</p>
	BuildCmd *string `json:"BuildCmd,omitnil,omitempty" name:"BuildCmd"`

	// <p>Install command.</p>
	InstallCmd *string `json:"InstallCmd,omitnil,omitempty" name:"InstallCmd"`

	// <p>Framework.</p>
	Framework *string `json:"Framework,omitnil,omitempty" name:"Framework"`

	// <p>Template ID.</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>Repository URL.</p>
	RepoUrl *string `json:"RepoUrl,omitnil,omitempty" name:"RepoUrl"`

	// <p>Repository owner.</p>
	RepoOwner *string `json:"RepoOwner,omitnil,omitempty" name:"RepoOwner"`

	// <p>Repository name.</p>
	RepoName *string `json:"RepoName,omitnil,omitempty" name:"RepoName"`

	// <p>Production branch.</p>
	RepoBranch *string `json:"RepoBranch,omitnil,omitempty" name:"RepoBranch"`

	// <p>Initial environment variables.</p>
	EnvVars []*EnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`

	// <p>Coding namespace. Used when Provider is Coding.</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>Coding project ID. Used when Provider is Coding.</p>
	CodingProjectId *int64 `json:"CodingProjectId,omitnil,omitempty" name:"CodingProjectId"`

	// <p>Build specifications.</p><p>Valid values:</p><ul><li>standard: 4C6G, the default specification, available for all plans.</li><li>enhanced: 8C14G, available for Pro plan and above. If declared in a lower-tier plan, it will be processed as standard and a prompt to upgrade will be issued.</li></ul>
	BuildMachine *string `json:"BuildMachine,omitnil,omitempty" name:"BuildMachine"`
}

func (r *CreateProjectRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateProjectRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Name")
	delete(f, "Channel")
	delete(f, "Provider")
	delete(f, "Source")
	delete(f, "Area")
	delete(f, "NodeJsVersion")
	delete(f, "RootDir")
	delete(f, "OutputDir")
	delete(f, "BuildCmd")
	delete(f, "InstallCmd")
	delete(f, "Framework")
	delete(f, "TemplateId")
	delete(f, "RepoUrl")
	delete(f, "RepoOwner")
	delete(f, "RepoName")
	delete(f, "RepoBranch")
	delete(f, "EnvVars")
	delete(f, "Namespace")
	delete(f, "CodingProjectId")
	delete(f, "BuildMachine")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateProjectRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateProjectResponseParams struct {
	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateProjectResponse struct {
	*tchttp.BaseResponse
	Response *CreateProjectResponseParams `json:"Response"`
}

func (r *CreateProjectResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateProjectResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTenantTokenRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Token name, 1 to 128 characters.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Tenant ID, up to 64 characters. A sub-token can only access projects created with the same TenantId.</p>
	TenantId *string `json:"TenantId,omitnil,omitempty" name:"TenantId"`

	// <p>Validity period, starting from the time of issuance.</p><p>Value range: [10, 315360000]</p><p>Unit: second</p>
	Expired *int64 `json:"Expired,omitnil,omitempty" name:"Expired"`
}

type CreateTenantTokenRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Token name, 1 to 128 characters.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Tenant ID, up to 64 characters. A sub-token can only access projects created with the same TenantId.</p>
	TenantId *string `json:"TenantId,omitnil,omitempty" name:"TenantId"`

	// <p>Validity period, starting from the time of issuance.</p><p>Value range: [10, 315360000]</p><p>Unit: second</p>
	Expired *int64 `json:"Expired,omitnil,omitempty" name:"Expired"`
}

func (r *CreateTenantTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTenantTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Name")
	delete(f, "TenantId")
	delete(f, "Expired")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateTenantTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTenantTokenResponseParams struct {
	// <p>Issued sub-token</p>
	TokenData *TenantTokenData `json:"TokenData,omitnil,omitempty" name:"TokenData"`

	// <p>Account AppId</p>
	AppId *int64 `json:"AppId,omitnil,omitempty" name:"AppId"`

	// <p>Root account Uin</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>Caller sub-account Uin</p>
	SubAccountUin *string `json:"SubAccountUin,omitnil,omitempty" name:"SubAccountUin"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateTenantTokenResponse struct {
	*tchttp.BaseResponse
	Response *CreateTenantTokenResponseParams `json:"Response"`
}

func (r *CreateTenantTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTenantTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateZoneCustomDomainRequestParams struct {
	// <p>Zone ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Custom domain name.</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>Environment slug. If not specified, it is determined by the backend.</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`
}

type CreateZoneCustomDomainRequest struct {
	*tchttp.BaseRequest
	
	// <p>Zone ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Custom domain name.</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>Environment slug. If not specified, it is determined by the backend.</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`
}

func (r *CreateZoneCustomDomainRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateZoneCustomDomainRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "Domain")
	delete(f, "Env")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateZoneCustomDomainRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateZoneCustomDomainResponseParams struct {
	// <p>Domain name</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>Domain name configuration ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateZoneCustomDomainResponse struct {
	*tchttp.BaseResponse
	Response *CreateZoneCustomDomainResponseParams `json:"Response"`
}

func (r *CreateZoneCustomDomainResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateZoneCustomDomainResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CustomDomainInput struct {
	// <p>Domain name</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>Certificate ID</p>
	CertificateId *string `json:"CertificateId,omitnil,omitempty" name:"CertificateId"`

	// <p>Verification status. Valid values: Verify, Pass, and Fail.</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Whether to not apply for a certificate</p>
	NoCertificate *bool `json:"NoCertificate,omitnil,omitempty" name:"NoCertificate"`
}

type CustomDomainItem struct {
	// <p>Domain name</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type Database struct {
	// <p>ID of the platform-managed PostgreSQL database, in the format of "makers-" plus 8 lowercase letters or digits.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Database name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Display name.</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>Plan derived by site. Valid values: plan-free, plan-makers-pro, and plan-makers-business. The maximum number of databases is calculated based on this plan.</p>
	Plan *string `json:"Plan,omitnil,omitempty" name:"Plan"`

	// <p>Region where the database resides. Valid values: ap-guangzhou and ap-singapore. This is the database region, not the common parameter Region.</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>Site to which the database belongs.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Database status. Valid values: CREATING, READY, MIGRATING, DELETING, DELETED, and FAILED.</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Failure code. Empty if the operation succeeds.</p>
	FailureCode *string `json:"FailureCode,omitnil,omitempty" name:"FailureCode"`

	// <p>Whether the database is set to read-only when the storage quota is reached. If the query fails, this parameter is set to false.</p>
	StorageOverLimit *bool `json:"StorageOverLimit,omitnil,omitempty" name:"StorageOverLimit"`

	// <p>Data API hostname. Not returned if the region is unknown.</p>
	DataApiHost *string `json:"DataApiHost,omitnil,omitempty" name:"DataApiHost"`

	// <p>Data API URL, in the format of https://{DataApiHost}/rest/v1. Not returned if the region is unknown.</p>
	DataApiUrl *string `json:"DataApiUrl,omitnil,omitempty" name:"DataApiUrl"`

	// <p>Public Data API key, starting with pk_. Not returned if it is not in the ledger. The sk_ key is only issued in RevealDatabaseCredential.</p>
	PublishableKey *string `json:"PublishableKey,omitnil,omitempty" name:"PublishableKey"`

	// <p>Creation time in ISO 8601 format.</p>
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// <p>Last modified time in ISO 8601 format.</p>
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`
}

type DatabaseBinding struct {
	// <p>Binding record ID.</p>
	BindingId *string `json:"BindingId,omitnil,omitempty" name:"BindingId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Environment variable prefix.</p>
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// <p>Binding time in ISO 8601 format.</p>
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`
}

type DatabaseFilter struct {
	// <p>Database name prefix match. LIKE wildcards are escaped. Maximum length: 64.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Exact match. Valid values: CREATING, READY, MIGRATING, DELETING, and FAILED. DELETED is not accepted.</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Exact match by database region. Valid values: ap-guangzhou and ap-singapore.</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>Exact match by site. Maximum length: 64.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

type DatabaseTable struct {
	// <p>Table name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>BASE TABLE, VIEW, etc.</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

// Predefined struct for user
type DeleteDatabaseRequestParams struct {
	// <p>Workspace ID, which must belong to the current account.</p><p>Makers site ID. The site guard uses it to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the platform-hosted PostgreSQL database.</p><p>Database ID.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`
}

type DeleteDatabaseRequest struct {
	*tchttp.BaseRequest
	
	// <p>Workspace ID, which must belong to the current account.</p><p>Makers site ID. The site guard uses it to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the platform-hosted PostgreSQL database.</p><p>Database ID.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`
}

func (r *DeleteDatabaseRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDatabaseRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteDatabaseRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteDatabaseResponseParams struct {
	// <p>ID of the platform-hosted PostgreSQL database.</p><p>Database ID</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>DELETED if the operation is successful.</p><p>DELETED if the operation is successful.</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteDatabaseResponse struct {
	*tchttp.BaseResponse
	Response *DeleteDatabaseResponseParams `json:"Response"`
}

func (r *DeleteDatabaseResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteDatabaseResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEnvironmentRequestParams struct {
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Identifier of the environment to delete (case-insensitive).</p>
	Slug *string `json:"Slug,omitnil,omitempty" name:"Slug"`
}

type DeleteEnvironmentRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Identifier of the environment to delete (case-insensitive).</p>
	Slug *string `json:"Slug,omitnil,omitempty" name:"Slug"`
}

func (r *DeleteEnvironmentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEnvironmentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "Slug")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteEnvironmentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEnvironmentResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteEnvironmentResponse struct {
	*tchttp.BaseResponse
	Response *DeleteEnvironmentResponseParams `json:"Response"`
}

func (r *DeleteEnvironmentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEnvironmentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEventSubscriptionsRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>List of subscription IDs to delete. Each item is a numeric string. A maximum of 100 items is allowed.</p>
	SubscriptionIds []*string `json:"SubscriptionIds,omitnil,omitempty" name:"SubscriptionIds"`
}

type DeleteEventSubscriptionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>List of subscription IDs to delete. Each item is a numeric string. A maximum of 100 items is allowed.</p>
	SubscriptionIds []*string `json:"SubscriptionIds,omitnil,omitempty" name:"SubscriptionIds"`
}

func (r *DeleteEventSubscriptionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEventSubscriptionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "SubscriptionIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteEventSubscriptionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEventSubscriptionsResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteEventSubscriptionsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteEventSubscriptionsResponseParams `json:"Response"`
}

func (r *DeleteEventSubscriptionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEventSubscriptionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteKVNamespaceRequestParams struct {
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the KV namespace under the site. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`
}

type DeleteKVNamespaceRequest struct {
	*tchttp.BaseRequest
	
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the KV namespace under the site. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`
}

func (r *DeleteKVNamespaceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteKVNamespaceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteKVNamespaceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteKVNamespaceResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteKVNamespaceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteKVNamespaceResponseParams `json:"Response"`
}

func (r *DeleteKVNamespaceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteKVNamespaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteKVRecordRequestParams struct {
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>KV namespace ID under the site. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>UTF-8 text, 1–512 bytes. Spaces are retained. C0/C1 control characters (including DEL) or unpaired UTF-16 surrogates are not allowed.</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`
}

type DeleteKVRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>KV namespace ID under the site. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>UTF-8 text, 1–512 bytes. Spaces are retained. C0/C1 control characters (including DEL) or unpaired UTF-16 surrogates are not allowed.</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`
}

func (r *DeleteKVRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteKVRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	delete(f, "Key")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteKVRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteKVRecordResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteKVRecordResponse struct {
	*tchttp.BaseResponse
	Response *DeleteKVRecordResponseParams `json:"Response"`
}

func (r *DeleteKVRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteKVRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeletePlatformMiddlewareRequestParams struct {
	// <p>Workspace ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

type DeletePlatformMiddlewareRequest struct {
	*tchttp.BaseRequest
	
	// <p>Workspace ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

func (r *DeletePlatformMiddlewareRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeletePlatformMiddlewareRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeletePlatformMiddlewareRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeletePlatformMiddlewareResponseParams struct {
	// <p>Workspace ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Middleware activation status. false indicates that the middleware is offline.</p>
	Published *bool `json:"Published,omitnil,omitempty" name:"Published"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeletePlatformMiddlewareResponse struct {
	*tchttp.BaseResponse
	Response *DeletePlatformMiddlewareResponseParams `json:"Response"`
}

func (r *DeletePlatformMiddlewareResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeletePlatformMiddlewareResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProjectCustomDomainsRequestParams struct {
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Domain name to unbind.</p>
	CustomDomains []*string `json:"CustomDomains,omitnil,omitempty" name:"CustomDomains"`
}

type DeleteProjectCustomDomainsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Domain name to unbind.</p>
	CustomDomains []*string `json:"CustomDomains,omitnil,omitempty" name:"CustomDomains"`
}

func (r *DeleteProjectCustomDomainsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProjectCustomDomainsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "CustomDomains")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteProjectCustomDomainsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProjectCustomDomainsResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteProjectCustomDomainsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteProjectCustomDomainsResponseParams `json:"Response"`
}

func (r *DeleteProjectCustomDomainsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProjectCustomDomainsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProjectEnvsRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Environment variables to delete. Pass the Key (or Id). Value is required but is not used for matching.</p>
	EnvVars []*EnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`
}

type DeleteProjectEnvsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Environment variables to delete. Pass the Key (or Id). Value is required but is not used for matching.</p>
	EnvVars []*EnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`
}

func (r *DeleteProjectEnvsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProjectEnvsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "EnvVars")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteProjectEnvsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProjectEnvsResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteProjectEnvsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteProjectEnvsResponseParams `json:"Response"`
}

func (r *DeleteProjectEnvsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProjectEnvsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProjectRequestParams struct {
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type DeleteProjectRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

func (r *DeleteProjectRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProjectRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteProjectRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProjectResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteProjectResponse struct {
	*tchttp.BaseResponse
	Response *DeleteProjectResponseParams `json:"Response"`
}

func (r *DeleteProjectResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProjectResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTokensRequestParams struct {
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>List of Token IDs to delete.</p>
	TokenIds []*string `json:"TokenIds,omitnil,omitempty" name:"TokenIds"`

	// <p>Tenant ID. If specified, all sub-tokens under this tenant will be invalidated.</p>
	TenantId *string `json:"TenantId,omitnil,omitempty" name:"TenantId"`
}

type DeleteTokensRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>List of Token IDs to delete.</p>
	TokenIds []*string `json:"TokenIds,omitnil,omitempty" name:"TokenIds"`

	// <p>Tenant ID. If specified, all sub-tokens under this tenant will be invalidated.</p>
	TenantId *string `json:"TenantId,omitnil,omitempty" name:"TenantId"`
}

func (r *DeleteTokensRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTokensRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "TokenIds")
	delete(f, "TenantId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteTokensRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTokensResponseParams struct {
	// <p>Number of deleted tokens.</p>
	DeleteCount *int64 `json:"DeleteCount,omitnil,omitempty" name:"DeleteCount"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteTokensResponse struct {
	*tchttp.BaseResponse
	Response *DeleteTokensResponseParams `json:"Response"`
}

func (r *DeleteTokensResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTokensResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Deployment struct {
	// <p>Deployment ID</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Success,Failed,Process,Invalid,Pending,Timeout,Cancelled</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Original status of the deployment before removal</p>
	OriginalStatus *string `json:"OriginalStatus,omitnil,omitempty" name:"OriginalStatus"`

	// <p>Build exit code. 0 indicates success.</p>
	Code *int64 `json:"Code,omitnil,omitempty" name:"Code"`

	// <p>Build duration in milliseconds.</p>
	BuildCost *string `json:"BuildCost,omitnil,omitempty" name:"BuildCost"`

	// <p>Trigger source. Github, ReDeploy, Api, Coding, Gitee, Upload, Gitlab</p>
	ViaMeta *string `json:"ViaMeta,omitnil,omitempty" name:"ViaMeta"`

	// <p>Environment slug.</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>Branch.</p>
	RepoBranch *string `json:"RepoBranch,omitnil,omitempty" name:"RepoBranch"`

	// <p>Commit hash.</p>
	RepoCommitHash *string `json:"RepoCommitHash,omitnil,omitempty" name:"RepoCommitHash"`

	// <p>Commit message.</p>
	RepoCommitMsg *string `json:"RepoCommitMsg,omitnil,omitempty" name:"RepoCommitMsg"`

	// <p>Access URL of this deployment.</p>
	PreviewUrl *string `json:"PreviewUrl,omitnil,omitempty" name:"PreviewUrl"`

	// <p>Default domain URL of the project.</p>
	ProjectUrl *string `json:"ProjectUrl,omitnil,omitempty" name:"ProjectUrl"`

	// <p>Indicates whether it is the current production version.</p>
	UsedInProd *bool `json:"UsedInProd,omitnil,omitempty" name:"UsedInProd"`

	// <p>Cover URL.</p>
	CoverUrl *string `json:"CoverUrl,omitnil,omitempty" name:"CoverUrl"`

	// <p>Route configuration, a JSON string.</p>
	MetaData *string `json:"MetaData,omitnil,omitempty" name:"MetaData"`

	// <p>Repository URL used for this deployment.</p>
	DplRepoUrl *string `json:"DplRepoUrl,omitnil,omitempty" name:"DplRepoUrl"`

	// <p>Creation time.</p>
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// <p>Update time.</p>
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`
}

type DeploymentFilter struct {
	// <p>Filter field. ProjectId, DeploymentId, Name, Status, StartTime, EndTime, RepoBranch</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Filter value</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

// Predefined struct for user
type DescribeAgentMetricsByZoneRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Start time in Unix seconds. It is used together with EndTime. If not specified, TimeRange takes effect.</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time in Unix seconds</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Quick time range: 15min, 30min, 1hour, 6hour, 24hour, 3day, 7day, 14day, 30day. Default value: 24hour.</p>
	TimeRange *string `json:"TimeRange,omitnil,omitempty" name:"TimeRange"`

	// <p>Environment filter: all, production, preview. Default value: all.</p>
	Environment *string `json:"Environment,omitnil,omitempty" name:"Environment"`

	// <p>Page number, starting from 0. Skipped entries = Offset × Limit. This parameter applies only to Projects details.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Maximum number of items per page (1–100, default: 10). This parameter applies only to Projects details.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeAgentMetricsByZoneRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Start time in Unix seconds. It is used together with EndTime. If not specified, TimeRange takes effect.</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time in Unix seconds</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Quick time range: 15min, 30min, 1hour, 6hour, 24hour, 3day, 7day, 14day, 30day. Default value: 24hour.</p>
	TimeRange *string `json:"TimeRange,omitnil,omitempty" name:"TimeRange"`

	// <p>Environment filter: all, production, preview. Default value: all.</p>
	Environment *string `json:"Environment,omitnil,omitempty" name:"Environment"`

	// <p>Page number, starting from 0. Skipped entries = Offset × Limit. This parameter applies only to Projects details.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Maximum number of items per page (1–100, default: 10). This parameter applies only to Projects details.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeAgentMetricsByZoneRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentMetricsByZoneRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "TimeRange")
	delete(f, "Environment")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAgentMetricsByZoneRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAgentMetricsByZoneResponseParams struct {
	// <p>Overview KPI metric list</p>
	Overview []*AgentOverviewItem `json:"Overview,omitnil,omitempty" name:"Overview"`

	// <p>Time series chart list</p>
	Charts []*AgentMetricChart `json:"Charts,omitnil,omitempty" name:"Charts"`

	// <p>Total number of Agent projects under the site</p>
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>Detailed list of the current page grouped by project</p>
	Projects []*AgentZoneProjectMetric `json:"Projects,omitnil,omitempty" name:"Projects"`

	// <p>Indicates whether the APM single-return limit is reached</p>
	HitLimit *bool `json:"HitLimit,omitnil,omitempty" name:"HitLimit"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAgentMetricsByZoneResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAgentMetricsByZoneResponseParams `json:"Response"`
}

func (r *DescribeAgentMetricsByZoneResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAgentMetricsByZoneResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBlobStatsRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Aggregation granularity. Valid values: 5min, 1hour, and 1day.</p>
	Granularity *string `json:"Granularity,omitnil,omitempty" name:"Granularity"`

	// <p>UTC start time in the format of YYYY-MM-DD HH:mm:ss</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>UTC end time in the format of YYYY-MM-DD HH:mm:ss</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Project ID. If not specified, data is aggregated by site.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Timezone offset in minutes. Positive values indicate east of UTC. For example, the offset for UTC+8 is 480.</p>
	TimezoneOffset *int64 `json:"TimezoneOffset,omitnil,omitempty" name:"TimezoneOffset"`
}

type DescribeBlobStatsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Aggregation granularity. Valid values: 5min, 1hour, and 1day.</p>
	Granularity *string `json:"Granularity,omitnil,omitempty" name:"Granularity"`

	// <p>UTC start time in the format of YYYY-MM-DD HH:mm:ss</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>UTC end time in the format of YYYY-MM-DD HH:mm:ss</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Project ID. If not specified, data is aggregated by site.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Timezone offset in minutes. Positive values indicate east of UTC. For example, the offset for UTC+8 is 480.</p>
	TimezoneOffset *int64 `json:"TimezoneOffset,omitnil,omitempty" name:"TimezoneOffset"`
}

func (r *DescribeBlobStatsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBlobStatsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Granularity")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "ProjectId")
	delete(f, "TimezoneOffset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBlobStatsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBlobStatsResponseParams struct {
	// <p>List of request and traffic time series.</p>
	TimeSeries []*BlobTimeSeriesItem `json:"TimeSeries,omitnil,omitempty" name:"TimeSeries"`

	// <p>Storage capacity snapshot curve.</p>
	Storage []*BlobStoragePoint `json:"Storage,omitnil,omitempty" name:"Storage"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBlobStatsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBlobStatsResponseParams `json:"Response"`
}

func (r *DescribeBlobStatsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBlobStatsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudFunctionMetricsRequestParams struct {
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Start time in strict ISO 8601 format with an explicit time zone (Z or ±HH:mm).</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time in the same format as StartTime.</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Aggregation granularity: 5min (span ≤ 3 days), hour (≤ 8 days), day (≤ 32 days).</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>Non-empty metric list: request_count, duration, mem_usage, mem_duration, status_code, path_top, error_rate.</p>
	Metrics []*string `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// <p>Project ID. Filters by a single project.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Project type: cloud_function, agent.</p>
	ProjectType *string `json:"ProjectType,omitnil,omitempty" name:"ProjectType"`

	// <p>Deployment environment slug (case-sensitive): Production, Preview.</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`
}

type DescribeCloudFunctionMetricsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Start time in strict ISO 8601 format with an explicit time zone (Z or ±HH:mm).</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time in the same format as StartTime.</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Aggregation granularity: 5min (span ≤ 3 days), hour (≤ 8 days), day (≤ 32 days).</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>Non-empty metric list: request_count, duration, mem_usage, mem_duration, status_code, path_top, error_rate.</p>
	Metrics []*string `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// <p>Project ID. Filters by a single project.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Project type: cloud_function, agent.</p>
	ProjectType *string `json:"ProjectType,omitnil,omitempty" name:"ProjectType"`

	// <p>Deployment environment slug (case-sensitive): Production, Preview.</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`
}

func (r *DescribeCloudFunctionMetricsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudFunctionMetricsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Interval")
	delete(f, "Metrics")
	delete(f, "ProjectId")
	delete(f, "ProjectType")
	delete(f, "Env")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudFunctionMetricsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudFunctionMetricsResponseParams struct {
	// <p>Time series metric data</p>
	Data *CloudFunctionMetricsData `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudFunctionMetricsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudFunctionMetricsResponseParams `json:"Response"`
}

func (r *DescribeCloudFunctionMetricsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudFunctionMetricsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudFunctionProjectRequestCountRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Start time in strict ISO 8601 format with an explicit time zone. The maximum span is 32 days.</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time in the same format as StartTime.</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Project type: cloud_function or agent.</p>
	ProjectType *string `json:"ProjectType,omitnil,omitempty" name:"ProjectType"`
}

type DescribeCloudFunctionProjectRequestCountRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Start time in strict ISO 8601 format with an explicit time zone. The maximum span is 32 days.</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time in the same format as StartTime.</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Project type: cloud_function or agent.</p>
	ProjectType *string `json:"ProjectType,omitnil,omitempty" name:"ProjectType"`
}

func (r *DescribeCloudFunctionProjectRequestCountRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudFunctionProjectRequestCountRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "ProjectType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudFunctionProjectRequestCountRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudFunctionProjectRequestCountResponseParams struct {
	// <p>Aggregated request count of the project</p>
	Data *CloudFunctionProjectRequestCountData `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudFunctionProjectRequestCountResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudFunctionProjectRequestCountResponseParams `json:"Response"`
}

func (r *DescribeCloudFunctionProjectRequestCountResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudFunctionProjectRequestCountResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCosTempTokenRequestParams struct {
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project name. Temporary paths are concatenated based on it.</p>
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// <p>Project ID. If ProjectName is not passed, it is used to look up the project name.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type DescribeCosTempTokenRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project name. Temporary paths are concatenated based on it.</p>
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// <p>Project ID. If ProjectName is not passed, it is used to look up the project name.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

func (r *DescribeCosTempTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCosTempTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectName")
	delete(f, "ProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCosTempTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCosTempTokenResponseParams struct {
	// <p>COS bucket</p>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>COS region</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>Upload path in the format of appId/projectName/timestamp</p>
	TargetPath *string `json:"TargetPath,omitnil,omitempty" name:"TargetPath"`

	// <p>Expiration time of the temporary key, in Unix seconds</p>
	ExpiredTime *int64 `json:"ExpiredTime,omitnil,omitempty" name:"ExpiredTime"`

	// <p>Expiration time of the temporary key, in ISO 8601 format</p>
	Expiration *string `json:"Expiration,omitnil,omitempty" name:"Expiration"`

	// <p>Temporary key</p>
	Credentials *CosCredentials `json:"Credentials,omitnil,omitempty" name:"Credentials"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCosTempTokenResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCosTempTokenResponseParams `json:"Response"`
}

func (r *DescribeCosTempTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCosTempTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseBindingsRequestParams struct {
	// <p>Makers site ID. The site guard uses it to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Database ID</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`
}

type DescribeDatabaseBindingsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID. The site guard uses it to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Database ID</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`
}

func (r *DescribeDatabaseBindingsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseBindingsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDatabaseBindingsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseBindingsResponseParams struct {
	// <p>Binding list</p>
	Bindings []*DatabaseBinding `json:"Bindings,omitnil,omitempty" name:"Bindings"`

	// <p>Total quantity.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDatabaseBindingsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDatabaseBindingsResponseParams `json:"Response"`
}

func (r *DescribeDatabaseBindingsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseBindingsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseDetailRequestParams struct {
	// <p>Workspace ID, which must belong to the current account.</p><p>Makers site ID. The site guard is used to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the platform-hosted PostgreSQL database.</p><p>Database ID, which consists of "makers-" plus 8 lowercase letters or digits.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`
}

type DescribeDatabaseDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>Workspace ID, which must belong to the current account.</p><p>Makers site ID. The site guard is used to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the platform-hosted PostgreSQL database.</p><p>Database ID, which consists of "makers-" plus 8 lowercase letters or digits.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`
}

func (r *DescribeDatabaseDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDatabaseDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseDetailResponseParams struct {
	// <p>ID of the platform-hosted PostgreSQL database.</p><p>ID of the platform-hosted PostgreSQL database, in the format of "makers-" plus 8 lowercase letters or digits</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Database name.</p><p>Database name</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Display name of the database.</p><p>Display name</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>Active plan. Quotas are calculated based on this plan.</p><p>Plan derived from the site. Valid values: plan-free, plan-makers-pro, and plan-makers-business. The maximum number of databases is calculated based on this plan.</p>
	Plan *string `json:"Plan,omitnil,omitempty" name:"Plan"`

	// <p>Region where the database resides, not the region for public request access.</p><p>Region where the database resides. Valid values: ap-guangzhou and ap-singapore. This is the database region, not the public parameter Region.</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>Workspace to which the database belongs.</p><p>Site to which the database belongs</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Database status. Valid values: CREATING, READY, MIGRATING, DELETING, DELETED, and FAILED.</p><p>Database status. Valid values: CREATING, READY, MIGRATING, DELETING, DELETED, and FAILED</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Error code for database creation failure, for example, ProvisionFailed. It is null when the creation succeeds.</p><p>Error code. It is empty when the creation succeeds</p>
	FailureCode *string `json:"FailureCode,omitnil,omitempty" name:"FailureCode"`

	// <p>Indicates whether the database is set to read-only due to storage exceeding the limit. It is false when the query fails.</p><p>It is true when the storage reaches the quota and the database has been set to read-only. It is false when the query fails.</p>
	StorageOverLimit *bool `json:"StorageOverLimit,omitnil,omitempty" name:"StorageOverLimit"`

	// <p>Data API hostname. It is not returned when unavailable.</p><p>Data API hostname. It is not returned when the region is unknown.</p>
	DataApiHost *string `json:"DataApiHost,omitnil,omitempty" name:"DataApiHost"`

	// <p>Data API URL. It is not returned when unavailable.</p><p>Data API URL, in the format of https://{DataApiHost}/rest/v1. It is not returned when the region is unknown.</p>
	DataApiUrl *string `json:"DataApiUrl,omitnil,omitempty" name:"DataApiUrl"`

	// <p>Public Data API key, starting with pk_. It is not returned when unavailable.</p><p>Public Data API key, starting with pk_. It is not returned when it is not in the ledger. The sk_ key is only issued in RevealDatabaseCredential.</p>
	PublishableKey *string `json:"PublishableKey,omitnil,omitempty" name:"PublishableKey"`

	// <p>Creation time.</p><p>Creation time, in ISO 8601 format</p>
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// <p>Last modification time.</p><p>Last modification time, in ISO 8601 format</p>
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`

	// <p>Actual disk usage of the database, in bytes. It is returned only when the database is READY and the usage is read. The default value is not 0.</p>
	StorageUsedBytes *int64 `json:"StorageUsedBytes,omitnil,omitempty" name:"StorageUsedBytes"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDatabaseDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDatabaseDetailResponseParams `json:"Response"`
}

func (r *DescribeDatabaseDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseObjectsRequestParams struct {
	// <p>Makers site ID. The site guard is used to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Database ID. The database must be in the READY state.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`
}

type DescribeDatabaseObjectsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID. The site guard is used to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Database ID. The database must be in the READY state.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`
}

func (r *DescribeDatabaseObjectsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseObjectsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDatabaseObjectsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseObjectsResponseParams struct {
	// <p>Database ID.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Tables and views in the public schema.</p>
	Tables []*DatabaseTable `json:"Tables,omitnil,omitempty" name:"Tables"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDatabaseObjectsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDatabaseObjectsResponseParams `json:"Response"`
}

func (r *DescribeDatabaseObjectsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseObjectsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseQuotaRequestParams struct {
	// <p>Makers site ID. The site guard uses it to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

type DescribeDatabaseQuotaRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID. The site guard uses it to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

func (r *DescribeDatabaseQuotaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseQuotaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDatabaseQuotaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabaseQuotaResponseParams struct {
	// <p>Echoes the input plan. Defaults to plan-free.</p>
	Plan *string `json:"Plan,omitnil,omitempty" name:"Plan"`

	// <p>Maximum number of databases for this plan. For allowlisted AppIds, the value is 9007199254740991, indicating no upper limit.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Number of undeleted databases under this AppId</p>
	Used *int64 `json:"Used,omitnil,omitempty" name:"Used"`

	// <p>Maximum storage per database for the plan (MB)</p><p>Default value: 100</p><p>Free: 100, Pro: 8192, Business: 153600.</p>
	StorageQuotaMb *uint64 `json:"StorageQuotaMb,omitnil,omitempty" name:"StorageQuotaMb"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDatabaseQuotaResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDatabaseQuotaResponseParams `json:"Response"`
}

func (r *DescribeDatabaseQuotaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabaseQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabasesRequestParams struct {
	// <p>Makers site ID. The site guard uses it to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Page number, starting from 1. Ignored if PageSize is not specified.</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>Number of items per page, from 1 to 100. If not specified, all items are returned.</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>Filter condition. An object.</p>
	Filters *DatabaseFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeDatabasesRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID. The site guard uses it to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Page number, starting from 1. Ignored if PageSize is not specified.</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>Number of items per page, from 1 to 100. If not specified, all items are returned.</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>Filter condition. An object.</p>
	Filters *DatabaseFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeDatabasesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabasesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDatabasesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDatabasesResponseParams struct {
	// <p>Database list</p>
	Databases []*Database `json:"Databases,omitnil,omitempty" name:"Databases"`

	// <p>Total number of filtered records, ignoring pagination</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDatabasesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDatabasesResponseParams `json:"Response"`
}

func (r *DescribeDatabasesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDatabasesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeploymentLogRequestParams struct {
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Deployment ID.</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

type DescribeDeploymentLogRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Deployment ID.</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

func (r *DescribeDeploymentLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeploymentLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "DeploymentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeploymentLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeploymentLogResponseParams struct {
	// <p>Build log URL.</p>
	LogUrl *string `json:"LogUrl,omitnil,omitempty" name:"LogUrl"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeploymentLogResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeploymentLogResponseParams `json:"Response"`
}

func (r *DescribeDeploymentLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeploymentLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeploymentsRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Query by deployment ID.</p>
	DeploymentIds []*string `json:"DeploymentIds,omitnil,omitempty" name:"DeploymentIds"`

	// <p>Filter conditions.</p>
	Filters []*DeploymentFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Offset</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Number of items per page. Maximum value: 100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>CreatedOn or ModifiedOn</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>Asc or Desc</p>
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`

	// <p>Start time.</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time.</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type DescribeDeploymentsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Query by deployment ID.</p>
	DeploymentIds []*string `json:"DeploymentIds,omitnil,omitempty" name:"DeploymentIds"`

	// <p>Filter conditions.</p>
	Filters []*DeploymentFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Offset</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Number of items per page. Maximum value: 100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>CreatedOn or ModifiedOn</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>Asc or Desc</p>
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`

	// <p>Start time.</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time.</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

func (r *DescribeDeploymentsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeploymentsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "DeploymentIds")
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "OrderBy")
	delete(f, "OrderType")
	delete(f, "StartTime")
	delete(f, "EndTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDeploymentsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDeploymentsResponseParams struct {
	// <p>Total.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Deployment list</p>
	Deployments []*Deployment `json:"Deployments,omitnil,omitempty" name:"Deployments"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDeploymentsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDeploymentsResponseParams `json:"Response"`
}

func (r *DescribeDeploymentsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDeploymentsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEnvironmentsRequestParams struct {
	// <p>Makers zone ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type DescribeEnvironmentsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers zone ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

func (r *DescribeEnvironmentsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEnvironmentsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEnvironmentsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEnvironmentsResponseParams struct {
	// <p>Total.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>List of environments.</p>
	Environments []*Environment `json:"Environments,omitnil,omitempty" name:"Environments"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEnvironmentsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEnvironmentsResponseParams `json:"Response"`
}

func (r *DescribeEnvironmentsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEnvironmentsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEventSubscriptionsRequestParams struct {
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Page number, starting from 1.</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>Number of entries per page. Valid range: 1–100.</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>Filters by project ID and returns records that subscribe to this project or to all projects.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Filters by event type and returns subscriptions that include this event type. Valid values are the same as EventTypes in CreateEventSubscriptions.</p>
	EventType *string `json:"EventType,omitnil,omitempty" name:"EventType"`

	// <p>Filters by notification method. Valid values: webhook (Webhook push) and internal (in-site message).</p>
	NotificationType *string `json:"NotificationType,omitnil,omitempty" name:"NotificationType"`

	// <p>Filters by enablement status.</p>
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`
}

type DescribeEventSubscriptionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Page number, starting from 1.</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>Number of entries per page. Valid range: 1–100.</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>Filters by project ID and returns records that subscribe to this project or to all projects.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Filters by event type and returns subscriptions that include this event type. Valid values are the same as EventTypes in CreateEventSubscriptions.</p>
	EventType *string `json:"EventType,omitnil,omitempty" name:"EventType"`

	// <p>Filters by notification method. Valid values: webhook (Webhook push) and internal (in-site message).</p>
	NotificationType *string `json:"NotificationType,omitnil,omitempty" name:"NotificationType"`

	// <p>Filters by enablement status.</p>
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`
}

func (r *DescribeEventSubscriptionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEventSubscriptionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "ProjectId")
	delete(f, "EventType")
	delete(f, "NotificationType")
	delete(f, "IsActive")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeEventSubscriptionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeEventSubscriptionsResponseParams struct {
	// <p>Total number of subscriptions that meet the conditions</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Subscription list</p>
	SubscriptionList []*EventSubscription `json:"SubscriptionList,omitnil,omitempty" name:"SubscriptionList"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeEventSubscriptionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeEventSubscriptionsResponseParams `json:"Response"`
}

func (r *DescribeEventSubscriptionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeEventSubscriptionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKVBindingsRequestParams struct {
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Filters by the exact namespace ID. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>Filters by the exact project ID of the current site. It must contain at least one non-whitespace character.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Offset from which to start returning rows (starting from 0, not a page number). Only non-negative safe integers are accepted. Default value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Maximum number of rows to return per page. The value is an integer from 1 to 100. Default value: 20.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeKVBindingsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Filters by the exact namespace ID. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>Filters by the exact project ID of the current site. It must contain at least one non-whitespace character.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Offset from which to start returning rows (starting from 0, not a page number). Only non-negative safe integers are accepted. Default value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Maximum number of rows to return per page. The value is an integer from 1 to 100. Default value: 20.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeKVBindingsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKVBindingsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	delete(f, "ProjectId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeKVBindingsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKVBindingsResponseParams struct {
	// <p>Total number of rows that meet all filter criteria, unaffected by Offset and Limit</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>List of bindings on this page. If there are no results on this page, it is an empty array.</p>
	Bindings []*KVBindingItem `json:"Bindings,omitnil,omitempty" name:"Bindings"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeKVBindingsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeKVBindingsResponseParams `json:"Response"`
}

func (r *DescribeKVBindingsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKVBindingsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKVKeysRequestParams struct {
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>KV namespace ID under the site. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>Key prefix filter. Omit this parameter if no filtering is needed. If provided, it must be 1–512 bytes of UTF-8 text, with spaces preserved. C0/C1 control characters (including DEL) and unpaired UTF-16 surrogates are not allowed.</p>
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// <p>Opaque pagination cursor. It must be 1–4096 bytes of UTF-8 text, and unpaired UTF-16 surrogates are not allowed. Omit it on the first page. For subsequent pages, pass the non-empty NextCursor from the previous page as is. Do not pass an empty string.</p>
	Cursor *string `json:"Cursor,omitnil,omitempty" name:"Cursor"`

	// <p>Maximum number of keys to return per page. If omitted, the default value is 20. The value range is 1–1000.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeKVKeysRequest struct {
	*tchttp.BaseRequest
	
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>KV namespace ID under the site. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>Key prefix filter. Omit this parameter if no filtering is needed. If provided, it must be 1–512 bytes of UTF-8 text, with spaces preserved. C0/C1 control characters (including DEL) and unpaired UTF-16 surrogates are not allowed.</p>
	Prefix *string `json:"Prefix,omitnil,omitempty" name:"Prefix"`

	// <p>Opaque pagination cursor. It must be 1–4096 bytes of UTF-8 text, and unpaired UTF-16 surrogates are not allowed. Omit it on the first page. For subsequent pages, pass the non-empty NextCursor from the previous page as is. Do not pass an empty string.</p>
	Cursor *string `json:"Cursor,omitnil,omitempty" name:"Cursor"`

	// <p>Maximum number of keys to return per page. If omitted, the default value is 20. The value range is 1–1000.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeKVKeysRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKVKeysRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	delete(f, "Prefix")
	delete(f, "Cursor")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeKVKeysRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKVKeysResponseParams struct {
	// <p>List of matched key names, excluding values. An empty array is returned if no key matches.</p>
	Keys []*string `json:"Keys,omitnil,omitempty" name:"Keys"`

	// <p>If there is a next page, pass this value as the Cursor for the next request. It is an empty string on the last page.</p>
	NextCursor *string `json:"NextCursor,omitnil,omitempty" name:"NextCursor"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeKVKeysResponse struct {
	*tchttp.BaseResponse
	Response *DescribeKVKeysResponseParams `json:"Response"`
}

func (r *DescribeKVKeysResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKVKeysResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKVNamespacesRequestParams struct {
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Exact match filter for namespace ID. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>Exact match filter by name. Fuzzy match with LIKE is not supported. The value must be 1–63 ASCII letters, digits, underscores, or hyphens.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Offset from which to start returning rows (starting from 0, not a page number). Only non-negative safe integers are accepted. Default value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Maximum number of rows to return per page. The value must be an integer from 1 to 100. Default value: 20.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeKVNamespacesRequest struct {
	*tchttp.BaseRequest
	
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Exact match filter for namespace ID. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>Exact match filter by name. Fuzzy match with LIKE is not supported. The value must be 1–63 ASCII letters, digits, underscores, or hyphens.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Offset from which to start returning rows (starting from 0, not a page number). Only non-negative safe integers are accepted. Default value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Maximum number of rows to return per page. The value must be an integer from 1 to 100. Default value: 20.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeKVNamespacesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKVNamespacesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	delete(f, "Name")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeKVNamespacesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKVNamespacesResponseParams struct {
	// <p>Total number of rows that meet all filter conditions, unaffected by Offset and Limit.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>List of namespaces on this page. If there are no results on this page, an empty array is returned.</p>
	Namespaces []*KVNamespaceItem `json:"Namespaces,omitnil,omitempty" name:"Namespaces"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeKVNamespacesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeKVNamespacesResponseParams `json:"Response"`
}

func (r *DescribeKVNamespacesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKVNamespacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKVRecordRequestParams struct {
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>KV namespace ID under the site. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>UTF-8 text, 1–512 bytes. Spaces are preserved. C0/C1 control characters (including DEL) or unpaired UTF-16 surrogates are not allowed.</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`
}

type DescribeKVRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>KV namespace ID under the site. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>UTF-8 text, 1–512 bytes. Spaces are preserved. C0/C1 control characters (including DEL) or unpaired UTF-16 surrogates are not allowed.</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`
}

func (r *DescribeKVRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKVRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	delete(f, "Key")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeKVRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeKVRecordResponseParams struct {
	// <p>true if the key exists; false only if the key is confirmed not to exist</p>
	Found *bool `json:"Found,omitnil,omitempty" name:"Found"`

	// <p>Text if the key exists, and empty text is also considered a hit; null only if the key is confirmed missing</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeKVRecordResponse struct {
	*tchttp.BaseResponse
	Response *DescribeKVRecordResponseParams `json:"Response"`
}

func (r *DescribeKVRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeKVRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformMiddlewareEnvsRequestParams struct {
	// Site ID. It must be explicitly specified and contain at least one non-whitespace character.
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

type DescribePlatformMiddlewareEnvsRequest struct {
	*tchttp.BaseRequest
	
	// Site ID. It must be explicitly specified and contain at least one non-whitespace character.
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

func (r *DescribePlatformMiddlewareEnvsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformMiddlewareEnvsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePlatformMiddlewareEnvsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformMiddlewareEnvsResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePlatformMiddlewareEnvsResponse struct {
	*tchttp.BaseResponse
	Response *DescribePlatformMiddlewareEnvsResponseParams `json:"Response"`
}

func (r *DescribePlatformMiddlewareEnvsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformMiddlewareEnvsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformMiddlewareKvBindsRequestParams struct {
	// Site ID. It must be explicitly specified and contain at least one non-whitespace character.
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

type DescribePlatformMiddlewareKvBindsRequest struct {
	*tchttp.BaseRequest
	
	// Site ID. It must be explicitly specified and contain at least one non-whitespace character.
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

func (r *DescribePlatformMiddlewareKvBindsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformMiddlewareKvBindsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePlatformMiddlewareKvBindsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformMiddlewareKvBindsResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePlatformMiddlewareKvBindsResponse struct {
	*tchttp.BaseResponse
	Response *DescribePlatformMiddlewareKvBindsResponseParams `json:"Response"`
}

func (r *DescribePlatformMiddlewareKvBindsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformMiddlewareKvBindsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformMiddlewareRequestParams struct {
	// <p>Workspace ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

type DescribePlatformMiddlewareRequest struct {
	*tchttp.BaseRequest
	
	// <p>Workspace ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

func (r *DescribePlatformMiddlewareRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformMiddlewareRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePlatformMiddlewareRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformMiddlewareResponseParams struct {
	// <p>Middleware list.</p>
	Scripts []*MiddlewareScript `json:"Scripts,omitnil,omitempty" name:"Scripts"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePlatformMiddlewareResponse struct {
	*tchttp.BaseResponse
	Response *DescribePlatformMiddlewareResponseParams `json:"Response"`
}

func (r *DescribePlatformMiddlewareResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformMiddlewareResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformMiddlewareTokenRequestParams struct {
	// <p>Workspace ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Middleware file name.</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`
}

type DescribePlatformMiddlewareTokenRequest struct {
	*tchttp.BaseRequest
	
	// <p>Workspace ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Middleware file name.</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`
}

func (r *DescribePlatformMiddlewareTokenRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformMiddlewareTokenRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "FileName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePlatformMiddlewareTokenRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePlatformMiddlewareTokenResponseParams struct {
	// <p>Tencent Cloud COS bucket.</p>
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// <p>Tencent Cloud COS region.</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>Actual upload path, which is passed in when calling ModifyPlatformMiddleware.</p>
	SourceKey *string `json:"SourceKey,omitnil,omitempty" name:"SourceKey"`

	// <p>Temporary secret ID of the Tencent Cloud COS bucket.</p>
	TmpSecretId *string `json:"TmpSecretId,omitnil,omitempty" name:"TmpSecretId"`

	// <p>Temporary secret Key of the Tencent Cloud COS bucket.</p>
	TmpSecretKey *string `json:"TmpSecretKey,omitnil,omitempty" name:"TmpSecretKey"`

	// <p>Tencent Cloud COS Token.</p>
	SessionToken *string `json:"SessionToken,omitnil,omitempty" name:"SessionToken"`

	// <p>Expiration timestamp of the temporary secret key.</p><p>Unit: second</p>
	ExpiredTime *uint64 `json:"ExpiredTime,omitnil,omitempty" name:"ExpiredTime"`

	// <p>Maximum upload file size.</p><p>Unit: byte</p>
	MaxFileSizeBytes *uint64 `json:"MaxFileSizeBytes,omitnil,omitempty" name:"MaxFileSizeBytes"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePlatformMiddlewareTokenResponse struct {
	*tchttp.BaseResponse
	Response *DescribePlatformMiddlewareTokenResponseParams `json:"Response"`
}

func (r *DescribePlatformMiddlewareTokenResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePlatformMiddlewareTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProjectDatabasesRequestParams struct {
	// <p>Workspace ID, which must belong to the current account.</p><p>Makers site ID. The site guard uses it to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p><p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type DescribeProjectDatabasesRequest struct {
	*tchttp.BaseRequest
	
	// <p>Workspace ID, which must belong to the current account.</p><p>Makers site ID. The site guard uses it to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p><p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

func (r *DescribeProjectDatabasesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProjectDatabasesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProjectDatabasesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProjectDatabasesResponseParams struct {
	// <p>Undeleted databases bound to the project.</p><p>Bound databases</p>
	Databases []*ProjectDatabase `json:"Databases,omitnil,omitempty" name:"Databases"`

	// <p>Total number of matched entries.</p><p>Total count</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProjectDatabasesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeProjectDatabasesResponseParams `json:"Response"`
}

func (r *DescribeProjectDatabasesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProjectDatabasesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProjectEnvsRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Only return variables for this environment slug.</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`
}

type DescribeProjectEnvsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Only return variables for this environment slug.</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`
}

func (r *DescribeProjectEnvsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProjectEnvsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "Env")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProjectEnvsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProjectEnvsResponseParams struct {
	// <p>Environment variable.</p>
	EnvVars []*EnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProjectEnvsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeProjectEnvsResponseParams `json:"Response"`
}

func (r *DescribeProjectEnvsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProjectEnvsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProjectsRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Page offset, starting from 0. The backend skips Offset * Limit records.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Number of entries per page. Maximum value: 100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Filter conditions. Valid values of Name: ProjectId, Name, Status, and Provider.</p>
	Filters []*ProjectFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Query by project ID</p>
	ProjectIds []*string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>Sorting field. Valid values: CreatedOn and ModifiedOn. Default value: CreatedOn.</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>Sorting order. Valid values: Asc, Desc, ASC, and DESC. Default value: DESC.</p>
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`

	// <p>Source. Only Upload projects are returned when the value is drop.</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>Fuzzy search by project name</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`
}

type DescribeProjectsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Page offset, starting from 0. The backend skips Offset * Limit records.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Number of entries per page. Maximum value: 100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Filter conditions. Valid values of Name: ProjectId, Name, Status, and Provider.</p>
	Filters []*ProjectFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Query by project ID</p>
	ProjectIds []*string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>Sorting field. Valid values: CreatedOn and ModifiedOn. Default value: CreatedOn.</p>
	OrderBy *string `json:"OrderBy,omitnil,omitempty" name:"OrderBy"`

	// <p>Sorting order. Valid values: Asc, Desc, ASC, and DESC. Default value: DESC.</p>
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`

	// <p>Source. Only Upload projects are returned when the value is drop.</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>Fuzzy search by project name</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`
}

func (r *DescribeProjectsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProjectsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	delete(f, "ProjectIds")
	delete(f, "OrderBy")
	delete(f, "OrderType")
	delete(f, "Source")
	delete(f, "Query")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProjectsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProjectsResponseParams struct {
	// <p>Total.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>List of projects.</p>
	Projects []*Project `json:"Projects,omitnil,omitempty" name:"Projects"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProjectsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeProjectsResponseParams `json:"Response"`
}

func (r *DescribeProjectsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProjectsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTimingFunctionAnalysisDataRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Start time in ISO 8601 format with a time zone.</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time in ISO 8601 format with a time zone.</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Time granularity: min, 5min, hour, and day.</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>List of metric names: function_requestCount, function_cpuCostTime, function_wallClockTime, and p50/p90/p99 percentile metrics.</p>
	MetricNames []*string `json:"MetricNames,omitnil,omitempty" name:"MetricNames"`

	// <p>List of filter conditions</p>
	Filters []*AnalysisFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Statistical region: global, mainland, and overseas.</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Deployment environment slug</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>List of specified domain names</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`
}

type DescribeTimingFunctionAnalysisDataRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Start time in ISO 8601 format with a time zone.</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time in ISO 8601 format with a time zone.</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Time granularity: min, 5min, hour, and day.</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>List of metric names: function_requestCount, function_cpuCostTime, function_wallClockTime, and p50/p90/p99 percentile metrics.</p>
	MetricNames []*string `json:"MetricNames,omitnil,omitempty" name:"MetricNames"`

	// <p>List of filter conditions</p>
	Filters []*AnalysisFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Statistical region: global, mainland, and overseas.</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Deployment environment slug</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>List of specified domain names</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`
}

func (r *DescribeTimingFunctionAnalysisDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTimingFunctionAnalysisDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Interval")
	delete(f, "MetricNames")
	delete(f, "Filters")
	delete(f, "Area")
	delete(f, "ProjectId")
	delete(f, "Env")
	delete(f, "Hosts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTimingFunctionAnalysisDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTimingFunctionAnalysisDataResponseParams struct {
	// <p>List of edge function time series data</p>
	Data []*L7AnalysisDataItem `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTimingFunctionAnalysisDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTimingFunctionAnalysisDataResponseParams `json:"Response"`
}

func (r *DescribeTimingFunctionAnalysisDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTimingFunctionAnalysisDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTimingFunctionRequestCountDataRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Start time in ISO 8601 format with time zone.</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time in ISO 8601 format with time zone.</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Time granularity: min, 5min, hour, and day.</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>Statistical region: global, mainland, and overseas.</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Deployment environment slug</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>Specified domain list</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`
}

type DescribeTimingFunctionRequestCountDataRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Start time in ISO 8601 format with time zone.</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time in ISO 8601 format with time zone.</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Time granularity: min, 5min, hour, and day.</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>Statistical region: global, mainland, and overseas.</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Deployment environment slug</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>Specified domain list</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`
}

func (r *DescribeTimingFunctionRequestCountDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTimingFunctionRequestCountDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Interval")
	delete(f, "Area")
	delete(f, "ProjectId")
	delete(f, "Env")
	delete(f, "Hosts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTimingFunctionRequestCountDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTimingFunctionRequestCountDataResponseParams struct {
	// <p>Three curves: total requests, successful executions, and abnormal executions.</p>
	Data []*GroupedTypeValueItem `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTimingFunctionRequestCountDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTimingFunctionRequestCountDataResponseParams `json:"Response"`
}

func (r *DescribeTimingFunctionRequestCountDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTimingFunctionRequestCountDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTimingL7StatusCategoryDataRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Start time, in ISO 8601 format with time zone</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time, in ISO 8601 format with time zone</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Time granularity: min, 5min, hour, day</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>List of filter conditions</p>
	Filters []*AnalysisFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Statistical region: global, mainland, overseas</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>Project ID, filter by a single project</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Deployment environment slug</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>Specified list of domain names (takes precedence over automatic domain lookup by ProjectId)</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`
}

type DescribeTimingL7StatusCategoryDataRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Start time, in ISO 8601 format with time zone</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time, in ISO 8601 format with time zone</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Time granularity: min, 5min, hour, day</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>List of filter conditions</p>
	Filters []*AnalysisFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Statistical region: global, mainland, overseas</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>Project ID, filter by a single project</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Deployment environment slug</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>Specified list of domain names (takes precedence over automatic domain lookup by ProjectId)</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`
}

func (r *DescribeTimingL7StatusCategoryDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTimingL7StatusCategoryDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Interval")
	delete(f, "Filters")
	delete(f, "Area")
	delete(f, "ProjectId")
	delete(f, "Env")
	delete(f, "Hosts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTimingL7StatusCategoryDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTimingL7StatusCategoryDataResponseParams struct {
	// <p>Five time series curves categorized by status code</p>
	Data []*GroupedTypeValueItem `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTimingL7StatusCategoryDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTimingL7StatusCategoryDataResponseParams `json:"Response"`
}

func (r *DescribeTimingL7StatusCategoryDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTimingL7StatusCategoryDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeZoneCustomDomainsRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Only query these domains. If not specified, all domains under the project are returned.</p>
	CustomDomains []*CustomDomainInput `json:"CustomDomains,omitnil,omitempty" name:"CustomDomains"`
}

type DescribeZoneCustomDomainsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Only query these domains. If not specified, all domains under the project are returned.</p>
	CustomDomains []*CustomDomainInput `json:"CustomDomains,omitnil,omitempty" name:"CustomDomains"`
}

func (r *DescribeZoneCustomDomainsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeZoneCustomDomainsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "CustomDomains")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeZoneCustomDomainsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeZoneCustomDomainsResponseParams struct {
	// <p>Total.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Domain list.</p>
	PagesDomains []*ZoneDomain `json:"PagesDomains,omitnil,omitempty" name:"PagesDomains"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeZoneCustomDomainsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeZoneCustomDomainsResponseParams `json:"Response"`
}

func (r *DescribeZoneCustomDomainsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeZoneCustomDomainsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeZoneL7AnalysisDataRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Start time in ISO 8601 format with time zone, for example, 2026-12-08T15:00:00+08:00. The maximum span is 32 days.</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time in ISO 8601 format with time zone</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Time granularity: min, 5min, hour, day</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>List of metric names, such as l7Flow_flux, l7Flow_request, and l7Flow_bandwidth</p>
	MetricNames []*string `json:"MetricNames,omitnil,omitempty" name:"MetricNames"`
}

type DescribeZoneL7AnalysisDataRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Start time in ISO 8601 format with time zone, for example, 2026-12-08T15:00:00+08:00. The maximum span is 32 days.</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time in ISO 8601 format with time zone</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Time granularity: min, 5min, hour, day</p>
	Interval *string `json:"Interval,omitnil,omitempty" name:"Interval"`

	// <p>List of metric names, such as l7Flow_flux, l7Flow_request, and l7Flow_bandwidth</p>
	MetricNames []*string `json:"MetricNames,omitnil,omitempty" name:"MetricNames"`
}

func (r *DescribeZoneL7AnalysisDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeZoneL7AnalysisDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Interval")
	delete(f, "MetricNames")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeZoneL7AnalysisDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeZoneL7AnalysisDataResponseParams struct {
	// <p>List of L7 access time series data</p>
	Data []*L7AnalysisDataItem `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeZoneL7AnalysisDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeZoneL7AnalysisDataResponseParams `json:"Response"`
}

func (r *DescribeZoneL7AnalysisDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeZoneL7AnalysisDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DnsVerification struct {
	// <p>Record type. Valid value: TXT.</p>
	RecordType *string `json:"RecordType,omitnil,omitempty" name:"RecordType"`

	// <p>Host record.</p>
	Subdomain *string `json:"Subdomain,omitnil,omitempty" name:"Subdomain"`

	// <p>Record value.</p>
	RecordValue *string `json:"RecordValue,omitnil,omitempty" name:"RecordValue"`
}

type EnvVar struct {
	// <p>Variable name, up to 255 characters</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Variable value, up to 1000 characters</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>Variable ID. Do not pass this parameter when creating.</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>Remarks, up to 255 characters</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>slug of the environment where the variable takes effect, such as Production and Preview. Environments of multiple lines with the same Key cannot overlap.</p>
	Env []*string `json:"Env,omitnil,omitempty" name:"Env"`
}

type Environment struct {
	// <p>Environment identifier. It cannot be changed after creation.</p>
	Slug *string `json:"Slug,omitnil,omitempty" name:"Slug"`

	// <p>Environment name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Production,Preview,Custom</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>Associated branch. Wildcards are supported.</p>
	Branches []*string `json:"Branches,omitnil,omitempty" name:"Branches"`

	// <p>Indicates whether to deploy automatically. The value is always true for Production.</p>
	AutoDeploy *bool `json:"AutoDeploy,omitnil,omitempty" name:"AutoDeploy"`

	// <p>Bound custom domain name.</p>
	CustomDomains []*string `json:"CustomDomains,omitnil,omitempty" name:"CustomDomains"`

	// <p>Environment variable.</p>
	EnvVars []*EnvironmentEnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`

	// <p>Creation time.</p>
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// <p>Update time.</p>
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`
}

type EnvironmentEnvVar struct {
	// <p>Variable ID.</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>Variable name.</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Variable value.</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>Remarks.</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>slug of the environment where the variable takes effect.</p>
	Env []*string `json:"Env,omitnil,omitempty" name:"Env"`
}

type EnvironmentVariableInput struct {
	// <p>Environment variable ID. Only used by ModifyEnvironment: Pass in the ID of an existing variable to modify it by ID (Key can be changed); CreateEnvironment ignores this field.</p>
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>Variable name, up to 255 characters, must be unique within the same request.</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Variable value, up to 1000 characters.</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>Remarks, up to 255 characters.</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`
}

type EventSubscription struct {
	// <p>Subscription ID.</p>
	SubscriptionId *string `json:"SubscriptionId,omitnil,omitempty" name:"SubscriptionId"`

	// <p>Site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>List of project IDs subscribed. A null value indicates all projects under the site are subscribed.</p>
	ProjectIds []*string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>List of subscribed event types.</p>
	EventTypes []*string `json:"EventTypes,omitnil,omitempty" name:"EventTypes"`

	// <p>Notification method: webhook (Webhook push) or internal (in-site message).</p>
	NotificationType *string `json:"NotificationType,omitnil,omitempty" name:"NotificationType"`

	// <p>Webhook push URL. It is null for non-webhook methods.</p>
	TargetUrl *string `json:"TargetUrl,omitnil,omitempty" name:"TargetUrl"`

	// <p>Whether to enable.</p>
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`

	// <p>Creation time in ISO 8601 format (UTC).</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>Update time in ISO 8601 format (UTC).</p>
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`
}

// Predefined struct for user
type ExecuteDatabaseStatementRequestParams struct {
	// <p>ID of the platform-managed PostgreSQL database. The database must be in the READY state.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Only ADMIN is supported. The historical lowercase admin is also compatible.</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>SQL statement to execute, up to 10,000 characters. When executed through the console, each statement has a timeout of 15 seconds and returns up to 200 rows.</p>
	SQL *string `json:"SQL,omitnil,omitempty" name:"SQL"`

	// <p>Binding parameters, as a JSON array string. Only one SQL statement is allowed when this parameter is used.</p>
	Parameters *string `json:"Parameters,omitnil,omitempty" name:"Parameters"`

	// <p>Workspace ID, which must belong to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

type ExecuteDatabaseStatementRequest struct {
	*tchttp.BaseRequest
	
	// <p>ID of the platform-managed PostgreSQL database. The database must be in the READY state.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Only ADMIN is supported. The historical lowercase admin is also compatible.</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>SQL statement to execute, up to 10,000 characters. When executed through the console, each statement has a timeout of 15 seconds and returns up to 200 rows.</p>
	SQL *string `json:"SQL,omitnil,omitempty" name:"SQL"`

	// <p>Binding parameters, as a JSON array string. Only one SQL statement is allowed when this parameter is used.</p>
	Parameters *string `json:"Parameters,omitnil,omitempty" name:"Parameters"`

	// <p>Workspace ID, which must belong to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`
}

func (r *ExecuteDatabaseStatementRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExecuteDatabaseStatementRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DatabaseId")
	delete(f, "Scope")
	delete(f, "SQL")
	delete(f, "Parameters")
	delete(f, "ZoneId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ExecuteDatabaseStatementRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ExecuteDatabaseStatementResponseParams struct {
	// <p>ID of the platform-hosted PostgreSQL database.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Actual execution scope. The value ADMIN is returned.</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>PostgreSQL command tag of the last statement.</p>
	Command *string `json:"Command,omitnil,omitempty" name:"Command"`

	// <p>Number of rows affected or returned by the last statement.</p>
	RowCount *uint64 `json:"RowCount,omitnil,omitempty" name:"RowCount"`

	// <p>Row results of the last statement, as a JSON array string.</p>
	Rows *string `json:"Rows,omitnil,omitempty" name:"Rows"`

	// <p>Whether the result of the last statement is truncated.</p>
	Truncated *bool `json:"Truncated,omitnil,omitempty" name:"Truncated"`

	// <p>JSON array string of row-by-row results. The decoded Rows is an array.</p>
	Results *string `json:"Results,omitnil,omitempty" name:"Results"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ExecuteDatabaseStatementResponse struct {
	*tchttp.BaseResponse
	Response *ExecuteDatabaseStatementResponseParams `json:"Response"`
}

func (r *ExecuteDatabaseStatementResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExecuteDatabaseStatementResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type FileVerification struct {
	// <p>Verification file path.</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>Verification file content.</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`
}

type ForceRedirectConfig struct {
	// on or off
	Switch *string `json:"Switch,omitnil,omitempty" name:"Switch"`

	// 301,302,307,308
	RedirectStatusCode *int64 `json:"RedirectStatusCode,omitnil,omitempty" name:"RedirectStatusCode"`
}

type GroupedTypeValueItem struct {
	// <p>Group identifier, such as 1XX–5XX or total/ok/exception.</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>Legend name of the curve.</p>
	Legend *string `json:"Legend,omitnil,omitempty" name:"Legend"`

	// <p>List of metric time series in this group.</p>
	TypeValue []*MetricTypeValue `json:"TypeValue,omitnil,omitempty" name:"TypeValue"`
}

type HstsConfig struct {
	// on or off
	Switch *string `json:"Switch,omitnil,omitempty" name:"Switch"`

	// Validity period, in seconds
	MaxAge *int64 `json:"MaxAge,omitnil,omitempty" name:"MaxAge"`

	// on or off
	IncludeSubDomains *string `json:"IncludeSubDomains,omitnil,omitempty" name:"IncludeSubDomains"`

	// on or off
	Preload *string `json:"Preload,omitnil,omitempty" name:"Preload"`
}

type KVBindingItem struct {
	// <p>Namespace ID</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Name of the variable bound to this namespace in the project.</p>
	VarName *string `json:"VarName,omitnil,omitempty" name:"VarName"`
}

type KVNamespaceItem struct {
	// <p>Namespace ID.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>Namespace name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type L7AnalysisDataItem struct {
	// <p>List of time series data for each metric</p>
	TypeValue []*MetricTypeValue `json:"TypeValue,omitnil,omitempty" name:"TypeValue"`
}

type MetricTypeValue struct {
	// <p>Metric name.</p>
	MetricName *string `json:"MetricName,omitnil,omitempty" name:"MetricName"`

	// <p>Cumulative value over the interval.</p>
	Sum *float64 `json:"Sum,omitnil,omitempty" name:"Sum"`

	// <p>Maximum value over the interval.</p>
	Max *float64 `json:"Max,omitnil,omitempty" name:"Max"`

	// <p>Average value over the interval.</p>
	Avg *float64 `json:"Avg,omitnil,omitempty" name:"Avg"`

	// <p>Time series data points.</p>
	Detail []*TimingDetail `json:"Detail,omitnil,omitempty" name:"Detail"`
}

type MiddlewareScript struct {
	// <p>Workspace ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Middleware file name.</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>Middleware file size.</p>
	FileSize *uint64 `json:"FileSize,omitnil,omitempty" name:"FileSize"`

	// <p>Last upload time.</p>
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`

	// <p>Middleware activation status.</p>
	Published *bool `json:"Published,omitnil,omitempty" name:"Published"`
}

// Predefined struct for user
type ModifyDatabaseBindingRequestParams struct {
	// <p>Workspace ID, which must belong to the current account.</p><p>Makers site ID. The site guard is used to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the platform-hosted PostgreSQL database.</p><p>Database ID.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Project ID.</p><p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Environment variable prefix, which must start with a letter and can contain only letters, digits, and underscores. It can contain up to 63 characters and must be unique within a project.</p><p>New environment variable prefix. ^[A-Za-z][A-Za-z0-9_]{0,62}$, unique within a project.</p>
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`
}

type ModifyDatabaseBindingRequest struct {
	*tchttp.BaseRequest
	
	// <p>Workspace ID, which must belong to the current account.</p><p>Makers site ID. The site guard is used to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the platform-hosted PostgreSQL database.</p><p>Database ID.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Project ID.</p><p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Environment variable prefix, which must start with a letter and can contain only letters, digits, and underscores. It can contain up to 63 characters and must be unique within a project.</p><p>New environment variable prefix. ^[A-Za-z][A-Za-z0-9_]{0,62}$, unique within a project.</p>
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`
}

func (r *ModifyDatabaseBindingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDatabaseBindingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	delete(f, "ProjectId")
	delete(f, "Alias")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDatabaseBindingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDatabaseBindingResponseParams struct {
	// <p>Binding record ID, starting with pgbind-.</p><p>Binding record ID.</p>
	BindingId *string `json:"BindingId,omitnil,omitempty" name:"BindingId"`

	// <p>ID of the platform-managed PostgreSQL database.</p><p>Database ID.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Project ID.</p><p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Prefix of the bound environment variable.</p><p>Alias.</p>
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDatabaseBindingResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDatabaseBindingResponseParams `json:"Response"`
}

func (r *ModifyDatabaseBindingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDatabaseBindingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDomainHttpConfigRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Domain name whose HTTP configuration is to be modified</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>IPv6 switch</p>
	Ipv6 *SwitchConfig `json:"Ipv6,omitnil,omitempty" name:"Ipv6"`

	// <p>HTTP/2 switch</p>
	Http2 *SwitchConfig `json:"Http2,omitnil,omitempty" name:"Http2"`

	// <p>OCSP stapling switch</p>
	OcspStapling *SwitchConfig `json:"OcspStapling,omitnil,omitempty" name:"OcspStapling"`

	// <p>Forced HTTPS redirect</p>
	ForceRedirect *ForceRedirectConfig `json:"ForceRedirect,omitnil,omitempty" name:"ForceRedirect"`

	// <p>HSTS configuration</p>
	Hsts *HstsConfig `json:"Hsts,omitnil,omitempty" name:"Hsts"`
}

type ModifyDomainHttpConfigRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Domain name whose HTTP configuration is to be modified</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>IPv6 switch</p>
	Ipv6 *SwitchConfig `json:"Ipv6,omitnil,omitempty" name:"Ipv6"`

	// <p>HTTP/2 switch</p>
	Http2 *SwitchConfig `json:"Http2,omitnil,omitempty" name:"Http2"`

	// <p>OCSP stapling switch</p>
	OcspStapling *SwitchConfig `json:"OcspStapling,omitnil,omitempty" name:"OcspStapling"`

	// <p>Forced HTTPS redirect</p>
	ForceRedirect *ForceRedirectConfig `json:"ForceRedirect,omitnil,omitempty" name:"ForceRedirect"`

	// <p>HSTS configuration</p>
	Hsts *HstsConfig `json:"Hsts,omitnil,omitempty" name:"Hsts"`
}

func (r *ModifyDomainHttpConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDomainHttpConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Domain")
	delete(f, "Ipv6")
	delete(f, "Http2")
	delete(f, "OcspStapling")
	delete(f, "ForceRedirect")
	delete(f, "Hsts")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDomainHttpConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDomainHttpConfigResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDomainHttpConfigResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDomainHttpConfigResponseParams `json:"Response"`
}

func (r *ModifyDomainHttpConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDomainHttpConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEnvironmentRequestParams struct {
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>ID of the environment to modify (case-insensitive). Valid values for built-in environments: Production and Preview.</p>
	Slug *string `json:"Slug,omitnil,omitempty" name:"Slug"`

	// <p>Environment name, 2–32 characters. Built-in environments cannot be modified.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>List of associated Git branch rules. glob wildcards are supported, and each rule can contain up to 255 characters. Passing this parameter replaces the entire list, and the rules cannot overlap with those of other environments in the project.</p>
	Branches []*string `json:"Branches,omitnil,omitempty" name:"Branches"`

	// <p>Indicates whether to automatically deploy when associated branches are pushed. This parameter does not take effect for the Production environment.</p>
	AutoDeploy *bool `json:"AutoDeploy,omitnil,omitempty" name:"AutoDeploy"`

	// <p>Environment-specific environment variables. If not passed, the existing variables remain unchanged. If passed (including an empty array), all variables are replaced: Variables not in the list are deleted, and new keys are added.</p>
	EnvVars []*EnvironmentVariableInput `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`
}

type ModifyEnvironmentRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>ID of the environment to modify (case-insensitive). Valid values for built-in environments: Production and Preview.</p>
	Slug *string `json:"Slug,omitnil,omitempty" name:"Slug"`

	// <p>Environment name, 2–32 characters. Built-in environments cannot be modified.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>List of associated Git branch rules. glob wildcards are supported, and each rule can contain up to 255 characters. Passing this parameter replaces the entire list, and the rules cannot overlap with those of other environments in the project.</p>
	Branches []*string `json:"Branches,omitnil,omitempty" name:"Branches"`

	// <p>Indicates whether to automatically deploy when associated branches are pushed. This parameter does not take effect for the Production environment.</p>
	AutoDeploy *bool `json:"AutoDeploy,omitnil,omitempty" name:"AutoDeploy"`

	// <p>Environment-specific environment variables. If not passed, the existing variables remain unchanged. If passed (including an empty array), all variables are replaced: Variables not in the list are deleted, and new keys are added.</p>
	EnvVars []*EnvironmentVariableInput `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`
}

func (r *ModifyEnvironmentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEnvironmentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "Slug")
	delete(f, "Name")
	delete(f, "Branches")
	delete(f, "AutoDeploy")
	delete(f, "EnvVars")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyEnvironmentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEnvironmentResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyEnvironmentResponse struct {
	*tchttp.BaseResponse
	Response *ModifyEnvironmentResponseParams `json:"Response"`
}

func (r *ModifyEnvironmentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEnvironmentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEventSubscriptionsRequestParams struct {
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the subscription to modify, that is, the SubscriptionId returned by CreateEventSubscriptions / DescribeEventSubscriptions.</p>
	SubscriptionId *string `json:"SubscriptionId,omitnil,omitempty" name:"SubscriptionId"`

	// <p>List of subscribed project IDs. Each ID is 6 to 64 characters in length. If specified, the existing list is replaced as a whole. If not specified, the list remains unchanged.</p>
	ProjectIds []*string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>List of subscribed event types. If specified, at least one event type is required and the existing list is replaced as a whole. If not specified, the list remains unchanged. Valid values: deployment.created (deployment created), deployment.building (deployment building), deployment.succeeded (deployment succeeded), deployment.failed (deployment failed), deployment.promoted (deployment promoted), project.created (project created), project.deleted (project deleted), project.updated (project updated), domain.added (domain added), domain.verified (domain verified), domain.ssl.issued (domain certificate issued).</p>
	EventTypes []*string `json:"EventTypes,omitnil,omitempty" name:"EventTypes"`

	// <p>Webhook push URL, up to 500 characters. If not specified, it remains unchanged.</p>
	TargetUrl *string `json:"TargetUrl,omitnil,omitempty" name:"TargetUrl"`

	// <p>Webhook authentication Token, 8 to 128 characters in length. If not specified, it remains unchanged.</p>
	WebhookToken *string `json:"WebhookToken,omitnil,omitempty" name:"WebhookToken"`

	// <p>Whether to enable the subscription. If not specified, it remains unchanged.</p>
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`
}

type ModifyEventSubscriptionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the subscription to modify, that is, the SubscriptionId returned by CreateEventSubscriptions / DescribeEventSubscriptions.</p>
	SubscriptionId *string `json:"SubscriptionId,omitnil,omitempty" name:"SubscriptionId"`

	// <p>List of subscribed project IDs. Each ID is 6 to 64 characters in length. If specified, the existing list is replaced as a whole. If not specified, the list remains unchanged.</p>
	ProjectIds []*string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>List of subscribed event types. If specified, at least one event type is required and the existing list is replaced as a whole. If not specified, the list remains unchanged. Valid values: deployment.created (deployment created), deployment.building (deployment building), deployment.succeeded (deployment succeeded), deployment.failed (deployment failed), deployment.promoted (deployment promoted), project.created (project created), project.deleted (project deleted), project.updated (project updated), domain.added (domain added), domain.verified (domain verified), domain.ssl.issued (domain certificate issued).</p>
	EventTypes []*string `json:"EventTypes,omitnil,omitempty" name:"EventTypes"`

	// <p>Webhook push URL, up to 500 characters. If not specified, it remains unchanged.</p>
	TargetUrl *string `json:"TargetUrl,omitnil,omitempty" name:"TargetUrl"`

	// <p>Webhook authentication Token, 8 to 128 characters in length. If not specified, it remains unchanged.</p>
	WebhookToken *string `json:"WebhookToken,omitnil,omitempty" name:"WebhookToken"`

	// <p>Whether to enable the subscription. If not specified, it remains unchanged.</p>
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`
}

func (r *ModifyEventSubscriptionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEventSubscriptionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "SubscriptionId")
	delete(f, "ProjectIds")
	delete(f, "EventTypes")
	delete(f, "TargetUrl")
	delete(f, "WebhookToken")
	delete(f, "IsActive")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyEventSubscriptionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyEventSubscriptionsResponseParams struct {
	// <p>ID of the modified subscription.</p>
	SubscriptionId *string `json:"SubscriptionId,omitnil,omitempty" name:"SubscriptionId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyEventSubscriptionsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyEventSubscriptionsResponseParams `json:"Response"`
}

func (r *ModifyEventSubscriptionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyEventSubscriptionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPlatformMiddlewareEnvsRequestParams struct {
	// Site ID. It must be explicitly specified and contain at least one non-whitespace character.
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// Complete list of target environment variables, with a maximum of 64 entries. Pass an empty array to clear all variables.
	Envs []*PlatformMiddlewareEnvItem `json:"Envs,omitnil,omitempty" name:"Envs"`
}

type ModifyPlatformMiddlewareEnvsRequest struct {
	*tchttp.BaseRequest
	
	// Site ID. It must be explicitly specified and contain at least one non-whitespace character.
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// Complete list of target environment variables, with a maximum of 64 entries. Pass an empty array to clear all variables.
	Envs []*PlatformMiddlewareEnvItem `json:"Envs,omitnil,omitempty" name:"Envs"`
}

func (r *ModifyPlatformMiddlewareEnvsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPlatformMiddlewareEnvsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Envs")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyPlatformMiddlewareEnvsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPlatformMiddlewareEnvsResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyPlatformMiddlewareEnvsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyPlatformMiddlewareEnvsResponseParams `json:"Response"`
}

func (r *ModifyPlatformMiddlewareEnvsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPlatformMiddlewareEnvsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPlatformMiddlewareKvBindsRequestParams struct {
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Complete list of target bindings; Pass an empty array to clear all bindings.</p>
	Binds []*PlatformMiddlewareKvBindItem `json:"Binds,omitnil,omitempty" name:"Binds"`
}

type ModifyPlatformMiddlewareKvBindsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Complete list of target bindings; Pass an empty array to clear all bindings.</p>
	Binds []*PlatformMiddlewareKvBindItem `json:"Binds,omitnil,omitempty" name:"Binds"`
}

func (r *ModifyPlatformMiddlewareKvBindsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPlatformMiddlewareKvBindsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "Binds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyPlatformMiddlewareKvBindsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPlatformMiddlewareKvBindsResponseParams struct {
	// <p>Complete binding list.</p>
	Binds []*PlatformMiddlewareKvBind `json:"Binds,omitnil,omitempty" name:"Binds"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyPlatformMiddlewareKvBindsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyPlatformMiddlewareKvBindsResponseParams `json:"Response"`
}

func (r *ModifyPlatformMiddlewareKvBindsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPlatformMiddlewareKvBindsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPlatformMiddlewareRequestParams struct {
	// <p>Workspace ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Name of the uploaded middleware file.</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>SourceKey returned by DescribePlatformMiddlewareToken.<br>Before calling this API, make sure to query the COS temporary key using the above API and then upload the middleware content to the platform COS bucket.</p>
	SourceKey *string `json:"SourceKey,omitnil,omitempty" name:"SourceKey"`
}

type ModifyPlatformMiddlewareRequest struct {
	*tchttp.BaseRequest
	
	// <p>Workspace ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Name of the uploaded middleware file.</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>SourceKey returned by DescribePlatformMiddlewareToken.<br>Before calling this API, make sure to query the COS temporary key using the above API and then upload the middleware content to the platform COS bucket.</p>
	SourceKey *string `json:"SourceKey,omitnil,omitempty" name:"SourceKey"`
}

func (r *ModifyPlatformMiddlewareRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPlatformMiddlewareRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "FileName")
	delete(f, "SourceKey")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyPlatformMiddlewareRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyPlatformMiddlewareResponseParams struct {
	// <p>Workspace ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Name of the uploaded middleware file.</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>File size.</p>
	FileSize *uint64 `json:"FileSize,omitnil,omitempty" name:"FileSize"`

	// <p>Last upload time.</p>
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`

	// <p>Status of the platform middleware.</p><p>Valid values:</p><ul><li>true: effective</li><li>false: not effective</li></ul>
	Published *bool `json:"Published,omitnil,omitempty" name:"Published"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyPlatformMiddlewareResponse struct {
	*tchttp.BaseResponse
	Response *ModifyPlatformMiddlewareResponseParams `json:"Response"`
}

func (r *ModifyPlatformMiddlewareResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyPlatformMiddlewareResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProjectEnvsRequestParams struct {
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Environment variables to write.</p>
	EnvVars []*EnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`
}

type ModifyProjectEnvsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Environment variables to write.</p>
	EnvVars []*EnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`
}

func (r *ModifyProjectEnvsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProjectEnvsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "EnvVars")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyProjectEnvsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProjectEnvsResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyProjectEnvsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyProjectEnvsResponseParams `json:"Response"`
}

func (r *ModifyProjectEnvsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProjectEnvsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProjectRequestParams struct {
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Project name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Project root directory.</p>
	RootDir *string `json:"RootDir,omitnil,omitempty" name:"RootDir"`

	// <p>Build artifact directory.</p>
	OutputDir *string `json:"OutputDir,omitnil,omitempty" name:"OutputDir"`

	// <p>Build command.</p>
	BuildCmd *string `json:"BuildCmd,omitnil,omitempty" name:"BuildCmd"`

	// <p>Install command.</p>
	InstallCmd *string `json:"InstallCmd,omitnil,omitempty" name:"InstallCmd"`

	// <p>Framework.</p>
	Framework *string `json:"Framework,omitnil,omitempty" name:"Framework"`

	// <p>Cover URL.</p>
	CoverUrl *string `json:"CoverUrl,omitnil,omitempty" name:"CoverUrl"`

	// <p>Node.js version.</p>
	NodeJsVersion *string `json:"NodeJsVersion,omitnil,omitempty" name:"NodeJsVersion"`

	// <p>Build specification.</p><p>Valid values:</p><ul><li>standard: 4C6G, the default specification, available for all plans.</li><li>enhanced: 8C14G, available for Pro and higher plans. If declared in a lower plan, it is processed as standard and a prompt to upgrade is displayed.</li></ul>
	BuildMachine *string `json:"BuildMachine,omitnil,omitempty" name:"BuildMachine"`
}

type ModifyProjectRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Project name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Project root directory.</p>
	RootDir *string `json:"RootDir,omitnil,omitempty" name:"RootDir"`

	// <p>Build artifact directory.</p>
	OutputDir *string `json:"OutputDir,omitnil,omitempty" name:"OutputDir"`

	// <p>Build command.</p>
	BuildCmd *string `json:"BuildCmd,omitnil,omitempty" name:"BuildCmd"`

	// <p>Install command.</p>
	InstallCmd *string `json:"InstallCmd,omitnil,omitempty" name:"InstallCmd"`

	// <p>Framework.</p>
	Framework *string `json:"Framework,omitnil,omitempty" name:"Framework"`

	// <p>Cover URL.</p>
	CoverUrl *string `json:"CoverUrl,omitnil,omitempty" name:"CoverUrl"`

	// <p>Node.js version.</p>
	NodeJsVersion *string `json:"NodeJsVersion,omitnil,omitempty" name:"NodeJsVersion"`

	// <p>Build specification.</p><p>Valid values:</p><ul><li>standard: 4C6G, the default specification, available for all plans.</li><li>enhanced: 8C14G, available for Pro and higher plans. If declared in a lower plan, it is processed as standard and a prompt to upgrade is displayed.</li></ul>
	BuildMachine *string `json:"BuildMachine,omitnil,omitempty" name:"BuildMachine"`
}

func (r *ModifyProjectRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProjectRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "Name")
	delete(f, "RootDir")
	delete(f, "OutputDir")
	delete(f, "BuildCmd")
	delete(f, "InstallCmd")
	delete(f, "Framework")
	delete(f, "CoverUrl")
	delete(f, "NodeJsVersion")
	delete(f, "BuildMachine")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyProjectRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProjectResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyProjectResponse struct {
	*tchttp.BaseResponse
	Response *ModifyProjectResponseParams `json:"Response"`
}

func (r *ModifyProjectResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProjectResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyZoneCustomDomainEnvRequestParams struct {
	// <p>Site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Domain name</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>Target environment slug</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`
}

type ModifyZoneCustomDomainEnvRequest struct {
	*tchttp.BaseRequest
	
	// <p>Site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Domain name</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>Target environment slug</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`
}

func (r *ModifyZoneCustomDomainEnvRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyZoneCustomDomainEnvRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "Domain")
	delete(f, "Env")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyZoneCustomDomainEnvRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyZoneCustomDomainEnvResponseParams struct {
	// <p>Domain name.</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>slug of the environment after switching.</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyZoneCustomDomainEnvResponse struct {
	*tchttp.BaseResponse
	Response *ModifyZoneCustomDomainEnvResponseParams `json:"Response"`
}

func (r *ModifyZoneCustomDomainEnvResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyZoneCustomDomainEnvResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type NsVerification struct {
	// <p>NS server.</p>
	NameServers []*string `json:"NameServers,omitnil,omitempty" name:"NameServers"`
}

type OwnershipVerification struct {
	// <p>DNS verification</p>
	DnsVerification *DnsVerification `json:"DnsVerification,omitnil,omitempty" name:"DnsVerification"`

	// <p>File verification</p>
	FileVerification *FileVerification `json:"FileVerification,omitnil,omitempty" name:"FileVerification"`

	// <p>NS verification</p>
	NsVerification *NsVerification `json:"NsVerification,omitnil,omitempty" name:"NsVerification"`
}

type PlatformMiddlewareEnvItem struct {
	// <p>Variable name, consisting of 1–63 letters, digits, and underscores, and cannot start with a digit.</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Variable value. Required and non-empty for plaintext; required for creating encrypted variables, and can be omitted or left empty when updating to keep the original ciphertext. A single value can be up to 5 KB (UTF-8 bytes).</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>Indicates whether to store the variable in encrypted form. This cannot be modified after creation. To change it, delete the variable and create it again with the new type.</p>
	IsSecret *bool `json:"IsSecret,omitnil,omitempty" name:"IsSecret"`

	// <p>When renaming an encrypted variable, enter the original variable name to keep the original ciphertext.</p>
	SourceKey *string `json:"SourceKey,omitnil,omitempty" name:"SourceKey"`
}

type PlatformMiddlewareKvBind struct {
	// <p>Binding record ID.</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>ID of the site to which it belongs.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Namespace ID, which is the same as OeKvNsId in other KV APIs.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>Global variable name used in scripts.</p>
	VarName *string `json:"VarName,omitnil,omitempty" name:"VarName"`

	// <p>Namespace name.</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>Creation time.</p>
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// <p>Last modified time.</p>
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`
}

type PlatformMiddlewareKvBindItem struct {
	// <p>KV namespace ID of the site, used to specify the namespace associated with the request middleware KV binding.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>Global variable name used in scripts. It cannot be MAKERS_KV_CACHE.</p>
	VarName *string `json:"VarName,omitnil,omitempty" name:"VarName"`
}

type Project struct {
	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Project name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Project status. Valid values: Normal, Ban, Unlink, Process, Pending, and Offline.</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Site ID.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Acceleration region. Valid values: mainland, overseas, and global.</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>Code source. Valid values: Github, Gitee, Coding, Upload, Gitlab, Bitbucket, and Cnb.</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>Creation source. Valid values: Template, Custom, CLI, and Guest.</p>
	Channel *string `json:"Channel,omitnil,omitempty" name:"Channel"`

	// <p>Preset domain name.</p>
	PresetDomain *string `json:"PresetDomain,omitnil,omitempty" name:"PresetDomain"`

	// <p>Preset domain name status.</p>
	PresetDomainStatus *string `json:"PresetDomainStatus,omitnil,omitempty" name:"PresetDomainStatus"`

	// <p>Project root directory.</p>
	RootDir *string `json:"RootDir,omitnil,omitempty" name:"RootDir"`

	// <p>Build artifact directory.</p>
	OutputDir *string `json:"OutputDir,omitnil,omitempty" name:"OutputDir"`

	// <p>Build command.</p>
	BuildCmd *string `json:"BuildCmd,omitnil,omitempty" name:"BuildCmd"`

	// <p>Install command.</p>
	InstallCmd *string `json:"InstallCmd,omitnil,omitempty" name:"InstallCmd"`

	// <p>Framework.</p>
	Framework *string `json:"Framework,omitnil,omitempty" name:"Framework"`

	// <p>Node.js version.</p>
	NodejsVersion *string `json:"NodejsVersion,omitnil,omitempty" name:"NodejsVersion"`

	// <p>Repository URL.</p>
	RepoUrl *string `json:"RepoUrl,omitnil,omitempty" name:"RepoUrl"`

	// <p>Repository owner.</p>
	RepoOwner *string `json:"RepoOwner,omitnil,omitempty" name:"RepoOwner"`

	// <p>Repository name.</p>
	RepoName *string `json:"RepoName,omitnil,omitempty" name:"RepoName"`

	// <p>Production branch.</p>
	RepoBranch *string `json:"RepoBranch,omitnil,omitempty" name:"RepoBranch"`

	// <p>Preview branch.</p>
	RepoPreBranches []*string `json:"RepoPreBranches,omitnil,omitempty" name:"RepoPreBranches"`

	// <p>Deployment region.</p>
	Regions *Regions `json:"Regions,omitnil,omitempty" name:"Regions"`

	// <p>Environment variable.</p>
	EnvVars []*ProjectEnvVar `json:"EnvVars,omitnil,omitempty" name:"EnvVars"`

	// <p>Custom domain.</p>
	CustomDomains []*CustomDomainItem `json:"CustomDomains,omitnil,omitempty" name:"CustomDomains"`

	// <p>Latest deployment.</p>
	Deployment *ProjectDeployment `json:"Deployment,omitnil,omitempty" name:"Deployment"`

	// <p>Whether it is an Agent project. 1: Yes; 0: No.</p>
	IsAgent *int64 `json:"IsAgent,omitnil,omitempty" name:"IsAgent"`

	// <p>Agent framework. This field is empty for non-Agent projects.</p>
	AgentFramework *string `json:"AgentFramework,omitnil,omitempty" name:"AgentFramework"`

	// <p>Whether a user-level wildcard domain is matched. 1: Yes; 0: No.</p>
	IsTld *int64 `json:"IsTld,omitnil,omitempty" name:"IsTld"`

	// <p>Creation time.</p>
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// <p>Update time.</p>
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`

	// <p>Build specification customer contract.</p><p>Enumeration values:</p><ul><li>standard: 4C6G, default tier, available for all plans.</li><li>enhanced: 8C14G, available for Pro and higher plans. If declared in a lower-tier plan, it is processed as standard and a prompt to upgrade is displayed.</li></ul><p>Default value: standard.</p>
	BuildMachine *string `json:"BuildMachine,omitnil,omitempty" name:"BuildMachine"`
}

type ProjectDatabase struct {
	// <p>Binding record ID, starting with pgbind-</p>
	BindingId *string `json:"BindingId,omitnil,omitempty" name:"BindingId"`

	// <p>Database ID</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Database name</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Display name</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>Database status</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Whether the storage is set to read-only due to exceeding the limit</p>
	StorageOverLimit *bool `json:"StorageOverLimit,omitnil,omitempty" name:"StorageOverLimit"`

	// <p>Environment variable prefix</p>
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// <p>Data API address. It is not returned if it does not exist.</p>
	DataApiUrl *string `json:"DataApiUrl,omitnil,omitempty" name:"DataApiUrl"`
}

type ProjectDeployment struct {
	// <p>Deployment ID.</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`

	// <p>Project ID.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Deployment status.</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Build duration, in milliseconds.</p>
	BuildCost *string `json:"BuildCost,omitnil,omitempty" name:"BuildCost"`

	// <p>Trigger source.</p>
	ViaMeta *string `json:"ViaMeta,omitnil,omitempty" name:"ViaMeta"`

	// <p>Environment slug.</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>Branch.</p>
	RepoBranch *string `json:"RepoBranch,omitnil,omitempty" name:"RepoBranch"`

	// <p>Commit hash.</p>
	RepoCommitHash *string `json:"RepoCommitHash,omitnil,omitempty" name:"RepoCommitHash"`

	// <p>Commit message.</p>
	RepoCommitMsg *string `json:"RepoCommitMsg,omitnil,omitempty" name:"RepoCommitMsg"`

	// <p>Preview URL.</p>
	PreviewUrl *string `json:"PreviewUrl,omitnil,omitempty" name:"PreviewUrl"`

	// <p>Cover URL.</p>
	CoverUrl *string `json:"CoverUrl,omitnil,omitempty" name:"CoverUrl"`

	// <p>Creation time.</p>
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`

	// <p>Update time.</p>
	ModifiedOn *string `json:"ModifiedOn,omitnil,omitempty" name:"ModifiedOn"`

	// <p>Repository URL used for this deployment.</p>
	DplRepoUrl *string `json:"DplRepoUrl,omitnil,omitempty" name:"DplRepoUrl"`
}

type ProjectEnvVar struct {
	// <p>Variable name</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Variable value</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type ProjectFilter struct {
	// <p>Filter field. Valid values: ProjectId, Name, Status, and Provider.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Filter value</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

// Predefined struct for user
type PutKVRecordRequestParams struct {
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the KV namespace under the site. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>UTF-8 text, 1–512 bytes. Spaces are retained. C0/C1 control characters (including DEL) and unpaired UTF-16 surrogates are not allowed.</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Non-empty UTF-8 text, 1–1048576 bytes (1 MiB). Unpaired UTF-16 surrogates are not allowed. Submit the text directly without Base64 encoding.</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type PutKVRecordRequest struct {
	*tchttp.BaseRequest
	
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the KV namespace under the site. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>UTF-8 text, 1–512 bytes. Spaces are retained. C0/C1 control characters (including DEL) and unpaired UTF-16 surrogates are not allowed.</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Non-empty UTF-8 text, 1–1048576 bytes (1 MiB). Unpaired UTF-16 surrogates are not allowed. Submit the text directly without Base64 encoding.</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

func (r *PutKVRecordRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PutKVRecordRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	delete(f, "Key")
	delete(f, "Value")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PutKVRecordRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PutKVRecordResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PutKVRecordResponse struct {
	*tchttp.BaseResponse
	Response *PutKVRecordResponseParams `json:"Response"`
}

func (r *PutKVRecordResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PutKVRecordResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Regions struct {
	// <p>Chinese mainland region</p>
	Mainland []*string `json:"Mainland,omitnil,omitempty" name:"Mainland"`

	// <p>Overseas region</p>
	Overseas []*string `json:"Overseas,omitnil,omitempty" name:"Overseas"`
}

// Predefined struct for user
type RevealDatabaseCredentialRequestParams struct {
	// <p>Workspace ID, which must belong to the current account.</p><p>Makers site ID. The site guard is used to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the platform-managed PostgreSQL database. The database must be in the READY state.</p><p>Database ID. The database must be READY.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Credential scope. Only `authenticator` is accepted. Default value: `authenticator`.</p><p>Only `authenticator` is accepted. If not passed, the default value `authenticator` is used.</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`
}

type RevealDatabaseCredentialRequest struct {
	*tchttp.BaseRequest
	
	// <p>Workspace ID, which must belong to the current account.</p><p>Makers site ID. The site guard is used to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the platform-managed PostgreSQL database. The database must be in the READY state.</p><p>Database ID. The database must be READY.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Credential scope. Only `authenticator` is accepted. Default value: `authenticator`.</p><p>Only `authenticator` is accepted. If not passed, the default value `authenticator` is used.</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`
}

func (r *RevealDatabaseCredentialRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RevealDatabaseCredentialRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	delete(f, "Scope")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RevealDatabaseCredentialRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RevealDatabaseCredentialResponseParams struct {
	// <p>ID of the platform-managed PostgreSQL database.</p><p>Database ID</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Fixed value: authenticator.</p><p>Fixed value: authenticator</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Public key of Data API, starting with pk_. This field is not returned if it does not exist.</p><p>Starts with pk_. This field is not returned if it does not exist in the ledger.</p>
	PublishableKey *string `json:"PublishableKey,omitnil,omitempty" name:"PublishableKey"`

	// <p>Used only on the server side, starting with sk_. This field is not returned if it does not exist.</p><p>Starts with sk_. It can only be stored on the server side. This field is not returned if it does not exist in the ledger.</p>
	SecretKey *string `json:"SecretKey,omitnil,omitempty" name:"SecretKey"`

	// <p>Hostname of Data API. This field is not returned if it is unavailable.</p><p>Hostname of Data API</p>
	DataApiHost *string `json:"DataApiHost,omitnil,omitempty" name:"DataApiHost"`

	// <p>Data API URL. This field is not returned if it is unavailable.</p><p>https://{DataApiHost}/rest/v1</p>
	DataApiUrl *string `json:"DataApiUrl,omitnil,omitempty" name:"DataApiUrl"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RevealDatabaseCredentialResponse struct {
	*tchttp.BaseResponse
	Response *RevealDatabaseCredentialResponseParams `json:"Response"`
}

func (r *RevealDatabaseCredentialResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RevealDatabaseCredentialResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RevertDeploymentRequestParams struct {
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Target deployment ID. The deployment must have the Env set to Production and the Status set to Success.</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

type RevertDeploymentRequest struct {
	*tchttp.BaseRequest
	
	// <p>Makers site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>Target deployment ID. The deployment must have the Env set to Production and the Status set to Success.</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`
}

func (r *RevertDeploymentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RevertDeploymentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "ProjectId")
	delete(f, "DeploymentId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RevertDeploymentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RevertDeploymentResponseParams struct {
	// <p>ID of the production deployment after the switch.</p>
	DeploymentId *string `json:"DeploymentId,omitnil,omitempty" name:"DeploymentId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RevertDeploymentResponse struct {
	*tchttp.BaseResponse
	Response *RevertDeploymentResponseParams `json:"Response"`
}

func (r *RevertDeploymentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RevertDeploymentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RotateDatabaseCredentialRequestParams struct {
	// <p>Workspace ID. It must belong to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the platform-managed PostgreSQL database. The database must be in the READY state.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>PUBLISHABLE_KEY: rotates only the PublishableKey. SECRET_KEY: rotates only the SecretKey. ALL: rotates both keys. No default value.</p>
	CredentialType *string `json:"CredentialType,omitnil,omitempty" name:"CredentialType"`
}

type RotateDatabaseCredentialRequest struct {
	*tchttp.BaseRequest
	
	// <p>Workspace ID. It must belong to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the platform-managed PostgreSQL database. The database must be in the READY state.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>PUBLISHABLE_KEY: rotates only the PublishableKey. SECRET_KEY: rotates only the SecretKey. ALL: rotates both keys. No default value.</p>
	CredentialType *string `json:"CredentialType,omitnil,omitempty" name:"CredentialType"`
}

func (r *RotateDatabaseCredentialRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RotateDatabaseCredentialRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	delete(f, "CredentialType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RotateDatabaseCredentialRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RotateDatabaseCredentialResponseParams struct {
	// <p>ID of the database whose credential has been rotated.</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Scope of this rotation, consistent with the requested value.</p>
	CredentialType *string `json:"CredentialType,omitnil,omitempty" name:"CredentialType"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RotateDatabaseCredentialResponse struct {
	*tchttp.BaseResponse
	Response *RotateDatabaseCredentialResponseParams `json:"Response"`
}

func (r *RotateDatabaseCredentialResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RotateDatabaseCredentialResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SwitchConfig struct {
	// on or off
	Switch *string `json:"Switch,omitnil,omitempty" name:"Switch"`
}

type TenantTokenData struct {
	// <p>Token ID</p>
	TokenId *string `json:"TokenId,omitnil,omitempty" name:"TokenId"`

	// <p>Token in plaintext. The CLI in the sandbox uses it to call the Token gateway.</p>
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`

	// <p>Token name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Token type. It is always tenant.</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>Last active time, in Unix seconds. Empty if never used.</p>
	Active *int64 `json:"Active,omitnil,omitempty" name:"Active"`

	// <p>Expiration time, in Unix seconds.</p>
	Expired *int64 `json:"Expired,omitnil,omitempty" name:"Expired"`

	// <p>Creation time.</p>
	CreatedOn *string `json:"CreatedOn,omitnil,omitempty" name:"CreatedOn"`
}

type TimingDetail struct {
	// <p>Unix timestamp in seconds.</p>
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// <p>Metric value at the time point.</p>
	Value *float64 `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type UnbindDatabaseRequestParams struct {
	// <p>Workspace ID, which must belong to the current account.</p><p>Makers site ID. The site guard is used to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the platform-managed PostgreSQL database.</p><p>Database ID</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Project ID.</p><p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type UnbindDatabaseRequest struct {
	*tchttp.BaseRequest
	
	// <p>Workspace ID, which must belong to the current account.</p><p>Makers site ID. The site guard is used to confirm that the site belongs to the current account.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the platform-managed PostgreSQL database.</p><p>Database ID</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Project ID.</p><p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

func (r *UnbindDatabaseRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindDatabaseRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "DatabaseId")
	delete(f, "ProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UnbindDatabaseRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnbindDatabaseResponseParams struct {
	// <p>Binding record ID, starting with pgbind-.</p><p>Binding record ID</p>
	BindingId *string `json:"BindingId,omitnil,omitempty" name:"BindingId"`

	// <p>ID of the platform-managed PostgreSQL database.</p><p>Database ID</p>
	DatabaseId *string `json:"DatabaseId,omitnil,omitempty" name:"DatabaseId"`

	// <p>Project ID.</p><p>Project ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UnbindDatabaseResponse struct {
	*tchttp.BaseResponse
	Response *UnbindDatabaseResponseParams `json:"Response"`
}

func (r *UnbindDatabaseResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindDatabaseResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnbindKVNamespaceFromProjectRequestParams struct {
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the KV namespace under this site. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>ID of the project under the same site. It must contain at least one non-whitespace character.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

type UnbindKVNamespaceFromProjectRequest struct {
	*tchttp.BaseRequest
	
	// <p>Site ID. It must be explicitly specified and contain at least one non-whitespace character.</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>ID of the KV namespace under this site. It must contain at least one non-whitespace character.</p>
	NamespaceId *string `json:"NamespaceId,omitnil,omitempty" name:"NamespaceId"`

	// <p>ID of the project under the same site. It must contain at least one non-whitespace character.</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`
}

func (r *UnbindKVNamespaceFromProjectRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindKVNamespaceFromProjectRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ZoneId")
	delete(f, "NamespaceId")
	delete(f, "ProjectId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UnbindKVNamespaceFromProjectRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnbindKVNamespaceFromProjectResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UnbindKVNamespaceFromProjectResponse struct {
	*tchttp.BaseResponse
	Response *UnbindKVNamespaceFromProjectResponseParams `json:"Response"`
}

func (r *UnbindKVNamespaceFromProjectResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindKVNamespaceFromProjectResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ZoneDomain struct {
	// <p>Custom or Preset</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>Domain name</p>
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>Domain name status</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Bound environment slug. Default value: Production</p>
	Env *string `json:"Env,omitnil,omitempty" name:"Env"`

	// <p>Site ID</p>
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>Acceleration region</p>
	Area *string `json:"Area,omitnil,omitempty" name:"Area"`

	// <p>CNAME</p>
	Cname *string `json:"Cname,omitnil,omitempty" name:"Cname"`

	// <p>Main domain name</p>
	MainDomain *string `json:"MainDomain,omitnil,omitempty" name:"MainDomain"`

	// <p>IPv6</p>
	Ipv6 *SwitchConfig `json:"Ipv6,omitnil,omitempty" name:"Ipv6"`

	// <p>HTTP/2</p>
	Http2 *SwitchConfig `json:"Http2,omitnil,omitempty" name:"Http2"`

	// <p>OCSP</p>
	OcspStapling *SwitchConfig `json:"OcspStapling,omitnil,omitempty" name:"OcspStapling"`

	// <p>Force HTTPS</p>
	ForceRedirect *ForceRedirectConfig `json:"ForceRedirect,omitnil,omitempty" name:"ForceRedirect"`

	// <p>HSTS</p>
	Hsts *HstsConfig `json:"Hsts,omitnil,omitempty" name:"Hsts"`

	// <p>Ownership verification</p>
	OwnershipVerification *OwnershipVerification `json:"OwnershipVerification,omitnil,omitempty" name:"OwnershipVerification"`
}