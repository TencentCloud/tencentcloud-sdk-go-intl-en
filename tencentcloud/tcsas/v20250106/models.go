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

package v20250106

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/json"
)

type APPOverview struct {
	// No description available.
	// Note: This field may return null, indicating that no valid values can be obtained.
	BaseData *APPOverviewData `json:"BaseData,omitnil,omitempty" name:"BaseData"`

	// Superapp overview summary data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Overview *APPOverviewData `json:"Overview,omitnil,omitempty" name:"Overview"`

	// No description available.
	// Note: This field may return null, indicating that no valid values can be obtained.
	PageData *APPOverviewData `json:"PageData,omitnil,omitempty" name:"PageData"`

	// No description available.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Payment *APPOverviewData `json:"Payment,omitnil,omitempty" name:"Payment"`
}

type APPOverviewData struct {
	// Superapp active device count.
	AllActiveDeviceNum *int64 `json:"AllActiveDeviceNum,omitnil,omitempty" name:"AllActiveDeviceNum"`

	// Superapp new device count.
	AllNewDeviceNum *int64 `json:"AllNewDeviceNum,omitnil,omitempty" name:"AllNewDeviceNum"`

	// Mini program team count.
	CorpNum *int64 `json:"CorpNum,omitnil,omitempty" name:"CorpNum"`

	// Mini game active device count.
	GameActiveDeviceNum *int64 `json:"GameActiveDeviceNum,omitnil,omitempty" name:"GameActiveDeviceNum"`

	// Mini game new device count.
	GameNewDeviceNum *int64 `json:"GameNewDeviceNum,omitnil,omitempty" name:"GameNewDeviceNum"`

	// Created mini program count.
	MiniAppNum *int64 `json:"MiniAppNum,omitnil,omitempty" name:"MiniAppNum"`

	// Created mini game count.
	MngNum *int64 `json:"MngNum,omitnil,omitempty" name:"MngNum"`

	// Mini program new device count.
	NewDeviceNum *int64 `json:"NewDeviceNum,omitnil,omitempty" name:"NewDeviceNum"`

	// Released mini program count.
	OnlineMiniAppNum *int64 `json:"OnlineMiniAppNum,omitnil,omitempty" name:"OnlineMiniAppNum"`

	// Released mini game count.
	OnlineMngNum *int64 `json:"OnlineMngNum,omitnil,omitempty" name:"OnlineMngNum"`

	// Mini program active device count.
	VisitNum *int64 `json:"VisitNum,omitnil,omitempty" name:"VisitNum"`

	// Data refresh timestamp.
	FlushTime *string `json:"FlushTime,omitnil,omitempty" name:"FlushTime"`
}

type AccessAnalysisDetail struct {
	// Number of new devices.
	ActiveCount *int64 `json:"ActiveCount,omitnil,omitempty" name:"ActiveCount"`

	// Average visit duration per user.
	AvgDevice *string `json:"AvgDevice,omitnil,omitempty" name:"AvgDevice"`

	// Average visit duration per session.
	AvgOnce *string `json:"AvgOnce,omitnil,omitempty" name:"AvgOnce"`

	// Average opens per user.
	AvgOpenCount *string `json:"AvgOpenCount,omitnil,omitempty" name:"AvgOpenCount"`

	// Date.
	DataTime *string `json:"DataTime,omitnil,omitempty" name:"DataTime"`

	// Data refresh time.
	FlushTime *string `json:"FlushTime,omitnil,omitempty" name:"FlushTime"`

	// Number of active devices.
	NewCount *int64 `json:"NewCount,omitnil,omitempty" name:"NewCount"`

	// Number of opens.
	OpenCount *int64 `json:"OpenCount,omitnil,omitempty" name:"OpenCount"`

	// Number of shares.
	TotalShareNum *int64 `json:"TotalShareNum,omitnil,omitempty" name:"TotalShareNum"`

	// Cumulative users.
	TotalUserNum *int64 `json:"TotalUserNum,omitnil,omitempty" name:"TotalUserNum"`
}

type AccessAnalysisOverview struct {
	// Access analysis overview data. 
	// Note: This field may return null, indicating that no valid values can be obtained.
	BaseData *AccessAnalysisDetail `json:"BaseData,omitnil,omitempty" name:"BaseData"`

	// Not returned by this API.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Overview *Overview `json:"Overview,omitnil,omitempty" name:"Overview"`

	// Not returned by this API.
	// Note: This field may return null, indicating that no valid values can be obtained.
	PageData *AccessAnalysisDetail `json:"PageData,omitnil,omitempty" name:"PageData"`

	// Not returned by this API.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Payment *AccessAnalysisDetail `json:"Payment,omitnil,omitempty" name:"Payment"`
}

type AdTrendChart struct {
	// Estimated revenue.
	// Note: This field may return null, indicating that no valid values can be obtained.
	EstimatedEarnings []*AnalysisData `json:"EstimatedEarnings,omitnil,omitempty" name:"EstimatedEarnings"`

	// Number of requests.
	// Note: This field may return null, indicating that no valid values can be obtained.
	RequestsNumber []*AnalysisData `json:"RequestsNumber,omitnil,omitempty" name:"RequestsNumber"`

	// Number of impressions.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Impressions []*AnalysisData `json:"Impressions,omitnil,omitempty" name:"Impressions"`

	// eCPM (effective cost per mille).
	// Note: This field may return null, indicating that no valid values can be obtained.
	ECPM []*AnalysisData `json:"ECPM,omitnil,omitempty" name:"ECPM"`

	// Number of taps.
	// Note: This field may return null, indicating that no valid values can be obtained.
	ClicksNumber []*AnalysisData `json:"ClicksNumber,omitnil,omitempty" name:"ClicksNumber"`
}

// Predefined struct for user
type AddTeamMemberRequestParams struct {
	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// List of new team members.
	MemberList []*CreateTeamMemberInfoReq `json:"MemberList,omitnil,omitempty" name:"MemberList"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type AddTeamMemberRequest struct {
	*tchttp.BaseRequest
	
	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// List of new team members.
	MemberList []*CreateTeamMemberInfoReq `json:"MemberList,omitnil,omitempty" name:"MemberList"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *AddTeamMemberRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddTeamMemberRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamId")
	delete(f, "MemberList")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddTeamMemberRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddTeamMemberResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddTeamMemberResponse struct {
	*tchttp.BaseResponse
	Response *AddTeamMemberResponseParams `json:"Response"`
}

func (r *AddTeamMemberResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddTeamMemberResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AdvertDataOverview struct {
	// Estimated revenue.
	// Note: This field may return null, indicating that no valid values can be obtained.
	EstimatedEarnings *string `json:"EstimatedEarnings,omitnil,omitempty" name:"EstimatedEarnings"`

	// Number of requests.
	// Note: This field may return null, indicating that no valid values can be obtained.
	RequestsNumber *int64 `json:"RequestsNumber,omitnil,omitempty" name:"RequestsNumber"`

	// Number of impressions.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Impressions *int64 `json:"Impressions,omitnil,omitempty" name:"Impressions"`

	// Number of taps.
	// Note: This field may return null, indicating that no valid values can be obtained.
	ClicksNumber *int64 `json:"ClicksNumber,omitnil,omitempty" name:"ClicksNumber"`

	// eCPM (effective cost per mille).
	// Note: This field may return null, indicating that no valid values can be obtained.
	ECPM *string `json:"ECPM,omitnil,omitempty" name:"ECPM"`
}

type AdvertTrendChart struct {
	// <p>Number of ad clicks.</p>
	ClicksNumber []*AnalysisDataData `json:"ClicksNumber,omitnil,omitempty" name:"ClicksNumber"`

	// <p>Effective cost per mille (eCPM), which is the estimated earnings per 1,000 ad impressions.</p>
	ECPM []*AnalysisDataData `json:"ECPM,omitnil,omitempty" name:"ECPM"`

	// <p>Estimated earnings.</p>
	EstimatedEarnings []*AnalysisDataData `json:"EstimatedEarnings,omitnil,omitempty" name:"EstimatedEarnings"`

	// <p>Number of ad impressions.</p>
	Impressions []*AnalysisDataData `json:"Impressions,omitnil,omitempty" name:"Impressions"`

	// <p>Number of ad requests.</p>
	RequestsNumber []*AnalysisDataData `json:"RequestsNumber,omitnil,omitempty" name:"RequestsNumber"`
}

type AgeRatingItem struct {
	// <p>Age rating standard.</p><p>Valid values:</p><ul><li>apple: Apple</li><li>iarc: Android.</li></ul>
	StandardId *string `json:"StandardId,omitnil,omitempty" name:"StandardId"`

	// <p>Applicable age for age rating.</p>
	AgeRating *int64 `json:"AgeRating,omitnil,omitempty" name:"AgeRating"`

	// <p>Age rating label.</p>
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`
}

type AgeRatingItemReq struct {
	// <p>Age rating standard.</p><p>Valid values:</p><ul><li>apple: Apple</li><li>iarc: Android.</li></ul>
	StandardId *string `json:"StandardId,omitnil,omitempty" name:"StandardId"`

	// <p>Applicable age for age rating.</p>
	AgeRating *int64 `json:"AgeRating,omitnil,omitempty" name:"AgeRating"`
}

type AnalysisAdvertOverview struct {
	// Ad overview. 
	// Note: This field may return null, indicating that no valid values can be obtained.
	OverviewData *AdvertDataOverview `json:"OverviewData,omitnil,omitempty" name:"OverviewData"`
}

type AnalysisData struct {
	// <p>Data time.</p>
	DataTime *string `json:"DataTime,omitnil,omitempty" name:"DataTime"`

	// <p>Data value.</p>
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`
}

type AnalysisDataData struct {
	// <p>Date.</p><p>Format: YYYYMMDD.</p>
	DataTime *string `json:"DataTime,omitnil,omitempty" name:"DataTime"`

	// <p>Value of the metric on the specified date.</p>
	Number *string `json:"Number,omitnil,omitempty" name:"Number"`
}

type ApplicationConfigInfo struct {
	// Superapp configuration type. Valid values: 1 Non-production; 2 Production.
	ApplicationType *int64 `json:"ApplicationType,omitnil,omitempty" name:"ApplicationType"`

	// Superapp package name.
	AppKey *string `json:"AppKey,omitnil,omitempty" name:"AppKey"`

	// Superapp URL.
	AppURL *string `json:"AppURL,omitnil,omitempty" name:"AppURL"`

	// Superapp configuration ID.
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`
}

type ApplyPaymentOpenDetailRes struct {
	// <p>Approval status. Valid values: 0: In progress; 10: Approved; 20: Rejected.</p>
	ApprovalStatus *int64 `json:"ApprovalStatus,omitnil,omitempty" name:"ApprovalStatus"`

	// <p>Application time.</p><p>Unit: Milliseconds.</p>
	ApplyTime *int64 `json:"ApplyTime,omitnil,omitempty" name:"ApplyTime"`

	// <p>Approval time.</p><p>Unit: milliseconds.</p>
	ApprovalTime *int64 `json:"ApprovalTime,omitnil,omitempty" name:"ApprovalTime"`

	// <p>Approval note.</p>
	ApprovalNote *string `json:"ApprovalNote,omitnil,omitempty" name:"ApprovalNote"`

	// <p>Specifies whether to display the approval records. Valid values: 0: No; 1: Yes.</p>
	ApprovalShow *int64 `json:"ApprovalShow,omitnil,omitempty" name:"ApprovalShow"`

	// <p>Specifies whether the activation of mini program payment can be requested again. Valid values: 0: No; 1: Yes.</p>
	ApplyShow *int64 `json:"ApplyShow,omitnil,omitempty" name:"ApplyShow"`
}

type ApprovalItem struct {
	// Superapp ID.
	AppId *string `json:"AppId,omitnil,omitempty" name:"AppId"`

	// Approval result. Valid value: 2: Rejected; 3: Approved.
	ApprovalResult *int64 `json:"ApprovalResult,omitnil,omitempty" name:"ApprovalResult"`

	// Approval notes. It is required when the request is rejected.
	ApprovalNote *string `json:"ApprovalNote,omitnil,omitempty" name:"ApprovalNote"`
}

type ApprovalPaymentV2MerchantBindRes struct {
	// <p>API response result. A value of true indicates that the operation succeeded.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>The unique merchant binding ID of the mini program team, used for the superapp to unbind the merchant.</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`
}

// Predefined struct for user
type ApproveMNPPaymentEnableRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Approval number.</p>
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// <p>Approval status. Valid values: 10: Approved; 20: Rejected.</p>
	ApprovalType *int64 `json:"ApprovalType,omitnil,omitempty" name:"ApprovalType"`

	// <p>Approval note.</p>
	ApprovalNote *string `json:"ApprovalNote,omitnil,omitempty" name:"ApprovalNote"`
}

type ApproveMNPPaymentEnableRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Approval number.</p>
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// <p>Approval status. Valid values: 10: Approved; 20: Rejected.</p>
	ApprovalType *int64 `json:"ApprovalType,omitnil,omitempty" name:"ApprovalType"`

	// <p>Approval note.</p>
	ApprovalNote *string `json:"ApprovalNote,omitnil,omitempty" name:"ApprovalNote"`
}

func (r *ApproveMNPPaymentEnableRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ApproveMNPPaymentEnableRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "ApplicationId")
	delete(f, "ApprovalNo")
	delete(f, "ApprovalType")
	delete(f, "ApprovalNote")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ApproveMNPPaymentEnableRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ApproveMNPPaymentEnableResponseParams struct {
	// <p>Approval result.</p>
	Data *ApproveMNPPaymentOpenRes `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ApproveMNPPaymentEnableResponse struct {
	*tchttp.BaseResponse
	Response *ApproveMNPPaymentEnableResponseParams `json:"Response"`
}

func (r *ApproveMNPPaymentEnableResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ApproveMNPPaymentEnableResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ApproveMNPPaymentOpenRes struct {
	// <p>Execution result of the API operation. Valid values: true: Operation succeeded; false: Operation failed.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>The unique ID of the mini program payment activation. Used for the API where the superapp actively disables mini program payment.</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`
}

// Predefined struct for user
type ApprovePaymentMerchantBindingRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Approval number.</p>
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// <p>Approval status. Valid values: 10: Approved; 20: Rejected.</p>
	ApprovalType *uint64 `json:"ApprovalType,omitnil,omitempty" name:"ApprovalType"`

	// <p>Approval note.</p>
	ApprovalNote *string `json:"ApprovalNote,omitnil,omitempty" name:"ApprovalNote"`
}

type ApprovePaymentMerchantBindingRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Approval number.</p>
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// <p>Approval status. Valid values: 10: Approved; 20: Rejected.</p>
	ApprovalType *uint64 `json:"ApprovalType,omitnil,omitempty" name:"ApprovalType"`

	// <p>Approval note.</p>
	ApprovalNote *string `json:"ApprovalNote,omitnil,omitempty" name:"ApprovalNote"`
}

func (r *ApprovePaymentMerchantBindingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ApprovePaymentMerchantBindingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "ApplicationId")
	delete(f, "ApprovalNo")
	delete(f, "ApprovalType")
	delete(f, "ApprovalNote")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ApprovePaymentMerchantBindingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ApprovePaymentMerchantBindingResponseParams struct {
	// <p>Approval result.</p>
	Data *ApprovalPaymentV2MerchantBindRes `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ApprovePaymentMerchantBindingResponse struct {
	*tchttp.BaseResponse
	Response *ApprovePaymentMerchantBindingResponseParams `json:"Response"`
}

func (r *ApprovePaymentMerchantBindingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ApprovePaymentMerchantBindingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type BooleanInfo struct {
	// The Boolean response object.
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`
}

type CategoryInfo struct {
	// Category ID.
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// Category name.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// Subcategory information.
	SubItems []*CategoryItem `json:"SubItems,omitnil,omitempty" name:"SubItems"`
}

type CategoryItem struct {
	// Category ID.
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// Category name.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

// Predefined struct for user
type ChangePaymentBoundMerchantRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Merchant ID.</p>
	MerchantID *string `json:"MerchantID,omitnil,omitempty" name:"MerchantID"`

	// <p>Merchant name.</p>
	MerchantName *string `json:"MerchantName,omitnil,omitempty" name:"MerchantName"`
}

type ChangePaymentBoundMerchantRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Merchant ID.</p>
	MerchantID *string `json:"MerchantID,omitnil,omitempty" name:"MerchantID"`

	// <p>Merchant name.</p>
	MerchantName *string `json:"MerchantName,omitnil,omitempty" name:"MerchantName"`
}

func (r *ChangePaymentBoundMerchantRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ChangePaymentBoundMerchantRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "TeamId")
	delete(f, "MerchantID")
	delete(f, "MerchantName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ChangePaymentBoundMerchantRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ChangePaymentBoundMerchantResponseParams struct {
	// <p>Response parameters structure for changing the bound payment merchant. The returned approval number is required when calling the approval API.</p>
	Data *ChangePaymentV2BindMerchantRes `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ChangePaymentBoundMerchantResponse struct {
	*tchttp.BaseResponse
	Response *ChangePaymentBoundMerchantResponseParams `json:"Response"`
}

func (r *ChangePaymentBoundMerchantResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ChangePaymentBoundMerchantResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ChangePaymentV2BindMerchantRes struct {
	// <p>API response result. Valid values: true: Operation succeeded; false: Operation failed.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>Approval number. Used for the API where the superapp approves the merchant binding of a mini program team.</p>
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`
}

// Predefined struct for user
type ConfigureMNGPreviewRequestParams struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Action type. Valid values: 1: Set; 2: Cancel.</p>
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>Mini game version ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Preview path.</p>
	PreviewEntrancePath *string `json:"PreviewEntrancePath,omitnil,omitempty" name:"PreviewEntrancePath"`
}

type ConfigureMNGPreviewRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Action type. Valid values: 1: Set; 2: Cancel.</p>
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>Mini game version ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Preview path.</p>
	PreviewEntrancePath *string `json:"PreviewEntrancePath,omitnil,omitempty" name:"PreviewEntrancePath"`
}

func (r *ConfigureMNGPreviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ConfigureMNGPreviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "ActionType")
	delete(f, "MNPVersionId")
	delete(f, "PlatformId")
	delete(f, "PreviewEntrancePath")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ConfigureMNGPreviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ConfigureMNGPreviewResponseParams struct {
	// <p>Response data.</p>
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ConfigureMNGPreviewResponse struct {
	*tchttp.BaseResponse
	Response *ConfigureMNGPreviewResponseParams `json:"Response"`
}

func (r *ConfigureMNGPreviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ConfigureMNGPreviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ConfigureMNPPreviewRequestParams struct {
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Action type. Valid values: 1: Set; 2: Cancel.
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// Mini program version ID.
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Preview path.
	PreivewEntrancePath *string `json:"PreivewEntrancePath,omitnil,omitempty" name:"PreivewEntrancePath"`
}

type ConfigureMNPPreviewRequest struct {
	*tchttp.BaseRequest
	
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Action type. Valid values: 1: Set; 2: Cancel.
	ActionType *int64 `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// Mini program version ID.
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Preview path.
	PreivewEntrancePath *string `json:"PreivewEntrancePath,omitnil,omitempty" name:"PreivewEntrancePath"`
}

func (r *ConfigureMNPPreviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ConfigureMNPPreviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "ActionType")
	delete(f, "MNPVersionId")
	delete(f, "PlatformId")
	delete(f, "PreivewEntrancePath")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ConfigureMNPPreviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ConfigureMNPPreviewResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ConfigureMNPPreviewResponse struct {
	*tchttp.BaseResponse
	Response *ConfigureMNPPreviewResponseParams `json:"Response"`
}

func (r *ConfigureMNPPreviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ConfigureMNPPreviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateApplicationConfigRequestParams struct {
	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp type. Valid values: 1: Test; 2: Production.
	ApplicationType *int64 `json:"ApplicationType,omitnil,omitempty" name:"ApplicationType"`

	// Superapp operating system type. Valid values: 2: Android; 3: iOS.
	ApplicationPlatformType *int64 `json:"ApplicationPlatformType,omitnil,omitempty" name:"ApplicationPlatformType"`

	// Package name. Corresponds to the package name on Android and the bundle ID on iOS.
	AppKey *string `json:"AppKey,omitnil,omitempty" name:"AppKey"`

	// Superapp URL.
	AppURL *string `json:"AppURL,omitnil,omitempty" name:"AppURL"`
}

type CreateApplicationConfigRequest struct {
	*tchttp.BaseRequest
	
	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp type. Valid values: 1: Test; 2: Production.
	ApplicationType *int64 `json:"ApplicationType,omitnil,omitempty" name:"ApplicationType"`

	// Superapp operating system type. Valid values: 2: Android; 3: iOS.
	ApplicationPlatformType *int64 `json:"ApplicationPlatformType,omitnil,omitempty" name:"ApplicationPlatformType"`

	// Package name. Corresponds to the package name on Android and the bundle ID on iOS.
	AppKey *string `json:"AppKey,omitnil,omitempty" name:"AppKey"`

	// Superapp URL.
	AppURL *string `json:"AppURL,omitnil,omitempty" name:"AppURL"`
}

func (r *CreateApplicationConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateApplicationConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApplicationId")
	delete(f, "PlatformId")
	delete(f, "ApplicationType")
	delete(f, "ApplicationPlatformType")
	delete(f, "AppKey")
	delete(f, "AppURL")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateApplicationConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateApplicationConfigResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateApplicationConfigResponse struct {
	*tchttp.BaseResponse
	Response *CreateApplicationConfigResponseParams `json:"Response"`
}

func (r *CreateApplicationConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateApplicationConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateApplicationRequestParams struct {
	// Superapp name.
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// Superapp logo URL.
	Logo *string `json:"Logo,omitnil,omitempty" name:"Logo"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Superapp introduction.
	Intro *string `json:"Intro,omitnil,omitempty" name:"Intro"`

	// Superapp type. Valid values: 1: Test; 2: Production.
	//
	// Deprecated: ApplicationType is deprecated.
	ApplicationType *int64 `json:"ApplicationType,omitnil,omitempty" name:"ApplicationType"`

	// Android app package name.
	//
	// Deprecated: AndroidAppKey is deprecated.
	AndroidAppKey *string `json:"AndroidAppKey,omitnil,omitempty" name:"AndroidAppKey"`

	// iOS app bundle ID.
	//
	// Deprecated: IosAppKey is deprecated.
	IosAppKey *string `json:"IosAppKey,omitnil,omitempty" name:"IosAppKey"`

	// Remarks.
	//
	// Deprecated: Remark is deprecated.
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// Scheme.
	Scheme *string `json:"Scheme,omitnil,omitempty" name:"Scheme"`
}

type CreateApplicationRequest struct {
	*tchttp.BaseRequest
	
	// Superapp name.
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// Superapp logo URL.
	Logo *string `json:"Logo,omitnil,omitempty" name:"Logo"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Superapp introduction.
	Intro *string `json:"Intro,omitnil,omitempty" name:"Intro"`

	// Superapp type. Valid values: 1: Test; 2: Production.
	ApplicationType *int64 `json:"ApplicationType,omitnil,omitempty" name:"ApplicationType"`

	// Android app package name.
	AndroidAppKey *string `json:"AndroidAppKey,omitnil,omitempty" name:"AndroidAppKey"`

	// iOS app bundle ID.
	IosAppKey *string `json:"IosAppKey,omitnil,omitempty" name:"IosAppKey"`

	// Remarks.
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// Scheme.
	Scheme *string `json:"Scheme,omitnil,omitempty" name:"Scheme"`
}

func (r *CreateApplicationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateApplicationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApplicationName")
	delete(f, "Logo")
	delete(f, "PlatformId")
	delete(f, "TeamId")
	delete(f, "Intro")
	delete(f, "ApplicationType")
	delete(f, "AndroidAppKey")
	delete(f, "IosAppKey")
	delete(f, "Remark")
	delete(f, "Scheme")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateApplicationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateApplicationResponseParams struct {
	// Response data.
	Data *ResourceIdStringInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateApplicationResponse struct {
	*tchttp.BaseResponse
	Response *CreateApplicationResponseParams `json:"Response"`
}

func (r *CreateApplicationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateApplicationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateApplicationSensitiveAPIReq struct {
	// <p>API name.</p>
	APIName *string `json:"APIName,omitnil,omitempty" name:"APIName"`

	// <p>API description.</p>
	APIDesc *string `json:"APIDesc,omitnil,omitempty" name:"APIDesc"`

	// <p>API type. Valid values: 1: System; 2: Custom.</p>
	APIType *int64 `json:"APIType,omitnil,omitempty" name:"APIType"`

	// <p>Applicable scope: Valid values: 0: Mini program; 1: Mini game; 100: Both.</p>
	UseScope *uint64 `json:"UseScope,omitnil,omitempty" name:"UseScope"`
}

// Predefined struct for user
type CreateApplicationSensitiveAPIRequestParams struct {
	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// List of newly-added APIs.
	APIList []*CreateApplicationSensitiveAPIReq `json:"APIList,omitnil,omitempty" name:"APIList"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type CreateApplicationSensitiveAPIRequest struct {
	*tchttp.BaseRequest
	
	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// List of newly-added APIs.
	APIList []*CreateApplicationSensitiveAPIReq `json:"APIList,omitnil,omitempty" name:"APIList"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *CreateApplicationSensitiveAPIRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateApplicationSensitiveAPIRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApplicationId")
	delete(f, "APIList")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateApplicationSensitiveAPIRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateApplicationSensitiveAPIResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateApplicationSensitiveAPIResponse struct {
	*tchttp.BaseResponse
	Response *CreateApplicationSensitiveAPIResponseParams `json:"Response"`
}

func (r *CreateApplicationSensitiveAPIResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateApplicationSensitiveAPIResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateDomainParam struct {
	// Array of domain URLs.
	DomainUrlList []*string `json:"DomainUrlList,omitnil,omitempty" name:"DomainUrlList"`

	// Domain type. Valid values: 1: Request domain; 2: Business domain; 3: Socket domain; 4: File upload; 5: File download. 
	DomainType *int64 `json:"DomainType,omitnil,omitempty" name:"DomainType"`
}

// Predefined struct for user
type CreateGlobalDomainACLRequestParams struct {
	// Domain list.
	DomainUrlList []*string `json:"DomainUrlList,omitnil,omitempty" name:"DomainUrlList"`

	// Domain type. Valid value: 1: Allowed; 2: Blocked.
	DomainType *int64 `json:"DomainType,omitnil,omitempty" name:"DomainType"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type CreateGlobalDomainACLRequest struct {
	*tchttp.BaseRequest
	
	// Domain list.
	DomainUrlList []*string `json:"DomainUrlList,omitnil,omitempty" name:"DomainUrlList"`

	// Domain type. Valid value: 1: Allowed; 2: Blocked.
	DomainType *int64 `json:"DomainType,omitnil,omitempty" name:"DomainType"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *CreateGlobalDomainACLRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlobalDomainACLRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainUrlList")
	delete(f, "DomainType")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateGlobalDomainACLRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGlobalDomainACLResponseParams struct {
	// Response data.
	Data *CreateGlobalDomainResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateGlobalDomainACLResponse struct {
	*tchttp.BaseResponse
	Response *CreateGlobalDomainACLResponseParams `json:"Response"`
}

func (r *CreateGlobalDomainACLResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGlobalDomainACLResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateGlobalDomainResp struct {
	// Operation result. 
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// Duplicate domains.
	RepeatUrls []*string `json:"RepeatUrls,omitnil,omitempty" name:"RepeatUrls"`

	// Domains that already exist in the allowlist.
	ExistsWhiteUrls []*string `json:"ExistsWhiteUrls,omitnil,omitempty" name:"ExistsWhiteUrls"`

	// Domains that already exist in the blocklist. 
	ExistsBlackUrls []*string `json:"ExistsBlackUrls,omitnil,omitempty" name:"ExistsBlackUrls"`
}

// Predefined struct for user
type CreateMNGAppSecretRequestParams struct {
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type CreateMNGAppSecretRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *CreateMNGAppSecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNGAppSecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMNGAppSecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type CreateMNGAppSecretResp struct {
	// <p>Mini game secret key.</p>
	SecretKey *string `json:"SecretKey,omitnil,omitempty" name:"SecretKey"`
}

// Predefined struct for user
type CreateMNGAppSecretResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *CreateMNGAppSecretResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMNGAppSecretResponse struct {
	*tchttp.BaseResponse
	Response *CreateMNGAppSecretResponseParams `json:"Response"`
}

func (r *CreateMNGAppSecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNGAppSecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNGApprovalRequestParams struct {
	// <p>Mini game version ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>submit: Submit an approval request; cancel: Cancel the approval request.</p>
	ApplyAction *string `json:"ApplyAction,omitnil,omitempty" name:"ApplyAction"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type CreateMNGApprovalRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini game version ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>submit: Submit an approval request; cancel: Cancel the approval request.</p>
	ApplyAction *string `json:"ApplyAction,omitnil,omitempty" name:"ApplyAction"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *CreateMNGApprovalRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNGApprovalRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPVersionId")
	delete(f, "ApplyAction")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMNGApprovalRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type CreateMNGApprovalResp struct {
	// <p>Boolean response object.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>Approval number.</p>
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`
}

// Predefined struct for user
type CreateMNGApprovalResponseParams struct {
	// <p>Response data.</p>
	Data *CreateMNGApprovalResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMNGApprovalResponse struct {
	*tchttp.BaseResponse
	Response *CreateMNGApprovalResponseParams `json:"Response"`
}

func (r *CreateMNGApprovalResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNGApprovalResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNGDomainACLRequestParams struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Domain list.</p>
	Domain []*CreateDomainParam `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type CreateMNGDomainACLRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Domain list.</p>
	Domain []*CreateDomainParam `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *CreateMNGDomainACLRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNGDomainACLRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "Domain")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMNGDomainACLRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNGDomainACLResponseParams struct {
	// <p>Response data.</p>
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMNGDomainACLResponse struct {
	*tchttp.BaseResponse
	Response *CreateMNGDomainACLResponseParams `json:"Response"`
}

func (r *CreateMNGDomainACLResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNGDomainACLResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNGRequestParams struct {
	// <p>Mini game category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Mini game name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini game icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini game introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Mini game description.</p>
	MNPDesc *string `json:"MNPDesc,omitnil,omitempty" name:"MNPDesc"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Mini game name and introduction in multiple languages.</p>
	I18nList []*MNPI18NSyncDto `json:"I18nList,omitnil,omitempty" name:"I18nList"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItemReq `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`
}

type CreateMNGRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini game category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Mini game name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini game icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini game introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Mini game description.</p>
	MNPDesc *string `json:"MNPDesc,omitnil,omitempty" name:"MNPDesc"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Mini game name and introduction in multiple languages.</p>
	I18nList []*MNPI18NSyncDto `json:"I18nList,omitnil,omitempty" name:"I18nList"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItemReq `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`
}

func (r *CreateMNGRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNGRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPType")
	delete(f, "MNPName")
	delete(f, "MNPIcon")
	delete(f, "MNPIntro")
	delete(f, "MNPDesc")
	delete(f, "PlatformId")
	delete(f, "TeamId")
	delete(f, "I18nList")
	delete(f, "AgeRatings")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMNGRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNGResponseParams struct {
	// <p>The returned mini game appid.</p>
	Data *ResourceIdStringInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMNGResponse struct {
	*tchttp.BaseResponse
	Response *CreateMNGResponseParams `json:"Response"`
}

func (r *CreateMNGResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNGResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNGSensitiveAPIPermissionApprovalRequestParams struct {
	// <p>API ID.</p>
	APIId *string `json:"APIId,omitnil,omitempty" name:"APIId"`

	// <p>Reason for request.</p>
	ApplyReason *string `json:"ApplyReason,omitnil,omitempty" name:"ApplyReason"`

	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type CreateMNGSensitiveAPIPermissionApprovalRequest struct {
	*tchttp.BaseRequest
	
	// <p>API ID.</p>
	APIId *string `json:"APIId,omitnil,omitempty" name:"APIId"`

	// <p>Reason for request.</p>
	ApplyReason *string `json:"ApplyReason,omitnil,omitempty" name:"ApplyReason"`

	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *CreateMNGSensitiveAPIPermissionApprovalRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNGSensitiveAPIPermissionApprovalRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "APIId")
	delete(f, "ApplyReason")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMNGSensitiveAPIPermissionApprovalRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNGSensitiveAPIPermissionApprovalResponseParams struct {
	// <p>Response data.</p>
	Data *ResourceIdStringInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMNGSensitiveAPIPermissionApprovalResponse struct {
	*tchttp.BaseResponse
	Response *CreateMNGSensitiveAPIPermissionApprovalResponseParams `json:"Response"`
}

func (r *CreateMNGSensitiveAPIPermissionApprovalResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNGSensitiveAPIPermissionApprovalResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNGSubscribeMessageTemplateRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Subscription message template ID.</p>
	TemplateLibraryId *string `json:"TemplateLibraryId,omitnil,omitempty" name:"TemplateLibraryId"`

	// <p>Subscription message template keywords.</p>
	Keywords []*string `json:"Keywords,omitnil,omitempty" name:"Keywords"`

	// <p>Subscription message template scenario description.</p>
	ScenarioDescription *string `json:"ScenarioDescription,omitnil,omitempty" name:"ScenarioDescription"`
}

type CreateMNGSubscribeMessageTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Subscription message template ID.</p>
	TemplateLibraryId *string `json:"TemplateLibraryId,omitnil,omitempty" name:"TemplateLibraryId"`

	// <p>Subscription message template keywords.</p>
	Keywords []*string `json:"Keywords,omitnil,omitempty" name:"Keywords"`

	// <p>Subscription message template scenario description.</p>
	ScenarioDescription *string `json:"ScenarioDescription,omitnil,omitempty" name:"ScenarioDescription"`
}

func (r *CreateMNGSubscribeMessageTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNGSubscribeMessageTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "MNPId")
	delete(f, "TemplateLibraryId")
	delete(f, "Keywords")
	delete(f, "ScenarioDescription")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMNGSubscribeMessageTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNGSubscribeMessageTemplateResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMNGSubscribeMessageTemplateResponse struct {
	*tchttp.BaseResponse
	Response *CreateMNGSubscribeMessageTemplateResponseParams `json:"Response"`
}

func (r *CreateMNGSubscribeMessageTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNGSubscribeMessageTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNGVersionRequestParams struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Version number.</p>
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`

	// <p>URL of the mini game file exported from the IDE and uploaded to the file server.<p>
	FileUrl *string `json:"FileUrl,omitnil,omitempty" name:"FileUrl"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Version description.</p>
	MNPVersionIntro *string `json:"MNPVersionIntro,omitnil,omitempty" name:"MNPVersionIntro"`

	// <p>Version type. Valid values: 1: Debug version; 2: Development version.</p> Default value: 2.</p>
	VersionType *int64 `json:"VersionType,omitnil,omitempty" name:"VersionType"`

	// <p>Compilation conditions.</p>
	CompileCondition *string `json:"CompileCondition,omitnil,omitempty" name:"CompileCondition"`

	// <p>Compilation configuration.</p>
	CompileConfig *string `json:"CompileConfig,omitnil,omitempty" name:"CompileConfig"`

	// <p>CICD ID</p>
	PipelineId *string `json:"PipelineId,omitnil,omitempty" name:"PipelineId"`

	// <p>Internal file URL.</p>
	FileInnerUrl *string `json:"FileInnerUrl,omitnil,omitempty" name:"FileInnerUrl"`
}

type CreateMNGVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Version number.</p>
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`

	// <p>URL of the mini game file exported from the IDE and uploaded to the file server.<p>
	FileUrl *string `json:"FileUrl,omitnil,omitempty" name:"FileUrl"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Version description.</p>
	MNPVersionIntro *string `json:"MNPVersionIntro,omitnil,omitempty" name:"MNPVersionIntro"`

	// <p>Version type. Valid values: 1: Debug version; 2: Development version.</p> Default value: 2.</p>
	VersionType *int64 `json:"VersionType,omitnil,omitempty" name:"VersionType"`

	// <p>Compilation conditions.</p>
	CompileCondition *string `json:"CompileCondition,omitnil,omitempty" name:"CompileCondition"`

	// <p>Compilation configuration.</p>
	CompileConfig *string `json:"CompileConfig,omitnil,omitempty" name:"CompileConfig"`

	// <p>CICD ID</p>
	PipelineId *string `json:"PipelineId,omitnil,omitempty" name:"PipelineId"`

	// <p>Internal file URL.</p>
	FileInnerUrl *string `json:"FileInnerUrl,omitnil,omitempty" name:"FileInnerUrl"`
}

func (r *CreateMNGVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNGVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "MNPVersion")
	delete(f, "FileUrl")
	delete(f, "PlatformId")
	delete(f, "MNPVersionIntro")
	delete(f, "VersionType")
	delete(f, "CompileCondition")
	delete(f, "CompileConfig")
	delete(f, "PipelineId")
	delete(f, "FileInnerUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMNGVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type CreateMNGVersionResp struct {
	// <p>Mini game version compilation task ID.</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

// Predefined struct for user
type CreateMNGVersionResponseParams struct {
	// <p>Response data.</p>
	Data *CreateMNGVersionResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMNGVersionResponse struct {
	*tchttp.BaseResponse
	Response *CreateMNGVersionResponseParams `json:"Response"`
}

func (r *CreateMNGVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNGVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNPAppSecretRequestParams struct {
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type CreateMNPAppSecretRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *CreateMNPAppSecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNPAppSecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMNPAppSecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type CreateMNPAppSecretResp struct {
	// <p>Mini program secret key.</p>
	SecretKey *string `json:"SecretKey,omitnil,omitempty" name:"SecretKey"`
}

// Predefined struct for user
type CreateMNPAppSecretResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *CreateMNPAppSecretResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMNPAppSecretResponse struct {
	*tchttp.BaseResponse
	Response *CreateMNPAppSecretResponseParams `json:"Response"`
}

func (r *CreateMNPAppSecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNPAppSecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNPApprovalRequestParams struct {
	// Mini program version ID.
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// submit: Submit an approval request; cancel: Cancel the approval request.
	ApplyAction *string `json:"ApplyAction,omitnil,omitempty" name:"ApplyAction"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type CreateMNPApprovalRequest struct {
	*tchttp.BaseRequest
	
	// Mini program version ID.
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// submit: Submit an approval request; cancel: Cancel the approval request.
	ApplyAction *string `json:"ApplyAction,omitnil,omitempty" name:"ApplyAction"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *CreateMNPApprovalRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNPApprovalRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPVersionId")
	delete(f, "ApplyAction")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMNPApprovalRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type CreateMNPApprovalResp struct {
	// The Boolean response object.
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// Approval nunmber.
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`
}

// Predefined struct for user
type CreateMNPApprovalResponseParams struct {
	// Response data.
	Data *CreateMNPApprovalResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMNPApprovalResponse struct {
	*tchttp.BaseResponse
	Response *CreateMNPApprovalResponseParams `json:"Response"`
}

func (r *CreateMNPApprovalResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNPApprovalResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNPDomainACLRequestParams struct {
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// List of domains.
	Domain []*CreateDomainParam `json:"Domain,omitnil,omitempty" name:"Domain"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type CreateMNPDomainACLRequest struct {
	*tchttp.BaseRequest
	
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// List of domains.
	Domain []*CreateDomainParam `json:"Domain,omitnil,omitempty" name:"Domain"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *CreateMNPDomainACLRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNPDomainACLRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "Domain")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMNPDomainACLRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNPDomainACLResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMNPDomainACLResponse struct {
	*tchttp.BaseResponse
	Response *CreateMNPDomainACLResponseParams `json:"Response"`
}

func (r *CreateMNPDomainACLResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNPDomainACLResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNPRequestParams struct {
	// <p>Mini program category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Mini program name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini program icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini program introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Mini program description.</p>
	MNPDesc *string `json:"MNPDesc,omitnil,omitempty" name:"MNPDesc"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Mini program name and introduction in multiple languages.</p>
	I18nList []*MNPI18NSyncDto `json:"I18nList,omitnil,omitempty" name:"I18nList"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItemReq `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`
}

type CreateMNPRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini program category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Mini program name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini program icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini program introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Mini program description.</p>
	MNPDesc *string `json:"MNPDesc,omitnil,omitempty" name:"MNPDesc"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Mini program name and introduction in multiple languages.</p>
	I18nList []*MNPI18NSyncDto `json:"I18nList,omitnil,omitempty" name:"I18nList"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItemReq `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`
}

func (r *CreateMNPRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNPRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPType")
	delete(f, "MNPName")
	delete(f, "MNPIcon")
	delete(f, "MNPIntro")
	delete(f, "MNPDesc")
	delete(f, "PlatformId")
	delete(f, "TeamId")
	delete(f, "I18nList")
	delete(f, "AgeRatings")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMNPRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNPResponseParams struct {
	// <p>Returned mini program ID.</p>
	Data *ResourceIdStringInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMNPResponse struct {
	*tchttp.BaseResponse
	Response *CreateMNPResponseParams `json:"Response"`
}

func (r *CreateMNPResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNPResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNPSecretKeyRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program or mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>CICD ID</p>
	PipelineId *string `json:"PipelineId,omitnil,omitempty" name:"PipelineId"`
}

type CreateMNPSecretKeyRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program or mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>CICD ID</p>
	PipelineId *string `json:"PipelineId,omitnil,omitempty" name:"PipelineId"`
}

func (r *CreateMNPSecretKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNPSecretKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "MNPId")
	delete(f, "PipelineId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMNPSecretKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type CreateMNPSecretKeyResp struct {
	// <p>Key ID.</p>
	KeyId *string `json:"KeyId,omitnil,omitempty" name:"KeyId"`

	// <p>Secret key.</p>
	SecretKey *string `json:"SecretKey,omitnil,omitempty" name:"SecretKey"`
}

// Predefined struct for user
type CreateMNPSecretKeyResponseParams struct {
	// <p>Response data.</p>
	Data *CreateMNPSecretKeyResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMNPSecretKeyResponse struct {
	*tchttp.BaseResponse
	Response *CreateMNPSecretKeyResponseParams `json:"Response"`
}

func (r *CreateMNPSecretKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNPSecretKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNPSensitiveAPIPermissionApprovalRequestParams struct {
	// API ID.
	APIId *string `json:"APIId,omitnil,omitempty" name:"APIId"`

	// Reason for request.
	ApplyReason *string `json:"ApplyReason,omitnil,omitempty" name:"ApplyReason"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type CreateMNPSensitiveAPIPermissionApprovalRequest struct {
	*tchttp.BaseRequest
	
	// API ID.
	APIId *string `json:"APIId,omitnil,omitempty" name:"APIId"`

	// Reason for request.
	ApplyReason *string `json:"ApplyReason,omitnil,omitempty" name:"ApplyReason"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *CreateMNPSensitiveAPIPermissionApprovalRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNPSensitiveAPIPermissionApprovalRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "APIId")
	delete(f, "ApplyReason")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMNPSensitiveAPIPermissionApprovalRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNPSensitiveAPIPermissionApprovalResponseParams struct {
	// Response data.
	Data *ResourceIdStringInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMNPSensitiveAPIPermissionApprovalResponse struct {
	*tchttp.BaseResponse
	Response *CreateMNPSensitiveAPIPermissionApprovalResponseParams `json:"Response"`
}

func (r *CreateMNPSensitiveAPIPermissionApprovalResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNPSensitiveAPIPermissionApprovalResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNPSubscribeMessageTemplateRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Subscription message template library ID.</p>
	TemplateLibraryId *string `json:"TemplateLibraryId,omitnil,omitempty" name:"TemplateLibraryId"`

	// <p>Subscription message template keyword.</p>
	Keywords []*string `json:"Keywords,omitnil,omitempty" name:"Keywords"`

	// <p>Subscription message template scenario description.</p>
	ScenarioDescription *string `json:"ScenarioDescription,omitnil,omitempty" name:"ScenarioDescription"`
}

type CreateMNPSubscribeMessageTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Subscription message template library ID.</p>
	TemplateLibraryId *string `json:"TemplateLibraryId,omitnil,omitempty" name:"TemplateLibraryId"`

	// <p>Subscription message template keyword.</p>
	Keywords []*string `json:"Keywords,omitnil,omitempty" name:"Keywords"`

	// <p>Subscription message template scenario description.</p>
	ScenarioDescription *string `json:"ScenarioDescription,omitnil,omitempty" name:"ScenarioDescription"`
}

func (r *CreateMNPSubscribeMessageTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNPSubscribeMessageTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "MNPId")
	delete(f, "TemplateLibraryId")
	delete(f, "Keywords")
	delete(f, "ScenarioDescription")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMNPSubscribeMessageTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNPSubscribeMessageTemplateResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMNPSubscribeMessageTemplateResponse struct {
	*tchttp.BaseResponse
	Response *CreateMNPSubscribeMessageTemplateResponseParams `json:"Response"`
}

func (r *CreateMNPSubscribeMessageTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNPSubscribeMessageTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateMNPVersionRequestParams struct {
	// <p>Mini-program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Version number.</p>
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`

	// <p>URL of the mini program file exported from the IDE and uploaded to the file server.<p>
	FileUrl *string `json:"FileUrl,omitnil,omitempty" name:"FileUrl"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Version description.</p>
	MNPVersionIntro *string `json:"MNPVersionIntro,omitnil,omitempty" name:"MNPVersionIntro"`

	// <p>Version type. Valid values: 1: Debug version; 2: Development version. Default value: 2.</p>
	VersionType *int64 `json:"VersionType,omitnil,omitempty" name:"VersionType"`

	// <p>Compilation conditions.</p>
	CompileCondition *string `json:"CompileCondition,omitnil,omitempty" name:"CompileCondition"`

	// <p>Compilation configuration.</p>
	CompileConfig *string `json:"CompileConfig,omitnil,omitempty" name:"CompileConfig"`

	// <p>CICD ID</p>
	PipelineId *string `json:"PipelineId,omitnil,omitempty" name:"PipelineId"`

	// <p>Internal file URL.</p>
	FileInnerUrl *string `json:"FileInnerUrl,omitnil,omitempty" name:"FileInnerUrl"`
}

type CreateMNPVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini-program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Version number.</p>
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`

	// <p>URL of the mini program file exported from the IDE and uploaded to the file server.<p>
	FileUrl *string `json:"FileUrl,omitnil,omitempty" name:"FileUrl"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Version description.</p>
	MNPVersionIntro *string `json:"MNPVersionIntro,omitnil,omitempty" name:"MNPVersionIntro"`

	// <p>Version type. Valid values: 1: Debug version; 2: Development version. Default value: 2.</p>
	VersionType *int64 `json:"VersionType,omitnil,omitempty" name:"VersionType"`

	// <p>Compilation conditions.</p>
	CompileCondition *string `json:"CompileCondition,omitnil,omitempty" name:"CompileCondition"`

	// <p>Compilation configuration.</p>
	CompileConfig *string `json:"CompileConfig,omitnil,omitempty" name:"CompileConfig"`

	// <p>CICD ID</p>
	PipelineId *string `json:"PipelineId,omitnil,omitempty" name:"PipelineId"`

	// <p>Internal file URL.</p>
	FileInnerUrl *string `json:"FileInnerUrl,omitnil,omitempty" name:"FileInnerUrl"`
}

func (r *CreateMNPVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNPVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "MNPVersion")
	delete(f, "FileUrl")
	delete(f, "PlatformId")
	delete(f, "MNPVersionIntro")
	delete(f, "VersionType")
	delete(f, "CompileCondition")
	delete(f, "CompileConfig")
	delete(f, "PipelineId")
	delete(f, "FileInnerUrl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateMNPVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type CreateMNPVersionResp struct {
	// Mini program version compilation task ID.
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

// Predefined struct for user
type CreateMNPVersionResponseParams struct {
	// <p>Response data.</p>
	Data *CreateMNPVersionResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateMNPVersionResponse struct {
	*tchttp.BaseResponse
	Response *CreateMNPVersionResponseParams `json:"Response"`
}

func (r *CreateMNPVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateMNPVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePresetKeyRequestParams struct {
	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type CreatePresetKeyRequest struct {
	*tchttp.BaseRequest
	
	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *CreatePresetKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePresetKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreatePresetKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreatePresetKeyResponseParams struct {
	// Response data.
	Data *PresetResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreatePresetKeyResponse struct {
	*tchttp.BaseResponse
	Response *CreatePresetKeyResponseParams `json:"Response"`
}

func (r *CreatePresetKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreatePresetKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateTeamMemberInfoReq struct {
	// User ID.
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// User role ID.
	UserRoleId *int64 `json:"UserRoleId,omitnil,omitempty" name:"UserRoleId"`
}

// Predefined struct for user
type CreateTeamRequestParams struct {
	// <p>Team name.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// <p>Administrator name.</p>
	AdminUserId *string `json:"AdminUserId,omitnil,omitempty" name:"AdminUserId"`

	// <p>Team role type. Valid values: 1: Mini program; 2: Superapp (only one type is currently supported).</p>
	TeamRoleTypeList []*int64 `json:"TeamRoleTypeList,omitnil,omitempty" name:"TeamRoleTypeList"`

	// <p>Remarks.</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>Platform ID, required for API call.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Associated team ID.</p>
	RelatedTeamId *string `json:"RelatedTeamId,omitnil,omitempty" name:"RelatedTeamId"`

	// <p>Team expiration time as a Unix timestamp in seconds. 0 indicates no expiration. This parameter takes effect only when creating a mini program team.</p>
	ExpiryTime *int64 `json:"ExpiryTime,omitnil,omitempty" name:"ExpiryTime"`

	// <p>Administrator user IDs.</p>
	AdminUserIds []*string `json:"AdminUserIds,omitnil,omitempty" name:"AdminUserIds"`
}

type CreateTeamRequest struct {
	*tchttp.BaseRequest
	
	// <p>Team name.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// <p>Administrator name.</p>
	AdminUserId *string `json:"AdminUserId,omitnil,omitempty" name:"AdminUserId"`

	// <p>Team role type. Valid values: 1: Mini program; 2: Superapp (only one type is currently supported).</p>
	TeamRoleTypeList []*int64 `json:"TeamRoleTypeList,omitnil,omitempty" name:"TeamRoleTypeList"`

	// <p>Remarks.</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>Platform ID, required for API call.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Associated team ID.</p>
	RelatedTeamId *string `json:"RelatedTeamId,omitnil,omitempty" name:"RelatedTeamId"`

	// <p>Team expiration time as a Unix timestamp in seconds. 0 indicates no expiration. This parameter takes effect only when creating a mini program team.</p>
	ExpiryTime *int64 `json:"ExpiryTime,omitnil,omitempty" name:"ExpiryTime"`

	// <p>Administrator user IDs.</p>
	AdminUserIds []*string `json:"AdminUserIds,omitnil,omitempty" name:"AdminUserIds"`
}

func (r *CreateTeamRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTeamRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamName")
	delete(f, "AdminUserId")
	delete(f, "TeamRoleTypeList")
	delete(f, "Remark")
	delete(f, "PlatformId")
	delete(f, "RelatedTeamId")
	delete(f, "ExpiryTime")
	delete(f, "AdminUserIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateTeamRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateTeamResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateTeamResponse struct {
	*tchttp.BaseResponse
	Response *CreateTeamResponseParams `json:"Response"`
}

func (r *CreateTeamResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateTeamResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateUserRequestParams struct {
	// User account.
	UserAccount *string `json:"UserAccount,omitnil,omitempty" name:"UserAccount"`

	// User name.
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// User account type. Valid values: 2: Platform admin; 3: Regular member. If left empty, all types are returned. 
	AccountType *int64 `json:"AccountType,omitnil,omitempty" name:"AccountType"`

	// Account password. Use CreatePresetKey to get the public key to encrypt the password.
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// Call CreatePresetKey to get the keyID from RequestId.
	KeyId *string `json:"KeyId,omitnil,omitempty" name:"KeyId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type CreateUserRequest struct {
	*tchttp.BaseRequest
	
	// User account.
	UserAccount *string `json:"UserAccount,omitnil,omitempty" name:"UserAccount"`

	// User name.
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// User account type. Valid values: 2: Platform admin; 3: Regular member. If left empty, all types are returned. 
	AccountType *int64 `json:"AccountType,omitnil,omitempty" name:"AccountType"`

	// Account password. Use CreatePresetKey to get the public key to encrypt the password.
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// Call CreatePresetKey to get the keyID from RequestId.
	KeyId *string `json:"KeyId,omitnil,omitempty" name:"KeyId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *CreateUserRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateUserRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "UserAccount")
	delete(f, "UserName")
	delete(f, "AccountType")
	delete(f, "Password")
	delete(f, "KeyId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateUserRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateUserResponseParams struct {
	// Response data, containing the user ID.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *ResourceIdStringInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateUserResponse struct {
	*tchttp.BaseResponse
	Response *CreateUserResponseParams `json:"Response"`
}

func (r *CreateUserResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateUserResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteApplicationRequestParams struct {
	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DeleteApplicationRequest struct {
	*tchttp.BaseRequest
	
	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DeleteApplicationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteApplicationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApplicationId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteApplicationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteApplicationResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteApplicationResponse struct {
	*tchttp.BaseResponse
	Response *DeleteApplicationResponseParams `json:"Response"`
}

func (r *DeleteApplicationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteApplicationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteApplicationSensitiveAPIRequestParams struct {
	// API ID.
	APIId *string `json:"APIId,omitnil,omitempty" name:"APIId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DeleteApplicationSensitiveAPIRequest struct {
	*tchttp.BaseRequest
	
	// API ID.
	APIId *string `json:"APIId,omitnil,omitempty" name:"APIId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DeleteApplicationSensitiveAPIRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteApplicationSensitiveAPIRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "APIId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteApplicationSensitiveAPIRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteApplicationSensitiveAPIResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteApplicationSensitiveAPIResponse struct {
	*tchttp.BaseResponse
	Response *DeleteApplicationSensitiveAPIResponseParams `json:"Response"`
}

func (r *DeleteApplicationSensitiveAPIResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteApplicationSensitiveAPIResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGlobalDomainRequestParams struct {
	// Domain ID.
	DomainId *int64 `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DeleteGlobalDomainRequest struct {
	*tchttp.BaseRequest
	
	// Domain ID.
	DomainId *int64 `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DeleteGlobalDomainRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlobalDomainRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGlobalDomainRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGlobalDomainResponseParams struct {
	// Response data.
	Data *GlobalDomainDeleteResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGlobalDomainResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGlobalDomainResponseParams `json:"Response"`
}

func (r *DeleteGlobalDomainResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGlobalDomainResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMNGRequestParams struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DeleteMNGRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DeleteMNGRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMNGRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteMNGRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMNGResponseParams struct {
	// <p>Response data.</p>
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteMNGResponse struct {
	*tchttp.BaseResponse
	Response *DeleteMNGResponseParams `json:"Response"`
}

func (r *DeleteMNGResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMNGResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMNGSubscribeMessageTemplateRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Subscription message template ID.</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

type DeleteMNGSubscribeMessageTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Subscription message template ID.</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

func (r *DeleteMNGSubscribeMessageTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMNGSubscribeMessageTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "MNPId")
	delete(f, "TemplateId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteMNGSubscribeMessageTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMNGSubscribeMessageTemplateResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteMNGSubscribeMessageTemplateResponse struct {
	*tchttp.BaseResponse
	Response *DeleteMNGSubscribeMessageTemplateResponseParams `json:"Response"`
}

func (r *DeleteMNGSubscribeMessageTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMNGSubscribeMessageTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMNPRequestParams struct {
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DeleteMNPRequest struct {
	*tchttp.BaseRequest
	
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DeleteMNPRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMNPRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteMNPRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMNPResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteMNPResponse struct {
	*tchttp.BaseResponse
	Response *DeleteMNPResponseParams `json:"Response"`
}

func (r *DeleteMNPResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMNPResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMNPSubscribeMessageTemplateRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Template ID.</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

type DeleteMNPSubscribeMessageTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Template ID.</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

func (r *DeleteMNPSubscribeMessageTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMNPSubscribeMessageTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "MNPId")
	delete(f, "TemplateId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteMNPSubscribeMessageTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteMNPSubscribeMessageTemplateResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteMNPSubscribeMessageTemplateResponse struct {
	*tchttp.BaseResponse
	Response *DeleteMNPSubscribeMessageTemplateResponseParams `json:"Response"`
}

func (r *DeleteMNPSubscribeMessageTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteMNPSubscribeMessageTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTeamMemberRequestParams struct {
	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// User ID.
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DeleteTeamMemberRequest struct {
	*tchttp.BaseRequest
	
	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// User ID.
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DeleteTeamMemberRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTeamMemberRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamId")
	delete(f, "UserId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteTeamMemberRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTeamMemberResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteTeamMemberResponse struct {
	*tchttp.BaseResponse
	Response *DeleteTeamMemberResponseParams `json:"Response"`
}

func (r *DeleteTeamMemberResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTeamMemberResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTeamRequestParams struct {
	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DeleteTeamRequest struct {
	*tchttp.BaseRequest
	
	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DeleteTeamRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTeamRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteTeamRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteTeamResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteTeamResponse struct {
	*tchttp.BaseResponse
	Response *DeleteTeamResponseParams `json:"Response"`
}

func (r *DeleteTeamResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteTeamResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUserRequestParams struct {
	// User ID.
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DeleteUserRequest struct {
	*tchttp.BaseRequest
	
	// User ID.
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DeleteUserRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUserRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "UserId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteUserRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteUserResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteUserResponse struct {
	*tchttp.BaseResponse
	Response *DeleteUserResponseParams `json:"Response"`
}

func (r *DeleteUserResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteUserResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAPPDataDetailLineChartRequestParams struct {
	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Fixed value: mnp_data_analysis.
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// Index ID (optional):
	// app_minigame_num: Number of created mini games
	// app_online_miniapp_num: Number of available mini programs
	// app_miniapp_num: Number of created mini programs
	// app_related_corp_num: Mini program team data
	// app_online_minigame_num: Number of available mini games
	// app_active_device_num: Number of active devices
	// app_new_device_num: Number of new devices.
	IndexIds []*string `json:"IndexIds,omitnil,omitempty" name:"IndexIds"`

	// Input parameter base64 string: {"BeginDate":"20251122","EndDate":"20251128"}.
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`

	// Superapp ID.
	ApplicationIds []*string `json:"ApplicationIds,omitnil,omitempty" name:"ApplicationIds"`
}

type DescribeAPPDataDetailLineChartRequest struct {
	*tchttp.BaseRequest
	
	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Fixed value: mnp_data_analysis.
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// Index ID (optional):
	// app_minigame_num: Number of created mini games
	// app_online_miniapp_num: Number of available mini programs
	// app_miniapp_num: Number of created mini programs
	// app_related_corp_num: Mini program team data
	// app_online_minigame_num: Number of available mini games
	// app_active_device_num: Number of active devices
	// app_new_device_num: Number of new devices.
	IndexIds []*string `json:"IndexIds,omitnil,omitempty" name:"IndexIds"`

	// Input parameter base64 string: {"BeginDate":"20251122","EndDate":"20251128"}.
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`

	// Superapp ID.
	ApplicationIds []*string `json:"ApplicationIds,omitnil,omitempty" name:"ApplicationIds"`
}

func (r *DescribeAPPDataDetailLineChartRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAPPDataDetailLineChartRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "ReportId")
	delete(f, "IndexIds")
	delete(f, "QueryData")
	delete(f, "ApplicationIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAPPDataDetailLineChartRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAPPDataDetailLineChartResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*ReportDataResult `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAPPDataDetailLineChartResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAPPDataDetailLineChartResponseParams `json:"Response"`
}

func (r *DescribeAPPDataDetailLineChartResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAPPDataDetailLineChartResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAPPDataOverviewRequestParams struct {
	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Start time in YYYYMMDD format.
	DataTime *int64 `json:"DataTime,omitnil,omitempty" name:"DataTime"`

	// Superapp ID.
	ApplicationIds []*string `json:"ApplicationIds,omitnil,omitempty" name:"ApplicationIds"`
}

type DescribeAPPDataOverviewRequest struct {
	*tchttp.BaseRequest
	
	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Start time in YYYYMMDD format.
	DataTime *int64 `json:"DataTime,omitnil,omitempty" name:"DataTime"`

	// Superapp ID.
	ApplicationIds []*string `json:"ApplicationIds,omitnil,omitempty" name:"ApplicationIds"`
}

func (r *DescribeAPPDataOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAPPDataOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "DataTime")
	delete(f, "ApplicationIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAPPDataOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAPPDataOverviewResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *APPOverview `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAPPDataOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAPPDataOverviewResponseParams `json:"Response"`
}

func (r *DescribeAPPDataOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAPPDataOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAdvertisingLineChartRequestParams struct {
	// Start time in YYYYMMDD format.
	TimeBegin *string `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time in YYYYMMDD format.
	TimeEnd *string `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`

	// Ad unit type. Valid values: 1: Banner; 2: Rewarded.
	AdUnitType *string `json:"AdUnitType,omitnil,omitempty" name:"AdUnitType"`
}

type DescribeAdvertisingLineChartRequest struct {
	*tchttp.BaseRequest
	
	// Start time in YYYYMMDD format.
	TimeBegin *string `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time in YYYYMMDD format.
	TimeEnd *string `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`

	// Ad unit type. Valid values: 1: Banner; 2: Rewarded.
	AdUnitType *string `json:"AdUnitType,omitnil,omitempty" name:"AdUnitType"`
}

func (r *DescribeAdvertisingLineChartRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAdvertisingLineChartRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "TimeEnd")
	delete(f, "Platform")
	delete(f, "AdUnitType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAdvertisingLineChartRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAdvertisingLineChartResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *AdTrendChart `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAdvertisingLineChartResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAdvertisingLineChartResponseParams `json:"Response"`
}

func (r *DescribeAdvertisingLineChartResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAdvertisingLineChartResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAdvertisingOverviewRequestParams struct {
	// Start time in YYYYMMDD format.
	TimeBegin *string `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time in YYYYMMDD format.
	TimeEnd *string `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`

	// Ad unit type. Valid values: 1: Banner; 2: Rewarded.
	AdUnitType *string `json:"AdUnitType,omitnil,omitempty" name:"AdUnitType"`
}

type DescribeAdvertisingOverviewRequest struct {
	*tchttp.BaseRequest
	
	// Start time in YYYYMMDD format.
	TimeBegin *string `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time in YYYYMMDD format.
	TimeEnd *string `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`

	// Ad unit type. Valid values: 1: Banner; 2: Rewarded.
	AdUnitType *string `json:"AdUnitType,omitnil,omitempty" name:"AdUnitType"`
}

func (r *DescribeAdvertisingOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAdvertisingOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "TimeEnd")
	delete(f, "Platform")
	delete(f, "AdUnitType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAdvertisingOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAdvertisingOverviewResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *MNPAdvertisingOverview `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAdvertisingOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAdvertisingOverviewResponseParams `json:"Response"`
}

func (r *DescribeAdvertisingOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAdvertisingOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAppAdvertChartRequestParams struct {
	// <p>Start date of the data to query.</p><p>Format: YYYYMMDD.</p>
	TimeBegin *string `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// <p>End date of the data to query.</p><p>Format: YYYYMMDD.</p>
	TimeEnd *string `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// <p>Type of the ad units to query.</p><p>Valid values:</p><ul><li>1: Banner ad</li><li>2: Rewarded ad</li></ul><p>If you pass an empty string, data of all ad unit types is queried by default.</p>
	AdUnitType *string `json:"AdUnitType,omitnil,omitempty" name:"AdUnitType"`

	// <p>Superapp IDs.</p><p>You can specify only one superapp ID per request.</p>
	ApplicationIds []*string `json:"ApplicationIds,omitnil,omitempty" name:"ApplicationIds"`

	// <p>Mini program or mini game type.</p><p>Valid values:</p><ul><li>0: Mini program</li><li>1: Mini game</li><li>100: All.</li></ul>
	MNPEngineType *int64 `json:"MNPEngineType,omitnil,omitempty" name:"MNPEngineType"`

	// <p>Data type.</p><p>Valid values:</p><ul><li>1: Production data</li><li>0: Non-production data.</li></ul>
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeAppAdvertChartRequest struct {
	*tchttp.BaseRequest
	
	// <p>Start date of the data to query.</p><p>Format: YYYYMMDD.</p>
	TimeBegin *string `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// <p>End date of the data to query.</p><p>Format: YYYYMMDD.</p>
	TimeEnd *string `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// <p>Type of the ad units to query.</p><p>Valid values:</p><ul><li>1: Banner ad</li><li>2: Rewarded ad</li></ul><p>If you pass an empty string, data of all ad unit types is queried by default.</p>
	AdUnitType *string `json:"AdUnitType,omitnil,omitempty" name:"AdUnitType"`

	// <p>Superapp IDs.</p><p>You can specify only one superapp ID per request.</p>
	ApplicationIds []*string `json:"ApplicationIds,omitnil,omitempty" name:"ApplicationIds"`

	// <p>Mini program or mini game type.</p><p>Valid values:</p><ul><li>0: Mini program</li><li>1: Mini game</li><li>100: All.</li></ul>
	MNPEngineType *int64 `json:"MNPEngineType,omitnil,omitempty" name:"MNPEngineType"`

	// <p>Data type.</p><p>Valid values:</p><ul><li>1: Production data</li><li>0: Non-production data.</li></ul>
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeAppAdvertChartRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAppAdvertChartRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "TimeEnd")
	delete(f, "AdUnitType")
	delete(f, "ApplicationIds")
	delete(f, "MNPEngineType")
	delete(f, "DataType")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAppAdvertChartRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAppAdvertChartResponseParams struct {
	// <p>Response containing time-series data of ad metrics.</p>
	Data *AdvertTrendChart `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAppAdvertChartResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAppAdvertChartResponseParams `json:"Response"`
}

func (r *DescribeAppAdvertChartResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAppAdvertChartResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAppDeviceRankingRequestParams struct {
	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Start date of the data to query.</p><p>Format is YYYYMMDD</p>
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// <p>End date of the data to query.</p><p>Format: YYYYMMDD.</p>
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// <p>Mini program or mini game type.</p><p>Valid values:</p><ul><li>0: Mini program</li><li>1: Mini game</li><li>100: All.</li></ul>
	MNPEngineType *int64 `json:"MNPEngineType,omitnil,omitempty" name:"MNPEngineType"`

	// <p>Data type.</p><p>Valid values:</p><ul><li>1: Production data</li><li>0: Non-production data.</li></ul>
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeAppDeviceRankingRequest struct {
	*tchttp.BaseRequest
	
	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Start date of the data to query.</p><p>Format is YYYYMMDD</p>
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// <p>End date of the data to query.</p><p>Format: YYYYMMDD.</p>
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// <p>Mini program or mini game type.</p><p>Valid values:</p><ul><li>0: Mini program</li><li>1: Mini game</li><li>100: All.</li></ul>
	MNPEngineType *int64 `json:"MNPEngineType,omitnil,omitempty" name:"MNPEngineType"`

	// <p>Data type.</p><p>Valid values:</p><ul><li>1: Production data</li><li>0: Non-production data.</li></ul>
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeAppDeviceRankingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAppDeviceRankingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApplicationId")
	delete(f, "TimeBegin")
	delete(f, "TimeEnd")
	delete(f, "MNPEngineType")
	delete(f, "DataType")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAppDeviceRankingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAppDeviceRankingResponseParams struct {
	// <p>Response of the query for mini program and mini game rankings by device count.</p>
	Data *DescribeDeviceRankRes `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAppDeviceRankingResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAppDeviceRankingResponseParams `json:"Response"`
}

func (r *DescribeAppDeviceRankingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAppDeviceRankingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAppReportDetailRes struct {
	// <p>List of daily report data.</p>
	DataList []*DescribeAppReportDetailedData `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>Total number of entries.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type DescribeAppReportDetailedData struct {
	// <p>Number of active devices.</p>
	ActiveDeviceNum *int64 `json:"ActiveDeviceNum,omitnil,omitempty" name:"ActiveDeviceNum"`

	// <p>Number of valid ad impressions.</p>
	AdEffectiveShowNum *string `json:"AdEffectiveShowNum,omitnil,omitempty" name:"AdEffectiveShowNum"`

	// <p>Estimated ad earnings.</p>
	AdEstimatedIncome *string `json:"AdEstimatedIncome,omitnil,omitempty" name:"AdEstimatedIncome"`

	// <p>Start date of the data to query.</p><p>Format: YYYYMMDD.</p>
	DataTime *string `json:"DataTime,omitnil,omitempty" name:"DataTime"`

	// <p>Average usage duration per user of mini games.</p>
	MNGAvgDuration *string `json:"MNGAvgDuration,omitnil,omitempty" name:"MNGAvgDuration"`

	// <p>Number of mini game launches.</p>
	MNGOpenNum *int64 `json:"MNGOpenNum,omitnil,omitempty" name:"MNGOpenNum"`

	// <p>Average usage duration per user of mini programs.</p>
	MNPAvgDuration *string `json:"MNPAvgDuration,omitnil,omitempty" name:"MNPAvgDuration"`

	// <p>Number of mini program launches.</p>
	MNPOpenNum *int64 `json:"MNPOpenNum,omitnil,omitempty" name:"MNPOpenNum"`

	// <p>Number of new devices.</p>
	NewDeviceNum *int64 `json:"NewDeviceNum,omitnil,omitempty" name:"NewDeviceNum"`
}

// Predefined struct for user
type DescribeAppReportDetailedDataRequestParams struct {
	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Start date of the data to query.</p><p>Format: YYYYMMDD.</p>
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// <p>End date of the data to query.</p><p>Format: YYYYMMDD.</p>
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// <p>Mini program or mini game type.</p><p>Valid values:</p><ul><li>0: Mini program</li><li>1: Mini game</li><li>100: All.</li></ul>
	MNPEngineType *int64 `json:"MNPEngineType,omitnil,omitempty" name:"MNPEngineType"`

	// <p>Data type.</p><p>Valid values:</p><ul><li>1: Production data</li><li>0: Non-production data.</li></ul>
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Maximum number of entries to return per page.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeAppReportDetailedDataRequest struct {
	*tchttp.BaseRequest
	
	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Start date of the data to query.</p><p>Format: YYYYMMDD.</p>
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// <p>End date of the data to query.</p><p>Format: YYYYMMDD.</p>
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// <p>Mini program or mini game type.</p><p>Valid values:</p><ul><li>0: Mini program</li><li>1: Mini game</li><li>100: All.</li></ul>
	MNPEngineType *int64 `json:"MNPEngineType,omitnil,omitempty" name:"MNPEngineType"`

	// <p>Data type.</p><p>Valid values:</p><ul><li>1: Production data</li><li>0: Non-production data.</li></ul>
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Maximum number of entries to return per page.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeAppReportDetailedDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAppReportDetailedDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApplicationId")
	delete(f, "TimeBegin")
	delete(f, "TimeEnd")
	delete(f, "MNPEngineType")
	delete(f, "DataType")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAppReportDetailedDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAppReportDetailedDataResponseParams struct {
	// <p>Response of the detailed superapp report data query.</p>
	Data *DescribeAppReportDetailRes `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAppReportDetailedDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAppReportDetailedDataResponseParams `json:"Response"`
}

func (r *DescribeAppReportDetailedDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAppReportDetailedDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAppReportOverviewDataRequestParams struct {
	// <p>Data type.</p><p>Valid values:</p><ul><li>1: Production data</li><li>0: Non-production data.</li></ul>
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// <p>Mini program or mini game type.</p><p>Valid values:</p><ul><li>0: Mini program</li><li>1: Mini game</li><li>100: All.</li></ul>
	MNPEngineType *int64 `json:"MNPEngineType,omitnil,omitempty" name:"MNPEngineType"`

	// <p>List of superapp IDs. The array can contain only one superapp ID.</p>
	ApplicationIds []*string `json:"ApplicationIds,omitnil,omitempty" name:"ApplicationIds"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeAppReportOverviewDataRequest struct {
	*tchttp.BaseRequest
	
	// <p>Data type.</p><p>Valid values:</p><ul><li>1: Production data</li><li>0: Non-production data.</li></ul>
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// <p>Mini program or mini game type.</p><p>Valid values:</p><ul><li>0: Mini program</li><li>1: Mini game</li><li>100: All.</li></ul>
	MNPEngineType *int64 `json:"MNPEngineType,omitnil,omitempty" name:"MNPEngineType"`

	// <p>List of superapp IDs. The array can contain only one superapp ID.</p>
	ApplicationIds []*string `json:"ApplicationIds,omitnil,omitempty" name:"ApplicationIds"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeAppReportOverviewDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAppReportOverviewDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DataType")
	delete(f, "MNPEngineType")
	delete(f, "ApplicationIds")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAppReportOverviewDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAppReportOverviewDataRes struct {
	// <p>Number of monthly active users (MAU).</p>
	MAU *int64 `json:"MAU,omitnil,omitempty" name:"MAU"`

	// <p>Number of created mini programs and mini games.</p>
	MNPNum *int64 `json:"MNPNum,omitnil,omitempty" name:"MNPNum"`

	// <p>Number of released mini programs and mini games.</p>
	OnlineMNPNum *int64 `json:"OnlineMNPNum,omitnil,omitempty" name:"OnlineMNPNum"`
}

// Predefined struct for user
type DescribeAppReportOverviewDataResponseParams struct {
	// <p>Response of the superapp overview API.</p>
	Data *DescribeAppReportOverviewDataRes `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAppReportOverviewDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAppReportOverviewDataResponseParams `json:"Response"`
}

func (r *DescribeAppReportOverviewDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAppReportOverviewDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAppReportOverviewTrendChartRequestParams struct {
	// <p>Report ID.</p><p>Valid value: mnp_data_analysis.</p>
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// <p>IDs of the metrics to query.</p><p>Valid values:</p><ul><li>app_overview_mau: Number of monthly active users (MAU)</li><li>app_overview_mnp_num: Number of created mini programs and mini games</li><li>app_overview_online_mnp_num: Number of released mini programs and mini games</li></ul><p>You can specify only one value per request.</p>
	IndexIds []*string `json:"IndexIds,omitnil,omitempty" name:"IndexIds"`

	// <p>Data query parameters. You must Base64-encode this parameter before passing it.</p><p>Example before Base64 encoding: {&quot;MNPEngineType&quot;:100,&quot;DataType&quot;:1}</p>
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`

	// <p>Superapp ID.</p><p>You can specify only one superapp ID per request.</p>
	ApplicationIds []*string `json:"ApplicationIds,omitnil,omitempty" name:"ApplicationIds"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeAppReportOverviewTrendChartRequest struct {
	*tchttp.BaseRequest
	
	// <p>Report ID.</p><p>Valid value: mnp_data_analysis.</p>
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// <p>IDs of the metrics to query.</p><p>Valid values:</p><ul><li>app_overview_mau: Number of monthly active users (MAU)</li><li>app_overview_mnp_num: Number of created mini programs and mini games</li><li>app_overview_online_mnp_num: Number of released mini programs and mini games</li></ul><p>You can specify only one value per request.</p>
	IndexIds []*string `json:"IndexIds,omitnil,omitempty" name:"IndexIds"`

	// <p>Data query parameters. You must Base64-encode this parameter before passing it.</p><p>Example before Base64 encoding: {&quot;MNPEngineType&quot;:100,&quot;DataType&quot;:1}</p>
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`

	// <p>Superapp ID.</p><p>You can specify only one superapp ID per request.</p>
	ApplicationIds []*string `json:"ApplicationIds,omitnil,omitempty" name:"ApplicationIds"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeAppReportOverviewTrendChartRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAppReportOverviewTrendChartRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ReportId")
	delete(f, "IndexIds")
	delete(f, "QueryData")
	delete(f, "ApplicationIds")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAppReportOverviewTrendChartRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAppReportOverviewTrendChartResponseParams struct {
	// <p>Common response of data report queries.</p>
	Data []*ReportDataResult `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAppReportOverviewTrendChartResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAppReportOverviewTrendChartResponseParams `json:"Response"`
}

func (r *DescribeAppReportOverviewTrendChartResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAppReportOverviewTrendChartResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAppUsageAnalysisTrendChartRequestParams struct {
	// <p>Report ID.</p><p>Set this parameter to mnp_data_analysis.</p>
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// <p>IDs of the metrics to query.</p><p>Valid values:</p><ul><li>app_active_device_num_v2: Number of active devices</li><li>app_new_device_num_v2: Number of new devices</li><li>app_open_num: Number of mini program and mini game launches</li><li>app_avg_user_visit_duration: Average usage duration per user</li></ul><p>You can specify only one metric ID per request.</p>
	IndexIds []*string `json:"IndexIds,omitnil,omitempty" name:"IndexIds"`

	// <p>Query conditions. Convert the query conditions from JSON format to a Base64-encoded string before you pass them in.</p><p>Example of the query conditions before Base64 encoding: {&quot;BeginDate&quot;:&quot;20261027&quot;,&quot;EndDate&quot;:&quot;20261102&quot;,&quot;MNPEngineType&quot;:100,&quot;DataType&quot;:1}</p>
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`

	// <p>Superapp IDs.</p><p>You can specify only one superapp ID per request.</p>
	ApplicationIds []*string `json:"ApplicationIds,omitnil,omitempty" name:"ApplicationIds"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeAppUsageAnalysisTrendChartRequest struct {
	*tchttp.BaseRequest
	
	// <p>Report ID.</p><p>Set this parameter to mnp_data_analysis.</p>
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// <p>IDs of the metrics to query.</p><p>Valid values:</p><ul><li>app_active_device_num_v2: Number of active devices</li><li>app_new_device_num_v2: Number of new devices</li><li>app_open_num: Number of mini program and mini game launches</li><li>app_avg_user_visit_duration: Average usage duration per user</li></ul><p>You can specify only one metric ID per request.</p>
	IndexIds []*string `json:"IndexIds,omitnil,omitempty" name:"IndexIds"`

	// <p>Query conditions. Convert the query conditions from JSON format to a Base64-encoded string before you pass them in.</p><p>Example of the query conditions before Base64 encoding: {&quot;BeginDate&quot;:&quot;20261027&quot;,&quot;EndDate&quot;:&quot;20261102&quot;,&quot;MNPEngineType&quot;:100,&quot;DataType&quot;:1}</p>
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`

	// <p>Superapp IDs.</p><p>You can specify only one superapp ID per request.</p>
	ApplicationIds []*string `json:"ApplicationIds,omitnil,omitempty" name:"ApplicationIds"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeAppUsageAnalysisTrendChartRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAppUsageAnalysisTrendChartRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ReportId")
	delete(f, "IndexIds")
	delete(f, "QueryData")
	delete(f, "ApplicationIds")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAppUsageAnalysisTrendChartRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAppUsageAnalysisTrendChartResponseParams struct {
	// <p>Common response of data report queries.</p><p>Base64-encoded result data.</p>
	Data []*ReportDataResult `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAppUsageAnalysisTrendChartResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAppUsageAnalysisTrendChartResponseParams `json:"Response"`
}

func (r *DescribeAppUsageAnalysisTrendChartResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAppUsageAnalysisTrendChartResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApplicationConfigFileRequestParams struct {
	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp type. Valid values: 1: Test; 2: Production.
	//
	// Deprecated: AppType is deprecated.
	AppType *int64 `json:"AppType,omitnil,omitempty" name:"AppType"`
}

type DescribeApplicationConfigFileRequest struct {
	*tchttp.BaseRequest
	
	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp type. Valid values: 1: Test; 2: Production.
	AppType *int64 `json:"AppType,omitnil,omitempty" name:"AppType"`
}

func (r *DescribeApplicationConfigFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationConfigFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApplicationId")
	delete(f, "PlatformId")
	delete(f, "AppType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApplicationConfigFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApplicationConfigFileResponseParams struct {
	// Response data.
	Data *DownloadApplicationConfigResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApplicationConfigFileResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApplicationConfigFileResponseParams `json:"Response"`
}

func (r *DescribeApplicationConfigFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationConfigFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeApplicationConfigInfo struct {
	// Android configuration list.
	AndroidConfig []*ApplicationConfigInfo `json:"AndroidConfig,omitnil,omitempty" name:"AndroidConfig"`

	// iOS configuration list.
	IosConfig []*ApplicationConfigInfo `json:"IosConfig,omitnil,omitempty" name:"IosConfig"`
}

// Predefined struct for user
type DescribeApplicationConfigInfosRequestParams struct {
	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`
}

type DescribeApplicationConfigInfosRequest struct {
	*tchttp.BaseRequest
	
	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`
}

func (r *DescribeApplicationConfigInfosRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationConfigInfosRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "ApplicationId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApplicationConfigInfosRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApplicationConfigInfosResponseParams struct {
	// Response data.
	Data *DescribeApplicationConfigInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApplicationConfigInfosResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApplicationConfigInfosResponseParams `json:"Response"`
}

func (r *DescribeApplicationConfigInfosResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationConfigInfosResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeApplicationListData struct {
	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Superapp identity ID.
	AppIdentityId *int64 `json:"AppIdentityId,omitnil,omitempty" name:"AppIdentityId"`

	// Superapp name.
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// Superapp icon.
	Logo *string `json:"Logo,omitnil,omitempty" name:"Logo"`

	// Remarks.
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// Android superapp package name. 
	AndroidAppKey *string `json:"AndroidAppKey,omitnil,omitempty" name:"AndroidAppKey"`

	// iOS superapp bundle ID. 
	IosAppKey *string `json:"IosAppKey,omitnil,omitempty" name:"IosAppKey"`

	// Creator.
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// Creation time.
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// Last modifier.
	UpdateUser *string `json:"UpdateUser,omitnil,omitempty" name:"UpdateUser"`

	// Last modified time. 
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// Superapp introduction.
	Intro *string `json:"Intro,omitnil,omitempty" name:"Intro"`

	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Team name.
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// Number of sensitive APIs.
	SensitiveApiCount *int64 `json:"SensitiveApiCount,omitnil,omitempty" name:"SensitiveApiCount"`

	// Superapp type. Valid values: 1: Test; 2: Production.
	ApplicationType *int64 `json:"ApplicationType,omitnil,omitempty" name:"ApplicationType"`
}

// Predefined struct for user
type DescribeApplicationListRequestParams struct {
	// Pagination offset.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Search keyword (superapp name).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

type DescribeApplicationListRequest struct {
	*tchttp.BaseRequest
	
	// Pagination offset.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Search keyword (superapp name).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

func (r *DescribeApplicationListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PlatformId")
	delete(f, "Keyword")
	delete(f, "TeamId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApplicationListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeApplicationListResp struct {
	// Total number of entries.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// Superapp list data.
	DataList []*DescribeApplicationListData `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeApplicationListResponseParams struct {
	// Response data.
	Data *DescribeApplicationListResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApplicationListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApplicationListResponseParams `json:"Response"`
}

func (r *DescribeApplicationListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeApplicationMNPInfoResp struct {
	// <p>Mini program or mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini program or mini game icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini program or mini game name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini program or mini game introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Creator.</p>
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Last modifier.</p>
	UpdateUser *string `json:"UpdateUser,omitnil,omitempty" name:"UpdateUser"`

	// <p>Last modified time.</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>Available status. Valid value: 0: Not available; 1 Available; 2: In canary release.</p>
	OnlineStatus *int64 `json:"OnlineStatus,omitnil,omitempty" name:"OnlineStatus"`

	// <p>Engine type. Specifies the runtime engine by product type. Valid values: 0: Mini program; 1: Mini game.</p>
	EngineType *int64 `json:"EngineType,omitnil,omitempty" name:"EngineType"`

	// <p>Category information.</p>
	CategoryList []*CategoryInfo `json:"CategoryList,omitnil,omitempty" name:"CategoryList"`

	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Team name.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// <p>Team type ID.</p>
	TeamTypeId *int64 `json:"TeamTypeId,omitnil,omitempty" name:"TeamTypeId"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItem `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`
}

// Predefined struct for user
type DescribeApplicationMNPListRequestParams struct {
	// Pagination offset.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Available status. Valid value: 0: All; 1 Available; 2: In canary release.
	OnlineStatus *int64 `json:"OnlineStatus,omitnil,omitempty" name:"OnlineStatus"`

	// Engine type. Specifies the runtime engine by product type. Valid values: 0: Mini program; 1: Mini game.
	EngineTypeList []*int64 `json:"EngineTypeList,omitnil,omitempty" name:"EngineTypeList"`

	// Secondary category name.
	SubCategory *string `json:"SubCategory,omitnil,omitempty" name:"SubCategory"`

	// Primary category name.
	PrimaryCategory *string `json:"PrimaryCategory,omitnil,omitempty" name:"PrimaryCategory"`

	// Keyword.
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

type DescribeApplicationMNPListRequest struct {
	*tchttp.BaseRequest
	
	// Pagination offset.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Available status. Valid value: 0: All; 1 Available; 2: In canary release.
	OnlineStatus *int64 `json:"OnlineStatus,omitnil,omitempty" name:"OnlineStatus"`

	// Engine type. Specifies the runtime engine by product type. Valid values: 0: Mini program; 1: Mini game.
	EngineTypeList []*int64 `json:"EngineTypeList,omitnil,omitempty" name:"EngineTypeList"`

	// Secondary category name.
	SubCategory *string `json:"SubCategory,omitnil,omitempty" name:"SubCategory"`

	// Primary category name.
	PrimaryCategory *string `json:"PrimaryCategory,omitnil,omitempty" name:"PrimaryCategory"`

	// Keyword.
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

func (r *DescribeApplicationMNPListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationMNPListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PlatformId")
	delete(f, "ApplicationId")
	delete(f, "OnlineStatus")
	delete(f, "EngineTypeList")
	delete(f, "SubCategory")
	delete(f, "PrimaryCategory")
	delete(f, "Keyword")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApplicationMNPListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeApplicationMNPListResp struct {
	// Total number of entries.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// List data.
	DataList []*DescribeApplicationMNPInfoResp `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeApplicationMNPListResponseParams struct {
	// Response data.
	Data *DescribeApplicationMNPListResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApplicationMNPListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApplicationMNPListResponseParams `json:"Response"`
}

func (r *DescribeApplicationMNPListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationMNPListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApplicationRequestParams struct {
	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeApplicationRequest struct {
	*tchttp.BaseRequest
	
	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeApplicationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApplicationId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApplicationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeApplicationResp struct {
	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Product ID.
	AppIdentityId *int64 `json:"AppIdentityId,omitnil,omitempty" name:"AppIdentityId"`

	// Superapp name.
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// Superapp icon.
	Logo *string `json:"Logo,omitnil,omitempty" name:"Logo"`

	// Remarks.
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// Android superapp package name.
	AndroidAppKey *string `json:"AndroidAppKey,omitnil,omitempty" name:"AndroidAppKey"`

	// iOS superapp bundle ID.
	IosAppKey *string `json:"IosAppKey,omitnil,omitempty" name:"IosAppKey"`

	// Creator.
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// Creation time.
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// Last modifier.
	UpdateUser *string `json:"UpdateUser,omitnil,omitempty" name:"UpdateUser"`

	// Last modified time.
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// Superapp introduction.
	Intro *string `json:"Intro,omitnil,omitempty" name:"Intro"`

	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Team name.
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// Number of sensitive APIs.
	SensitiveApiCount *int64 `json:"SensitiveApiCount,omitnil,omitempty" name:"SensitiveApiCount"`

	// Superapp type. Valid values: 1: Test; 2: Production.
	ApplicationType *int64 `json:"ApplicationType,omitnil,omitempty" name:"ApplicationType"`

	// Superapp scheme.
	Scheme *string `json:"Scheme,omitnil,omitempty" name:"Scheme"`
}

// Predefined struct for user
type DescribeApplicationResponseParams struct {
	// Response data.
	Data *DescribeApplicationResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApplicationResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApplicationResponseParams `json:"Response"`
}

func (r *DescribeApplicationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeApplicationSensitiveAPIListData struct {
	// <p>APIID</p>
	APIId *string `json:"APIId,omitnil,omitempty" name:"APIId"`

	// <p>API name.</p>
	APIName *string `json:"APIName,omitnil,omitempty" name:"APIName"`

	// <p>API method.</p>
	APIMethod *string `json:"APIMethod,omitnil,omitempty" name:"APIMethod"`

	// <p>API description.</p>
	APIDesc *string `json:"APIDesc,omitnil,omitempty" name:"APIDesc"`

	// <p>Creator.</p>
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Last modifier.</p>
	UpdateUser *string `json:"UpdateUser,omitnil,omitempty" name:"UpdateUser"`

	// <p>Last modified time.</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Superapp name.</p>
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Team name.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// <p>Superapp icon.</p>
	ApplicationLogo *string `json:"ApplicationLogo,omitnil,omitempty" name:"ApplicationLogo"`

	// <p>API type. Valid values: 1: System; 2: Custom.</p>
	APIType *int64 `json:"APIType,omitnil,omitempty" name:"APIType"`

	// <p>API status. Valid values: 0: Public; 1: Restricted.</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Applicable scope: Valid values: 0: Mini program; 1: Mini game; 100: Both.</p>
	UseScope *int64 `json:"UseScope,omitnil,omitempty" name:"UseScope"`
}

// Predefined struct for user
type DescribeApplicationSensitiveAPIListRequestParams struct {
	// Pagination offset. 
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page. 
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Search keyword (API name or method).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

type DescribeApplicationSensitiveAPIListRequest struct {
	*tchttp.BaseRequest
	
	// Pagination offset. 
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page. 
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Search keyword (API name or method).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

func (r *DescribeApplicationSensitiveAPIListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationSensitiveAPIListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PlatformId")
	delete(f, "ApplicationId")
	delete(f, "Keyword")
	delete(f, "TeamId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApplicationSensitiveAPIListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeApplicationSensitiveAPIListResp struct {
	// Total number of entries.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// List data.
	DataList []*DescribeApplicationSensitiveAPIListData `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeApplicationSensitiveAPIListResponseParams struct {
	// Response data.
	Data *DescribeApplicationSensitiveAPIListResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApplicationSensitiveAPIListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApplicationSensitiveAPIListResponseParams `json:"Response"`
}

func (r *DescribeApplicationSensitiveAPIListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationSensitiveAPIListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeApplicationUsageAnalysisRequestParams struct {
	// <p>Superapp ID.</p>
	ApplicationID *string `json:"ApplicationID,omitnil,omitempty" name:"ApplicationID"`

	// <p>Start date of the data to query.</p><p>Format: YYYYMMDD.</p>
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// <p>End date of the data to query.</p><p>Format: YYYYMMDD.</p>
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// <p>Mini program or mini game type.</p><p>Valid values:</p><ul><li>0: Mini program</li><li>1: Mini game</li><li>100: All.</li></ul>
	MNPEngineType *int64 `json:"MNPEngineType,omitnil,omitempty" name:"MNPEngineType"`

	// <p>Data type.</p><p>Valid values:</p><ul><li>1: Production data</li><li>0: Non-production data.</li></ul>
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// <p>Type of the ad units to query.</p><p>Valid values:</p><ul><li>1: Banner ad</li><li>2: Rewarded ad</li></ul><p>If you pass an empty string, data of all ad unit types is queried by default.</p>
	AdUnitType *string `json:"AdUnitType,omitnil,omitempty" name:"AdUnitType"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeApplicationUsageAnalysisRequest struct {
	*tchttp.BaseRequest
	
	// <p>Superapp ID.</p>
	ApplicationID *string `json:"ApplicationID,omitnil,omitempty" name:"ApplicationID"`

	// <p>Start date of the data to query.</p><p>Format: YYYYMMDD.</p>
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// <p>End date of the data to query.</p><p>Format: YYYYMMDD.</p>
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// <p>Mini program or mini game type.</p><p>Valid values:</p><ul><li>0: Mini program</li><li>1: Mini game</li><li>100: All.</li></ul>
	MNPEngineType *int64 `json:"MNPEngineType,omitnil,omitempty" name:"MNPEngineType"`

	// <p>Data type.</p><p>Valid values:</p><ul><li>1: Production data</li><li>0: Non-production data.</li></ul>
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// <p>Type of the ad units to query.</p><p>Valid values:</p><ul><li>1: Banner ad</li><li>2: Rewarded ad</li></ul><p>If you pass an empty string, data of all ad unit types is queried by default.</p>
	AdUnitType *string `json:"AdUnitType,omitnil,omitempty" name:"AdUnitType"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeApplicationUsageAnalysisRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationUsageAnalysisRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApplicationID")
	delete(f, "StartDate")
	delete(f, "EndDate")
	delete(f, "MNPEngineType")
	delete(f, "DataType")
	delete(f, "AdUnitType")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeApplicationUsageAnalysisRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeApplicationUsageAnalysisRes struct {
	// <p>Number of active users.</p>
	ActiveUsers *int64 `json:"ActiveUsers,omitnil,omitempty" name:"ActiveUsers"`

	// <p>Number of new devices.</p>
	NewUsers *int64 `json:"NewUsers,omitnil,omitempty" name:"NewUsers"`

	// <p>Number of mini program launches.</p>
	StartsNums *int64 `json:"StartsNums,omitnil,omitempty" name:"StartsNums"`

	// <p>Average usage duration per user.</p>
	AvgUsageDuration *string `json:"AvgUsageDuration,omitnil,omitempty" name:"AvgUsageDuration"`

	// <p>Number of valid ad impressions.</p>
	AdvertImpressions *int64 `json:"AdvertImpressions,omitnil,omitempty" name:"AdvertImpressions"`

	// <p>Estimated ad earnings.</p>
	AdvertEstimatedEarnings *string `json:"AdvertEstimatedEarnings,omitnil,omitempty" name:"AdvertEstimatedEarnings"`
}

// Predefined struct for user
type DescribeApplicationUsageAnalysisResponseParams struct {
	// <p>Response of the superapp usage analytics query.</p>
	Data *DescribeApplicationUsageAnalysisRes `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeApplicationUsageAnalysisResponse struct {
	*tchttp.BaseResponse
	Response *DescribeApplicationUsageAnalysisResponseParams `json:"Response"`
}

func (r *DescribeApplicationUsageAnalysisResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeApplicationUsageAnalysisResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeDeviceRankData struct {
	// <p>Number of active devices.</p>
	DeviceNum *int64 `json:"DeviceNum,omitnil,omitempty" name:"DeviceNum"`

	// <p>Mini program or mini game type.</p><p>Valid values:</p><ul><li>0: Mini program</li><li>1: Mini game</li><li>100: All.</li></ul>
	MNPEngineType *int64 `json:"MNPEngineType,omitnil,omitempty" name:"MNPEngineType"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini program name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Rank.</p>
	Rank *int64 `json:"Rank,omitnil,omitempty" name:"Rank"`
}

type DescribeDeviceRankRes struct {
	// <p>Rankings by number of active devices.</p>
	ActiveDeviceRank []*DescribeDeviceRankData `json:"ActiveDeviceRank,omitnil,omitempty" name:"ActiveDeviceRank"`

	// <p>Rankings by number of new devices.</p>
	NewDeviceRank []*DescribeDeviceRankData `json:"NewDeviceRank,omitnil,omitempty" name:"NewDeviceRank"`
}

type DescribeDomainInfoParam struct {
	// Multiple domains concatenated with semicolons (;). 
	DomainUrl *string `json:"DomainUrl,omitnil,omitempty" name:"DomainUrl"`

	// Domain type. Valid values: 1 Requests domain; 2 web-view domain.
	DomainType *int64 `json:"DomainType,omitnil,omitempty" name:"DomainType"`
}

// Predefined struct for user
type DescribeGlobalDomainACLRequestParams struct {
	// Pagination offset. 
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Domain type. Valid value: 1: Allowed; 2: Blocked.
	DomainTypes []*int64 `json:"DomainTypes,omitnil,omitempty" name:"DomainTypes"`

	// Search keyword (domain).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

type DescribeGlobalDomainACLRequest struct {
	*tchttp.BaseRequest
	
	// Pagination offset. 
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Domain type. Valid value: 1: Allowed; 2: Blocked.
	DomainTypes []*int64 `json:"DomainTypes,omitnil,omitempty" name:"DomainTypes"`

	// Search keyword (domain).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

func (r *DescribeGlobalDomainACLRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlobalDomainACLRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PlatformId")
	delete(f, "DomainTypes")
	delete(f, "Keyword")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGlobalDomainACLRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlobalDomainACLResponseParams struct {
	// Response data.
	Data *DescribeGlobalDomainsResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGlobalDomainACLResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGlobalDomainACLResponseParams `json:"Response"`
}

func (r *DescribeGlobalDomainACLResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlobalDomainACLResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeGlobalDomainsListData struct {
	// Domain ID.
	DomainId *int64 `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// Domain name.
	DomainUrl *string `json:"DomainUrl,omitnil,omitempty" name:"DomainUrl"`

	// Domain type. Valid value: 1: Allowed; 2: Blocked.
	DomainType *int64 `json:"DomainType,omitnil,omitempty" name:"DomainType"`

	// Creator.
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// Creation time.
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// Last modifier.
	UpdateUser *string `json:"UpdateUser,omitnil,omitempty" name:"UpdateUser"`

	// Last modified time.
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type DescribeGlobalDomainsResp struct {
	// Total number of entries.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// Domain information.
	DataList []*DescribeGlobalDomainsListData `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeGlobalOverviewDataSummaryRequestParams struct {
	// string: Overview.
	DataType *string `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Date in YYYYMMDD format.
	DataTime *int64 `json:"DataTime,omitnil,omitempty" name:"DataTime"`
}

type DescribeGlobalOverviewDataSummaryRequest struct {
	*tchttp.BaseRequest
	
	// string: Overview.
	DataType *string `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Date in YYYYMMDD format.
	DataTime *int64 `json:"DataTime,omitnil,omitempty" name:"DataTime"`
}

func (r *DescribeGlobalOverviewDataSummaryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlobalOverviewDataSummaryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DataType")
	delete(f, "PlatformId")
	delete(f, "DataTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGlobalOverviewDataSummaryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlobalOverviewDataSummaryResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *AccessAnalysisOverview `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGlobalOverviewDataSummaryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGlobalOverviewDataSummaryResponseParams `json:"Response"`
}

func (r *DescribeGlobalOverviewDataSummaryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlobalOverviewDataSummaryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlobalOverviewReportDetailRequestParams struct {
	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Parameter value: mnp_data_analysis
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// Parameter value: app_num|corp_num|miniapp_num|miniapp_visit_pv|minigame_num|minigame_visit_pv.
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// Base64 string containing start and end time: {"BeginDate":20251111,"EndDate":20251125}.
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`
}

type DescribeGlobalOverviewReportDetailRequest struct {
	*tchttp.BaseRequest
	
	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Parameter value: mnp_data_analysis
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// Parameter value: app_num|corp_num|miniapp_num|miniapp_visit_pv|minigame_num|minigame_visit_pv.
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// Base64 string containing start and end time: {"BeginDate":20251111,"EndDate":20251125}.
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`
}

func (r *DescribeGlobalOverviewReportDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlobalOverviewReportDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "ReportId")
	delete(f, "IndexId")
	delete(f, "QueryData")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGlobalOverviewReportDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGlobalOverviewReportDetailResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*ReportDataResult `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGlobalOverviewReportDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGlobalOverviewReportDetailResponseParams `json:"Response"`
}

func (r *DescribeGlobalOverviewReportDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGlobalOverviewReportDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGAccessAnalysisDetailRequestParams struct {
	// Start time in YYYYMMDD format.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`

	// End time in YYYYMMDD format.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`
}

type DescribeMNGAccessAnalysisDetailRequest struct {
	*tchttp.BaseRequest
	
	// Start time in YYYYMMDD format.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`

	// End time in YYYYMMDD format.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`
}

func (r *DescribeMNGAccessAnalysisDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGAccessAnalysisDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "MNPId")
	delete(f, "DataType")
	delete(f, "PlatformId")
	delete(f, "Platform")
	delete(f, "TimeEnd")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGAccessAnalysisDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGAccessAnalysisDetailResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*AccessAnalysisDetail `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGAccessAnalysisDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGAccessAnalysisDetailResponseParams `json:"Response"`
}

func (r *DescribeMNGAccessAnalysisDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGAccessAnalysisDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGAccessAnalysisLineChartRequestParams struct {
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Fixed value: mnp_data_analysis.
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// Index ID (optional):
	// active_device_num: Number of active users
	// new_device_num: Number of new users
	// total_user_num: Total number of users
	// share_num: Number of shares
	// miniapp_open_num: Number of mini game opens
	// avg_device_open_num: Average opens per user
	// avg_device_open_duration: Average visit duration per user
	// avg_count_open_duration: Average visit duration per session.
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// Input parameter base64 string: {"DataType":"1","Platform":0,"BeginDate":20251118,"EndDate":20251124}.
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`
}

type DescribeMNGAccessAnalysisLineChartRequest struct {
	*tchttp.BaseRequest
	
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Fixed value: mnp_data_analysis.
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// Index ID (optional):
	// active_device_num: Number of active users
	// new_device_num: Number of new users
	// total_user_num: Total number of users
	// share_num: Number of shares
	// miniapp_open_num: Number of mini game opens
	// avg_device_open_num: Average opens per user
	// avg_device_open_duration: Average visit duration per user
	// avg_count_open_duration: Average visit duration per session.
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// Input parameter base64 string: {"DataType":"1","Platform":0,"BeginDate":20251118,"EndDate":20251124}.
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`
}

func (r *DescribeMNGAccessAnalysisLineChartRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGAccessAnalysisLineChartRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "ReportId")
	delete(f, "IndexId")
	delete(f, "QueryData")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGAccessAnalysisLineChartRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGAccessAnalysisLineChartResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*ReportDataResult `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGAccessAnalysisLineChartResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGAccessAnalysisLineChartResponseParams `json:"Response"`
}

func (r *DescribeMNGAccessAnalysisLineChartResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGAccessAnalysisLineChartResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGAccessAnalysisOverviewRequestParams struct {
	// Start time.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time.
	TimeEnd *uint64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	ProdData *int64 `json:"ProdData,omitnil,omitempty" name:"ProdData"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

type DescribeMNGAccessAnalysisOverviewRequest struct {
	*tchttp.BaseRequest
	
	// Start time.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time.
	TimeEnd *uint64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	ProdData *int64 `json:"ProdData,omitnil,omitempty" name:"ProdData"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

func (r *DescribeMNGAccessAnalysisOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGAccessAnalysisOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "TimeEnd")
	delete(f, "ProdData")
	delete(f, "Platform")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGAccessAnalysisOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGAccessAnalysisOverviewResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *AccessAnalysisOverview `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGAccessAnalysisOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGAccessAnalysisOverviewResponseParams `json:"Response"`
}

func (r *DescribeMNGAccessAnalysisOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGAccessAnalysisOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGActiveUserRealTimeStatisticsRequestParams struct {
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Fixed value: mnp_data_analysis.
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// IndexId.
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// Input parameter base64 string: {"Platform":0,"DataType":"1","BeginDate":"20251125","EndDate":"20251125"}.
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`
}

type DescribeMNGActiveUserRealTimeStatisticsRequest struct {
	*tchttp.BaseRequest
	
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Fixed value: mnp_data_analysis.
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// IndexId.
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// Input parameter base64 string: {"Platform":0,"DataType":"1","BeginDate":"20251125","EndDate":"20251125"}.
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`
}

func (r *DescribeMNGActiveUserRealTimeStatisticsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGActiveUserRealTimeStatisticsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "ReportId")
	delete(f, "IndexId")
	delete(f, "QueryData")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGActiveUserRealTimeStatisticsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGActiveUserRealTimeStatisticsResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*ReportDataResult `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGActiveUserRealTimeStatisticsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGActiveUserRealTimeStatisticsResponseParams `json:"Response"`
}

func (r *DescribeMNGActiveUserRealTimeStatisticsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGActiveUserRealTimeStatisticsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGAdvertisingDetailRequestParams struct {
	// Start time in YYYYMMDD format.
	TimeBegin *string `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time in YYYYMMDD format.
	TimeEnd *string `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Ad unit type. Valid values: 1: Banner; 2: Rewarded.
	AdUnitType *string `json:"AdUnitType,omitnil,omitempty" name:"AdUnitType"`

	// Operating system. Valid values: 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

type DescribeMNGAdvertisingDetailRequest struct {
	*tchttp.BaseRequest
	
	// Start time in YYYYMMDD format.
	TimeBegin *string `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time in YYYYMMDD format.
	TimeEnd *string `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Ad unit type. Valid values: 1: Banner; 2: Rewarded.
	AdUnitType *string `json:"AdUnitType,omitnil,omitempty" name:"AdUnitType"`

	// Operating system. Valid values: 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

func (r *DescribeMNGAdvertisingDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGAdvertisingDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "TimeEnd")
	delete(f, "AdUnitType")
	delete(f, "Platform")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGAdvertisingDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGAdvertisingDetailResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*OverviewDetail `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGAdvertisingDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGAdvertisingDetailResponseParams `json:"Response"`
}

func (r *DescribeMNGAdvertisingDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGAdvertisingDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGAdvertisingLineChartRequestParams struct {
	// Start time in YYYYMMDD format.
	TimeBegin *string `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time in YYYYMMDD format.
	TimeEnd *string `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Ad unit type. Valid values: 1: Banner; 2: Rewarded.
	AdUnitType *string `json:"AdUnitType,omitnil,omitempty" name:"AdUnitType"`

	// Operating system. Valid values: 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

type DescribeMNGAdvertisingLineChartRequest struct {
	*tchttp.BaseRequest
	
	// Start time in YYYYMMDD format.
	TimeBegin *string `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time in YYYYMMDD format.
	TimeEnd *string `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Ad unit type. Valid values: 1: Banner; 2: Rewarded.
	AdUnitType *string `json:"AdUnitType,omitnil,omitempty" name:"AdUnitType"`

	// Operating system. Valid values: 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

func (r *DescribeMNGAdvertisingLineChartRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGAdvertisingLineChartRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "TimeEnd")
	delete(f, "AdUnitType")
	delete(f, "Platform")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGAdvertisingLineChartRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGAdvertisingLineChartResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *AdTrendChart `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGAdvertisingLineChartResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGAdvertisingLineChartResponseParams `json:"Response"`
}

func (r *DescribeMNGAdvertisingLineChartResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGAdvertisingLineChartResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGAdvertisingOverviewRequestParams struct {
	// Start time in YYYYMMDD format.
	TimeBegin *string `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time in YYYYMMDD format.
	TimeEnd *string `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Ad unit type. Valid values: 1: Banner; 2: Rewarded.
	AdUnitType *string `json:"AdUnitType,omitnil,omitempty" name:"AdUnitType"`

	// Operating system. Valid values: 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

type DescribeMNGAdvertisingOverviewRequest struct {
	*tchttp.BaseRequest
	
	// Start time in YYYYMMDD format.
	TimeBegin *string `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time in YYYYMMDD format.
	TimeEnd *string `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Ad unit type. Valid values: 1: Banner; 2: Rewarded.
	AdUnitType *string `json:"AdUnitType,omitnil,omitempty" name:"AdUnitType"`

	// Operating system. Valid values: 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

func (r *DescribeMNGAdvertisingOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGAdvertisingOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "TimeEnd")
	delete(f, "AdUnitType")
	delete(f, "Platform")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGAdvertisingOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGAdvertisingOverviewResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *AnalysisAdvertOverview `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGAdvertisingOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGAdvertisingOverviewResponseParams `json:"Response"`
}

func (r *DescribeMNGAdvertisingOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGAdvertisingOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGAllStageVersionsRequestParams struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNGAllStageVersionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNGAllStageVersionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGAllStageVersionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGAllStageVersionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGAllStageVersionsResp struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini game version ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>Mini game name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini game icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini game category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Mini game introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Mini game description.</p>
	MNPDesc *string `json:"MNPDesc,omitnil,omitempty" name:"MNPDesc"`

	// <p>Creator.</p>
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Mini game version.</p>
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`

	// <p>Version feature introduction.</p>
	MNPVersionIntro *string `json:"MNPVersionIntro,omitnil,omitempty" name:"MNPVersionIntro"`

	// <p>Stage: Develop, preview, available.</p>
	Phase *string `json:"Phase,omitnil,omitempty" name:"Phase"`

	// <p>Approval status. Valid values: 0: Pending; 1: Processing; 2: Rejected; 3: Approved; 4: Cancelled.</p>
	ApprovalStatus *int64 `json:"ApprovalStatus,omitnil,omitempty" name:"ApprovalStatus"`

	// <p>Approval number.</p>
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// <p>Whether this is a preview. Valid values: 0: No; 1: Yes.</p>
	ShowCase *int64 `json:"ShowCase,omitnil,omitempty" name:"ShowCase"`

	// <p>Rollback version number.</p>
	RollbackVersion *int64 `json:"RollbackVersion,omitnil,omitempty" name:"RollbackVersion"`

	// <p>Available status.</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Current version approval status. Valid values: 0: Pending; 1: Processing; 2: Rejected; 3: Approved; 4: Cancelled.</p>
	VersionCurrentStatus *int64 `json:"VersionCurrentStatus,omitnil,omitempty" name:"VersionCurrentStatus"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItem `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`
}

// Predefined struct for user
type DescribeMNGAllStageVersionsResponseParams struct {
	// <p>Response data.</p>
	Data []*DescribeMNGAllStageVersionsResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGAllStageVersionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGAllStageVersionsResponseParams `json:"Response"`
}

func (r *DescribeMNGAllStageVersionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGAllStageVersionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGAppSecretRequestParams struct {
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNGAppSecretRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNGAppSecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGAppSecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGAppSecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGAppSecretResp struct {
	// <p>Mini game secret key status. Valid values: 0: Not generated; 1: Active; 2: Frozen.</p>
	SecretStatus *int64 `json:"SecretStatus,omitnil,omitempty" name:"SecretStatus"`

	// <p>Public service URL that developers need to access when integrating login, payment, and subscription message features.</p>
	OpenServerURL *string `json:"OpenServerURL,omitnil,omitempty" name:"OpenServerURL"`
}

// Predefined struct for user
type DescribeMNGAppSecretResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *DescribeMNGAppSecretResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGAppSecretResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGAppSecretResponseParams `json:"Response"`
}

func (r *DescribeMNGAppSecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGAppSecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGAuditDetailAppAuditInfo struct {
	// <p>Approval number.</p>
	AuditNo *string `json:"AuditNo,omitnil,omitempty" name:"AuditNo"`

	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Superapp name.</p>
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// <p>Superapp icon.</p>
	ApplicationLogo *string `json:"ApplicationLogo,omitnil,omitempty" name:"ApplicationLogo"`

	// <p>Approver.</p>
	AuditUser *string `json:"AuditUser,omitnil,omitempty" name:"AuditUser"`

	// <p>Approval time.</p>
	AuditTime *string `json:"AuditTime,omitnil,omitempty" name:"AuditTime"`

	// <p>Approval status. Valid values: 0: Pending; 1: Processing; 2: Rejected; 3: Approved; 4: Cancelled.</p>
	AuditStatus *int64 `json:"AuditStatus,omitnil,omitempty" name:"AuditStatus"`

	// <p>Approval note.</p>
	AuditNote *string `json:"AuditNote,omitnil,omitempty" name:"AuditNote"`

	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Team name.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`
}

type DescribeMNGAuditListAppInfoResp struct {
	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Superapp icon</p>
	ApplicationIcon *string `json:"ApplicationIcon,omitnil,omitempty" name:"ApplicationIcon"`

	// <p>Superapp name.</p>
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`
}

// Predefined struct for user
type DescribeMNGCategoryRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNGCategoryRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNGCategoryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGCategoryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGCategoryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGCategoryResponseParams struct {
	// <p>Response data.</p>
	Data []*MNGTypeDefine `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGCategoryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGCategoryResponseParams `json:"Response"`
}

func (r *DescribeMNGCategoryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGCategoryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGDomainACLRequestParams struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNGDomainACLRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNGDomainACLRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGDomainACLRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGDomainACLRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGDomainACLResponseParams struct {
	// <p>Response data.</p>
	Data []*DescribeMNGDomainInfoResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGDomainACLResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGDomainACLResponseParams `json:"Response"`
}

func (r *DescribeMNGDomainACLResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGDomainACLResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGDomainInfoResp struct {
	// <p>Multiple domains concatenated with semicolons (;).</p>
	DomainUrl *string `json:"DomainUrl,omitnil,omitempty" name:"DomainUrl"`

	// <p>Domain type. Valid values: 1: Requests domain; 2: web-view domain.</p>
	DomainType *int64 `json:"DomainType,omitnil,omitempty" name:"DomainType"`
}

type DescribeMNGListData struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini game icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini game name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Team name.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// <p>Mini game category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Mini game available status. Valid values: 1: Available; 2: Not available.</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Mini game introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Creator.</p>
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Last modifier.</p>
	UpdateUser *string `json:"UpdateUser,omitnil,omitempty" name:"UpdateUser"`

	// <p>Last modified time.</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>Superapp name.</p>
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// <p>Binding effective status for the superapp. Valid values: 1: Not effective; 2: Effective.</p>
	EffectStatus *int64 `json:"EffectStatus,omitnil,omitempty" name:"EffectStatus"`

	// <p>Effective mini game version ID bound to the superapp.</p>
	EffectMNPVersionId *int64 `json:"EffectMNPVersionId,omitnil,omitempty" name:"EffectMNPVersionId"`

	// <p>Effective mini game version number bound to the superapp. </p>
	EffectMNPVersion *string `json:"EffectMNPVersion,omitnil,omitempty" name:"EffectMNPVersion"`

	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Team type ID. Valid values: 1: Mini program team; 2: Superapp team; 3: Service provider team.</p>
	TeamTypeId *int64 `json:"TeamTypeId,omitnil,omitempty" name:"TeamTypeId"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItem `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`
}

// Predefined struct for user
type DescribeMNGListRequestParams struct {
	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Number of entries per page.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>The search keyword (mini game name).</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`
}

type DescribeMNGListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Number of entries per page.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>The search keyword (mini game name).</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`
}

func (r *DescribeMNGListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PlatformId")
	delete(f, "Keyword")
	delete(f, "TeamId")
	delete(f, "ApplicationId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGListResp struct {
	// <p>Total number of entries.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>List data.</p>
	DataList []*DescribeMNGListData `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeMNGListResponseParams struct {
	// <p>Response data.</p>
	Data *DescribeMNGListResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGListResponseParams `json:"Response"`
}

func (r *DescribeMNGListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGMAUDataDetailRequestParams struct {
	// Type.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Mini program appid. If not empty, results are filtered by mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program team ID.
	MNPTeamId *int64 `json:"MNPTeamId,omitnil,omitempty" name:"MNPTeamId"`
}

type DescribeMNGMAUDataDetailRequest struct {
	*tchttp.BaseRequest
	
	// Type.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Mini program appid. If not empty, results are filtered by mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program team ID.
	MNPTeamId *int64 `json:"MNPTeamId,omitnil,omitempty" name:"MNPTeamId"`
}

func (r *DescribeMNGMAUDataDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGMAUDataDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DataType")
	delete(f, "PlatformId")
	delete(f, "ApplicationId")
	delete(f, "MNPId")
	delete(f, "MNPTeamId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGMAUDataDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGMAUDataDetailResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*MAUDetail `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGMAUDataDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGMAUDataDetailResponseParams `json:"Response"`
}

func (r *DescribeMNGMAUDataDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGMAUDataDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGMAULineChartRequestParams struct {
	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Mini program appid. If not empty, results are filtered by mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program team ID.
	MNPTeamId *int64 `json:"MNPTeamId,omitnil,omitempty" name:"MNPTeamId"`
}

type DescribeMNGMAULineChartRequest struct {
	*tchttp.BaseRequest
	
	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Mini program appid. If not empty, results are filtered by mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program team ID.
	MNPTeamId *int64 `json:"MNPTeamId,omitnil,omitempty" name:"MNPTeamId"`
}

func (r *DescribeMNGMAULineChartRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGMAULineChartRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DataType")
	delete(f, "PlatformId")
	delete(f, "ApplicationId")
	delete(f, "MNPId")
	delete(f, "MNPTeamId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGMAULineChartRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGMAULineChartResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*MNGMAULineChartData `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGMAULineChartResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGMAULineChartResponseParams `json:"Response"`
}

func (r *DescribeMNGMAULineChartResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGMAULineChartResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGMAUMonthlyComparisonMetricCardRequestParams struct {
	// Start time in YYYYMMDD format.
	SourceMonth *int64 `json:"SourceMonth,omitnil,omitempty" name:"SourceMonth"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time in YYYYMMDD format.
	TargetMonth *int64 `json:"TargetMonth,omitnil,omitempty" name:"TargetMonth"`

	// Superapp ID prefixed with "app".
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Mini program appid. If not empty, results are filtered by mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program team ID. If not empty, results are filtered by mini program team ID.
	MNPTeamId *int64 `json:"MNPTeamId,omitnil,omitempty" name:"MNPTeamId"`
}

type DescribeMNGMAUMonthlyComparisonMetricCardRequest struct {
	*tchttp.BaseRequest
	
	// Start time in YYYYMMDD format.
	SourceMonth *int64 `json:"SourceMonth,omitnil,omitempty" name:"SourceMonth"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time in YYYYMMDD format.
	TargetMonth *int64 `json:"TargetMonth,omitnil,omitempty" name:"TargetMonth"`

	// Superapp ID prefixed with "app".
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Mini program appid. If not empty, results are filtered by mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program team ID. If not empty, results are filtered by mini program team ID.
	MNPTeamId *int64 `json:"MNPTeamId,omitnil,omitempty" name:"MNPTeamId"`
}

func (r *DescribeMNGMAUMonthlyComparisonMetricCardRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGMAUMonthlyComparisonMetricCardRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SourceMonth")
	delete(f, "DataType")
	delete(f, "PlatformId")
	delete(f, "TargetMonth")
	delete(f, "ApplicationId")
	delete(f, "MNPId")
	delete(f, "MNPTeamId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGMAUMonthlyComparisonMetricCardRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGMAUMonthlyComparisonMetricCardResponseParams struct {
	// Response data.
	Data *MAUIndicatorCard `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGMAUMonthlyComparisonMetricCardResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGMAUMonthlyComparisonMetricCardResponseParams `json:"Response"`
}

func (r *DescribeMNGMAUMonthlyComparisonMetricCardResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGMAUMonthlyComparisonMetricCardResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGManagerDetailData struct {
	// <p>Mini game category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini game name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini game icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini game introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Mini game description.</p>
	MNPDesc *string `json:"MNPDesc,omitnil,omitempty" name:"MNPDesc"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Creator.</p>
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// Access status. Valid values: 1: Not connected; 2: Connected. 
	AccessStatus *int64 `json:"AccessStatus,omitnil,omitempty" name:"AccessStatus"`

	// <p>Team name.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Mini game available status. Valid values: 1: Available; 2: Not available.</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Mini game information in multiple languages.</p>
	I18nList []*MNPDetailI18nVO `json:"I18nList,omitnil,omitempty" name:"I18nList"`

	// <p>Team type ID. Valid values: 1: Mini program team; 2: Superapp team; 3: Service provider team.</p>
	TeamTypeId *int64 `json:"TeamTypeId,omitnil,omitempty" name:"TeamTypeId"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItem `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`

	// <p>Merchant ID information bound to the team to which this mini program belongs.</p>
	MerchantId *string `json:"MerchantId,omitnil,omitempty" name:"MerchantId"`
}

// Predefined struct for user
type DescribeMNGOfflinePackageURLRequestParams struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNGOfflinePackageURLRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNGOfflinePackageURLRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGOfflinePackageURLRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGOfflinePackageURLRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGOfflinePackageURLResponseParams struct {
	// <p>Response data.</p>
	Data *StringData `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGOfflinePackageURLResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGOfflinePackageURLResponseParams `json:"Response"`
}

func (r *DescribeMNGOfflinePackageURLResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGOfflinePackageURLResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGPaymentLineChartRequestParams struct {
	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Fixed value: payment_data_analysis.
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// Valid values:
	// mng_paid_amount: Virtual payment amount,
	// paid_user_num: Number of paying users,
	// new_paid_user_num: Number of new paying users,
	// new_paid_user_amount: Revenue from new paying users,
	// new_paid_user_ratio: Percentage of new users who made payments,
	// arppu: Average revenue per paying user (ARPPU),
	// mng_refund_num: Number of refund orders
	// mng_refund_amount: Refund amount.
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// Input parameter base64 string: {"Platform":0,"MnpId":"mgcp5xc2yzw8aixv","BeginDate":20251028,"EndDate":20251126,"DataType":"1","PaymentType":2}.
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`
}

type DescribeMNGPaymentLineChartRequest struct {
	*tchttp.BaseRequest
	
	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Fixed value: payment_data_analysis.
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// Valid values:
	// mng_paid_amount: Virtual payment amount,
	// paid_user_num: Number of paying users,
	// new_paid_user_num: Number of new paying users,
	// new_paid_user_amount: Revenue from new paying users,
	// new_paid_user_ratio: Percentage of new users who made payments,
	// arppu: Average revenue per paying user (ARPPU),
	// mng_refund_num: Number of refund orders
	// mng_refund_amount: Refund amount.
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// Input parameter base64 string: {"Platform":0,"MnpId":"mgcp5xc2yzw8aixv","BeginDate":20251028,"EndDate":20251126,"DataType":"1","PaymentType":2}.
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`
}

func (r *DescribeMNGPaymentLineChartRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGPaymentLineChartRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "ReportId")
	delete(f, "IndexId")
	delete(f, "QueryData")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGPaymentLineChartRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGPaymentLineChartResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*ReportDataResult `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGPaymentLineChartResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGPaymentLineChartResponseParams `json:"Response"`
}

func (r *DescribeMNGPaymentLineChartResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGPaymentLineChartResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGPaymentOverviewRequestParams struct {
	// Start time.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// End time.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

type DescribeMNGPaymentOverviewRequest struct {
	*tchttp.BaseRequest
	
	// Start time.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// End time.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

func (r *DescribeMNGPaymentOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGPaymentOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "DataType")
	delete(f, "TimeEnd")
	delete(f, "Platform")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGPaymentOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGPaymentOverviewResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *MNGPaymentOverview `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGPaymentOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGPaymentOverviewResponseParams `json:"Response"`
}

func (r *DescribeMNGPaymentOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGPaymentOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGPaymentReportDetailRequestParams struct {
	// Start time.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// End time.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

type DescribeMNGPaymentReportDetailRequest struct {
	*tchttp.BaseRequest
	
	// Start time.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// End time.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

func (r *DescribeMNGPaymentReportDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGPaymentReportDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "DataType")
	delete(f, "TimeEnd")
	delete(f, "Platform")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGPaymentReportDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGPaymentReportDetailResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*MNGPaymentOverview `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGPaymentReportDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGPaymentReportDetailResponseParams `json:"Response"`
}

func (r *DescribeMNGPaymentReportDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGPaymentReportDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGPaymentRetentionAnalysisRequestParams struct {
	// Start time in YYYYMMDD format.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// End time in YYYYMMDD format.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Platform type. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

type DescribeMNGPaymentRetentionAnalysisRequest struct {
	*tchttp.BaseRequest
	
	// Start time in YYYYMMDD format.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// End time in YYYYMMDD format.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Platform type. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

func (r *DescribeMNGPaymentRetentionAnalysisRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGPaymentRetentionAnalysisRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "DataType")
	delete(f, "TimeEnd")
	delete(f, "Platform")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGPaymentRetentionAnalysisRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGPaymentRetentionAnalysisResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*PaymentActiveRetention `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGPaymentRetentionAnalysisResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGPaymentRetentionAnalysisResponseParams `json:"Response"`
}

func (r *DescribeMNGPaymentRetentionAnalysisResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGPaymentRetentionAnalysisResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGPreviewRequestParams struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini game version ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNGPreviewRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini game version ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNGPreviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGPreviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "MNPVersionId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGPreviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGPreviewResp struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini game name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini game description.</p>
	MNPDesc *string `json:"MNPDesc,omitnil,omitempty" name:"MNPDesc"`

	// <p>Mini game version.</p>
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`

	// <p>Mini game version description.</p>
	MNPVersionIntro *string `json:"MNPVersionIntro,omitnil,omitempty" name:"MNPVersionIntro"`

	// <p>Mini game version QR code URL.</p>
	QRCodeUrl *string `json:"QRCodeUrl,omitnil,omitempty" name:"QRCodeUrl"`

	// <p>Preview path.</p>
	PreviewEntrancePath *string `json:"PreviewEntrancePath,omitnil,omitempty" name:"PreviewEntrancePath"`

	// <p>Information encoded in the QR code.</p>
	QRCodeContent *string `json:"QRCodeContent,omitnil,omitempty" name:"QRCodeContent"`
}

// Predefined struct for user
type DescribeMNGPreviewResponseParams struct {
	// <p>Response data.</p>
	Data *DescribeMNGPreviewResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGPreviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGPreviewResponseParams `json:"Response"`
}

func (r *DescribeMNGPreviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGPreviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGReleasedVersionHistoryRequestParams struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNGReleasedVersionHistoryRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNGReleasedVersionHistoryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGReleasedVersionHistoryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGReleasedVersionHistoryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGReleasedVersionHistoryResponseParams struct {
	// <p>Response data.</p>
	Data *DescribeMNGRevertOnlineVersionPageResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGReleasedVersionHistoryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGReleasedVersionHistoryResponseParams `json:"Response"`
}

func (r *DescribeMNGReleasedVersionHistoryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGReleasedVersionHistoryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGRequestParams struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNGRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNGRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGResponseParams struct {
	// <p>Response data.</p>
	Data *DescribeMNGManagerDetailData `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGResponseParams `json:"Response"`
}

func (r *DescribeMNGResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGRetentionDataRequestParams struct {
	// Start time.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// End time.
	TimeEnd *uint64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

type DescribeMNGRetentionDataRequest struct {
	*tchttp.BaseRequest
	
	// Start time.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// End time.
	TimeEnd *uint64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

func (r *DescribeMNGRetentionDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGRetentionDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "DataType")
	delete(f, "TimeEnd")
	delete(f, "Platform")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGRetentionDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGRetentionDataResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*RetentionData `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGRetentionDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGRetentionDataResponseParams `json:"Response"`
}

func (r *DescribeMNGRetentionDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGRetentionDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGRevertOnlineVersionPageResp struct {
	// <p>Total number of entries.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>List data.</p>
	DataList []*QueryMNGOnlineVersionResp `json:"DataList,omitnil,omitempty" name:"DataList"`
}

type DescribeMNGSensitiveAPIPermissionApprovalData struct {
	// <p>API ID.</p>
	APIId *string `json:"APIId,omitnil,omitempty" name:"APIId"`

	// <p>API method.</p>
	APIMethod *string `json:"APIMethod,omitnil,omitempty" name:"APIMethod"`

	// <p>Reason for request.</p>
	ApplyReason *string `json:"ApplyReason,omitnil,omitempty" name:"ApplyReason"`

	// <p>Reason for rejection.</p>
	RejectReason *string `json:"RejectReason,omitnil,omitempty" name:"RejectReason"`

	// <p>Approval status. Valid values: 20: Rejected; 30: Approved.</p>
	ApprovalStatus *int64 `json:"ApprovalStatus,omitnil,omitempty" name:"ApprovalStatus"`

	// <p>API feature description.</p>
	APIDesc *string `json:"APIDesc,omitnil,omitempty" name:"APIDesc"`

	// <p>API type. Valid values: 1: System; 2: Custom.</p>
	APIType *int64 `json:"APIType,omitnil,omitempty" name:"APIType"`
}

// Predefined struct for user
type DescribeMNGSensitiveAPIPermissionApprovalRequestParams struct {
	// <p>Approval number.</p>
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNGSensitiveAPIPermissionApprovalRequest struct {
	*tchttp.BaseRequest
	
	// <p>Approval number.</p>
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNGSensitiveAPIPermissionApprovalRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGSensitiveAPIPermissionApprovalRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApprovalNo")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGSensitiveAPIPermissionApprovalRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGSensitiveAPIPermissionApprovalResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *DescribeMNGSensitiveAPIPermissionApprovalData `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGSensitiveAPIPermissionApprovalResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGSensitiveAPIPermissionApprovalResponseParams `json:"Response"`
}

func (r *DescribeMNGSensitiveAPIPermissionApprovalResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGSensitiveAPIPermissionApprovalResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGSensitiveAPIPermissionListData struct {
	// <p>API ID.</p>
	APIId *string `json:"APIId,omitnil,omitempty" name:"APIId"`

	// <p>API name.</p>
	APIName *string `json:"APIName,omitnil,omitempty" name:"APIName"`

	// <p>API method.</p>
	APIMethod *string `json:"APIMethod,omitnil,omitempty" name:"APIMethod"`

	// <p>API status.</p>
	APIStatus *int64 `json:"APIStatus,omitnil,omitempty" name:"APIStatus"`

	// <p>API request status.</p>
	APIApplyStatus *int64 `json:"APIApplyStatus,omitnil,omitempty" name:"APIApplyStatus"`

	// <p>Reason for rejection.</p>
	RejectReason *string `json:"RejectReason,omitnil,omitempty" name:"RejectReason"`

	// <p>Approval number.</p>
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Superapp icon.</p>
	ApplicationIcon *string `json:"ApplicationIcon,omitnil,omitempty" name:"ApplicationIcon"`

	// <p>Superapp name.</p>
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// <p>API type. Valid values: 1: System; 2: Custom.</p>
	APIType *int64 `json:"APIType,omitnil,omitempty" name:"APIType"`

	// <p>API feature description.</p>
	APIDesc *string `json:"APIDesc,omitnil,omitempty" name:"APIDesc"`
}

// Predefined struct for user
type DescribeMNGSensitiveAPIPermissionListRequestParams struct {
	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Number of entries per page.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Search keyword (API name).</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

type DescribeMNGSensitiveAPIPermissionListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Number of entries per page.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Search keyword (API name).</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

func (r *DescribeMNGSensitiveAPIPermissionListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGSensitiveAPIPermissionListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "ApplicationId")
	delete(f, "Keyword")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGSensitiveAPIPermissionListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGSensitiveAPIPermissionListResp struct {
	// <p>Total number of entries.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>List data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	DataList []*DescribeMNGSensitiveAPIPermissionListData `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeMNGSensitiveAPIPermissionListResponseParams struct {
	// <p>Response data.</p>
	Data *DescribeMNGSensitiveAPIPermissionListResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGSensitiveAPIPermissionListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGSensitiveAPIPermissionListResponseParams `json:"Response"`
}

func (r *DescribeMNGSensitiveAPIPermissionListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGSensitiveAPIPermissionListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGSubscribeMessageTemplateDetailResp struct {
	// <p>Creator.</p>
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Scenario description.</p>
	ScenarioDescription *string `json:"ScenarioDescription,omitnil,omitempty" name:"ScenarioDescription"`

	// <p>Subscription message template information.</p>
	TemplateInfo *MNGSubscribeMessageTemplateDetailResp `json:"TemplateInfo,omitnil,omitempty" name:"TemplateInfo"`
}

type DescribeMNGSubscribeMessageTemplateInfoResp struct {
	// <p>Subscription message template title.</p>
	TemplateTitle *string `json:"TemplateTitle,omitnil,omitempty" name:"TemplateTitle"`

	// <p>Subscription message template title in multiple languages.</p>
	TemplateTitleI18nList []*I18nItem `json:"TemplateTitleI18nList,omitnil,omitempty" name:"TemplateTitleI18nList"`

	// <p>Default language.</p>
	DefaultLang *string `json:"DefaultLang,omitnil,omitempty" name:"DefaultLang"`

	// <p>Supported languages.</p>
	SupportLang []*string `json:"SupportLang,omitnil,omitempty" name:"SupportLang"`

	// <p>Subscription message template ID.</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>Subscription message template keywords.</p>
	Keywords *string `json:"Keywords,omitnil,omitempty" name:"Keywords"`

	// <p>Subscription message template keyword in multiple languages.</p>
	KeywordI18nList []*SubscribeMessageTemplateLibraryKeywordI18nInfoResp `json:"KeywordI18nList,omitnil,omitempty" name:"KeywordI18nList"`

	// <p>Subscription message template type. Valid values: 2: One-time message; 3: Long-term subscription message.</p>
	TemplateType *int64 `json:"TemplateType,omitnil,omitempty" name:"TemplateType"`

	// <p>Creator.</p>
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Status. Valid values: 1: Active.</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type DescribeMNGSubscribeMessageTemplateLibraryInfoResp struct {
	// <p>Subscription message template library title.</p>
	TemplateTitle *string `json:"TemplateTitle,omitnil,omitempty" name:"TemplateTitle"`

	// <p>Subscription message template library title in multiple languages.</p>
	TemplateTitleI18nList []*I18nItem `json:"TemplateTitleI18nList,omitnil,omitempty" name:"TemplateTitleI18nList"`

	// <p>Subscription message template library default language.</p>
	DefaultLang *string `json:"DefaultLang,omitnil,omitempty" name:"DefaultLang"`

	// <p>Subscription message template library supported languages.</p>
	SupportLang *string `json:"SupportLang,omitnil,omitempty" name:"SupportLang"`

	// <p>Subscription message template library keywords.</p>
	Keywords *string `json:"Keywords,omitnil,omitempty" name:"Keywords"`

	// <p>Subscription message template library keyword in multiple languages.</p>
	KeywordI18nList []*SubscribeMessageTemplateLibraryKeywordI18nInfoResp `json:"KeywordI18nList,omitnil,omitempty" name:"KeywordI18nList"`

	// <p>Subscription message template library description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Subscription message template library ID.</p>
	TemplateLibraryId *string `json:"TemplateLibraryId,omitnil,omitempty" name:"TemplateLibraryId"`

	// <p>Template type. Valid values: 2: One-time message; 3: Long-term subscription message.</p>
	TemplateType *int64 `json:"TemplateType,omitnil,omitempty" name:"TemplateType"`
}

type DescribeMNGSubscribeMessageTemplateLibraryKeywordData struct {
	// <p>Subscription message template library keyword ID.</p>
	KeywordId *string `json:"KeywordId,omitnil,omitempty" name:"KeywordId"`

	// <p>Subscription message template library keyword.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Subscription message template library keyword type.</p>
	KeywordType *string `json:"KeywordType,omitnil,omitempty" name:"KeywordType"`

	// <p>Subscription message template library keyword default value.</p>
	DefaultValue *string `json:"DefaultValue,omitnil,omitempty" name:"DefaultValue"`

	// <p>Subscription message template library keyword multilingual list.</p>
	KeywordList []*I18nItem `json:"KeywordList,omitnil,omitempty" name:"KeywordList"`

	// <p>Subscription message template library keywords in multiple languages.</p>
	DefaultValueList []*I18nItem `json:"DefaultValueList,omitnil,omitempty" name:"DefaultValueList"`
}

type DescribeMNGSubscribeMessageTemplateLibraryKeywordInfoResp struct {
	// <p>Subscription message template library keyword ID.</p>
	KeywordId *string `json:"KeywordId,omitnil,omitempty" name:"KeywordId"`

	// <p>Subscription message template library keywords.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Subscription message template library keyword type.</p>
	KeywordType *string `json:"KeywordType,omitnil,omitempty" name:"KeywordType"`

	// <p>Subscription message template library keyword default value.</p>
	DefaultValue *string `json:"DefaultValue,omitnil,omitempty" name:"DefaultValue"`

	// <p>Subscription message template library keyword in multiple languages.</p>
	KeywordList []*I18nItem `json:"KeywordList,omitnil,omitempty" name:"KeywordList"`

	// <p>Subscription message template library keyword default value list.</p>
	DefaultValueList []*I18nItem `json:"DefaultValueList,omitnil,omitempty" name:"DefaultValueList"`
}

// Predefined struct for user
type DescribeMNGSubscribeMessageTemplateLibraryListRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Limit.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Query type. Valid values: 2: One-time message; 3: Long-term subscription message.</p>
	QueryType *int64 `json:"QueryType,omitnil,omitempty" name:"QueryType"`

	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Limit.</p>
	QueryStr *string `json:"QueryStr,omitnil,omitempty" name:"QueryStr"`
}

type DescribeMNGSubscribeMessageTemplateLibraryListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Limit.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Query type. Valid values: 2: One-time message; 3: Long-term subscription message.</p>
	QueryType *int64 `json:"QueryType,omitnil,omitempty" name:"QueryType"`

	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Limit.</p>
	QueryStr *string `json:"QueryStr,omitnil,omitempty" name:"QueryStr"`
}

func (r *DescribeMNGSubscribeMessageTemplateLibraryListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGSubscribeMessageTemplateLibraryListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "MNPId")
	delete(f, "Limit")
	delete(f, "QueryType")
	delete(f, "Offset")
	delete(f, "QueryStr")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGSubscribeMessageTemplateLibraryListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGSubscribeMessageTemplateLibraryListResp struct {
	// <p>Total count.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Subscription message template library data.</p>
	DataList []*DescribeMNGSubscribeMessageTemplateLibraryInfoResp `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeMNGSubscribeMessageTemplateLibraryListResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *DescribeMNGSubscribeMessageTemplateLibraryListResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGSubscribeMessageTemplateLibraryListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGSubscribeMessageTemplateLibraryListResponseParams `json:"Response"`
}

func (r *DescribeMNGSubscribeMessageTemplateLibraryListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGSubscribeMessageTemplateLibraryListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGSubscribeMessageTemplateLibraryRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Subscription message template library ID.</p>
	TemplateLibraryId *string `json:"TemplateLibraryId,omitnil,omitempty" name:"TemplateLibraryId"`
}

type DescribeMNGSubscribeMessageTemplateLibraryRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Subscription message template library ID.</p>
	TemplateLibraryId *string `json:"TemplateLibraryId,omitnil,omitempty" name:"TemplateLibraryId"`
}

func (r *DescribeMNGSubscribeMessageTemplateLibraryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGSubscribeMessageTemplateLibraryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "MNPId")
	delete(f, "TemplateLibraryId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGSubscribeMessageTemplateLibraryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGSubscribeMessageTemplateLibraryResp struct {
	// <p>Mini game name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini game icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Subscription message template title.</p>
	TemplateTitle *string `json:"TemplateTitle,omitnil,omitempty" name:"TemplateTitle"`

	// <p>Subscription message template title in multiple languages.</p>
	TitleList []*I18nItem `json:"TitleList,omitnil,omitempty" name:"TitleList"`

	// <p>Subscription message template default language.</p>
	DefaultLang *string `json:"DefaultLang,omitnil,omitempty" name:"DefaultLang"`

	// <p>Subscription message template supported languages.</p>
	SupportLang *string `json:"SupportLang,omitnil,omitempty" name:"SupportLang"`

	// <p>Subscription message template keyword list.</p>
	KeywordList []*DescribeMNGSubscribeMessageTemplateLibraryKeywordInfoResp `json:"KeywordList,omitnil,omitempty" name:"KeywordList"`

	// <p>Template type. Valid values: 2: One-time message; 3: Long-term subscription message.</p>
	TemplateType *int64 `json:"TemplateType,omitnil,omitempty" name:"TemplateType"`
}

// Predefined struct for user
type DescribeMNGSubscribeMessageTemplateLibraryResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *DescribeMNGSubscribeMessageTemplateLibraryResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGSubscribeMessageTemplateLibraryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGSubscribeMessageTemplateLibraryResponseParams `json:"Response"`
}

func (r *DescribeMNGSubscribeMessageTemplateLibraryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGSubscribeMessageTemplateLibraryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGSubscribeMessageTemplateListRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Limit.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeMNGSubscribeMessageTemplateListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Limit.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeMNGSubscribeMessageTemplateListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGSubscribeMessageTemplateListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "MNPId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGSubscribeMessageTemplateListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGSubscribeMessageTemplateListResp struct {
	// <p>Total count.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Subscription message template data.</p>
	DataList []*DescribeMNGSubscribeMessageTemplateInfoResp `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeMNGSubscribeMessageTemplateListResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *DescribeMNGSubscribeMessageTemplateListResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGSubscribeMessageTemplateListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGSubscribeMessageTemplateListResponseParams `json:"Response"`
}

func (r *DescribeMNGSubscribeMessageTemplateListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGSubscribeMessageTemplateListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGSubscribeMessageTemplateRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Subscription message template ID.</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

type DescribeMNGSubscribeMessageTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Subscription message template ID.</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

func (r *DescribeMNGSubscribeMessageTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGSubscribeMessageTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "MNPId")
	delete(f, "TemplateId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGSubscribeMessageTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGSubscribeMessageTemplateResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *DescribeMNGSubscribeMessageTemplateDetailResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGSubscribeMessageTemplateResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGSubscribeMessageTemplateResponseParams `json:"Response"`
}

func (r *DescribeMNGSubscribeMessageTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGSubscribeMessageTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGVersionAuditDetailRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Approval number.</p>
	AuditNo *string `json:"AuditNo,omitnil,omitempty" name:"AuditNo"`
}

type DescribeMNGVersionAuditDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Approval number.</p>
	AuditNo *string `json:"AuditNo,omitnil,omitempty" name:"AuditNo"`
}

func (r *DescribeMNGVersionAuditDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGVersionAuditDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "AuditNo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGVersionAuditDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGVersionAuditDetailResp struct {
	// <p>Approval number.</p>
	AuditNo *string `json:"AuditNo,omitnil,omitempty" name:"AuditNo"`

	// <p>Mini program or mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini program or mini game name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini program icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini program category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Mini program introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Mini program version.</p>
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`

	// <p>Mini program version introduction.</p>
	MNPVersionIntro *string `json:"MNPVersionIntro,omitnil,omitempty" name:"MNPVersionIntro"`

	// <p>Applicant.</p>
	ApplyUser *string `json:"ApplyUser,omitnil,omitempty" name:"ApplyUser"`

	// <p>Application time.</p>
	ApplyTime *string `json:"ApplyTime,omitnil,omitempty" name:"ApplyTime"`

	// <p>Approver.</p>
	AuditUser *string `json:"AuditUser,omitnil,omitempty" name:"AuditUser"`

	// <p>Creation time.</p>
	AuditTime *string `json:"AuditTime,omitnil,omitempty" name:"AuditTime"`

	// <p>Approval status. Valid values: 0: Pending; 1: Processing; 2: Rejected; 3: Approved; 4: Cancelled.</p>
	AuditStatus *int64 `json:"AuditStatus,omitnil,omitempty" name:"AuditStatus"`

	// <p>Number of associated superapps.</p>
	MNPRelAppCount *int64 `json:"MNPRelAppCount,omitnil,omitempty" name:"MNPRelAppCount"`

	// <p>Information encoded in the mini program QR code.</p>
	QRCodeContent *string `json:"QRCodeContent,omitnil,omitempty" name:"QRCodeContent"`

	// <p>Approval note.</p>
	AuditNote *string `json:"AuditNote,omitnil,omitempty" name:"AuditNote"`

	// <p>Mini program version ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItem `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`

	// <p>Superapp approval information.</p>
	AppAuditList []*DescribeMNGAuditDetailAppAuditInfo `json:"AppAuditList,omitnil,omitempty" name:"AppAuditList"`
}

// Predefined struct for user
type DescribeMNGVersionAuditDetailResponseParams struct {
	// <p>Response data.</p>
	Data *DescribeMNGVersionAuditDetailResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGVersionAuditDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGVersionAuditDetailResponseParams `json:"Response"`
}

func (r *DescribeMNGVersionAuditDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGVersionAuditDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGVersionAuditInfoResp struct {
	// <p>Approval number.</p>
	AuditNo *string `json:"AuditNo,omitnil,omitempty" name:"AuditNo"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini program name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini program icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini program category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Mini program version.</p>
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`

	// <p>Version description.</p>
	MNPVersionIntro *string `json:"MNPVersionIntro,omitnil,omitempty" name:"MNPVersionIntro"`

	// <p>Applicant.</p>
	ApplyUser *string `json:"ApplyUser,omitnil,omitempty" name:"ApplyUser"`

	// <p>Application time.</p>
	ApplyTime *string `json:"ApplyTime,omitnil,omitempty" name:"ApplyTime"`

	// <p>Approver.</p>
	AuditUser *string `json:"AuditUser,omitnil,omitempty" name:"AuditUser"`

	// <p>Approval time.</p>
	AuditTime *string `json:"AuditTime,omitnil,omitempty" name:"AuditTime"`

	// <p>Approval status. Valid values: 0: Pending; 1: Processing; 2: Rejected; 3: Approved; 4: Cancelled.</p>
	AuditStatus *int64 `json:"AuditStatus,omitnil,omitempty" name:"AuditStatus"`

	// <p>Number of associated superapps.</p>
	MNPRelAppCount *int64 `json:"MNPRelAppCount,omitnil,omitempty" name:"MNPRelAppCount"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItem `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`

	// <p>Superapp approval information.</p>
	AuditAppList []*DescribeMNGAuditListAppInfoResp `json:"AuditAppList,omitnil,omitempty" name:"AuditAppList"`

	// <p>Mini program version ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>Whether it is an auto approval. Valid values: 0 (No), 1 (Yes).</p>
	IsAutoAudit *int64 `json:"IsAutoAudit,omitnil,omitempty" name:"IsAutoAudit"`
}

// Predefined struct for user
type DescribeMNGVersionAuditListRequestParams struct {
	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Pagination count</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`
}

type DescribeMNGVersionAuditListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Pagination count</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`
}

func (r *DescribeMNGVersionAuditListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGVersionAuditListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PlatformId")
	delete(f, "MNPId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGVersionAuditListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGVersionAuditListResp struct {
	// <p>Total number of entries.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>List data.</p>
	DataList []*DescribeMNGVersionAuditInfoResp `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeMNGVersionAuditListResponseParams struct {
	// <p>Response data.</p>
	Data *DescribeMNGVersionAuditListResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGVersionAuditListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGVersionAuditListResponseParams `json:"Response"`
}

func (r *DescribeMNGVersionAuditListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGVersionAuditListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNGVersionRequestParams struct {
	// <p>Task ID returned by the CreateMNPVersion API.</p>
	BusinessId *string `json:"BusinessId,omitnil,omitempty" name:"BusinessId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>CICD ID</p>
	PipelineId *string `json:"PipelineId,omitnil,omitempty" name:"PipelineId"`
}

type DescribeMNGVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>Task ID returned by the CreateMNPVersion API.</p>
	BusinessId *string `json:"BusinessId,omitnil,omitempty" name:"BusinessId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>CICD ID</p>
	PipelineId *string `json:"PipelineId,omitnil,omitempty" name:"PipelineId"`
}

func (r *DescribeMNGVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BusinessId")
	delete(f, "PlatformId")
	delete(f, "PipelineId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNGVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNGVersionResp struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Task ID.</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>Task status. Valid values: 1: Pending; 20: Running; 30: Failed; 60: Succeeded.</p>
	TaskStatus *int64 `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// <p>Task status information.</p>
	TaskMsg *string `json:"TaskMsg,omitnil,omitempty" name:"TaskMsg"`

	// <p>Mini game version ID (returned upon successful compilation).</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>QR code expiration time.</p>
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>Version QR code.</p>
	QRCode *string `json:"QRCode,omitnil,omitempty" name:"QRCode"`

	// <p>Compilation package information.</p>
	SubPackageInfos []*MNPVersionSubPackageInfo `json:"SubPackageInfos,omitnil,omitempty" name:"SubPackageInfos"`
}

// Predefined struct for user
type DescribeMNGVersionResponseParams struct {
	// <p>Response data.</p>
	Data *DescribeMNGVersionResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNGVersionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNGVersionResponseParams `json:"Response"`
}

func (r *DescribeMNGVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNGVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPAccessAnalysisOverviewRequestParams struct {
	// Start time: 20251123.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time: 20251123.
	TimeEnd *uint64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	ProdData *int64 `json:"ProdData,omitnil,omitempty" name:"ProdData"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

type DescribeMNPAccessAnalysisOverviewRequest struct {
	*tchttp.BaseRequest
	
	// Start time: 20251123.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time: 20251123.
	TimeEnd *uint64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	ProdData *int64 `json:"ProdData,omitnil,omitempty" name:"ProdData"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

func (r *DescribeMNPAccessAnalysisOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPAccessAnalysisOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "TimeEnd")
	delete(f, "ProdData")
	delete(f, "Platform")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPAccessAnalysisOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPAccessAnalysisOverviewResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *AccessAnalysisOverview `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPAccessAnalysisOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPAccessAnalysisOverviewResponseParams `json:"Response"`
}

func (r *DescribeMNPAccessAnalysisOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPAccessAnalysisOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPActiveUserRealTimeStatisticsRequestParams struct {
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Fixed value: mnp_data_analysis.
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// IndexId 
	// realtime_pv_num or realtime_uv_num.
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// Input parameter base64 string: {"Platform":0,"DataType":"1","BeginDate":"20251125","EndDate":"20251125"}.
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`
}

type DescribeMNPActiveUserRealTimeStatisticsRequest struct {
	*tchttp.BaseRequest
	
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Fixed value: mnp_data_analysis.
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// IndexId 
	// realtime_pv_num or realtime_uv_num.
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// Input parameter base64 string: {"Platform":0,"DataType":"1","BeginDate":"20251125","EndDate":"20251125"}.
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`
}

func (r *DescribeMNPActiveUserRealTimeStatisticsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPActiveUserRealTimeStatisticsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "ReportId")
	delete(f, "IndexId")
	delete(f, "QueryData")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPActiveUserRealTimeStatisticsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPActiveUserRealTimeStatisticsResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*ReportDataResult `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPActiveUserRealTimeStatisticsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPActiveUserRealTimeStatisticsResponseParams `json:"Response"`
}

func (r *DescribeMNPActiveUserRealTimeStatisticsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPActiveUserRealTimeStatisticsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPAdvertisingDetailRequestParams struct {
	// Start time in YYYYMMDD format.
	TimeBegin *string `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time in YYYYMMDD format.
	TimeEnd *string `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`

	// Ad unit type. Valid values: 1: Banner; 2: Rewarded.
	AdUnitType *string `json:"AdUnitType,omitnil,omitempty" name:"AdUnitType"`
}

type DescribeMNPAdvertisingDetailRequest struct {
	*tchttp.BaseRequest
	
	// Start time in YYYYMMDD format.
	TimeBegin *string `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time in YYYYMMDD format.
	TimeEnd *string `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`

	// Ad unit type. Valid values: 1: Banner; 2: Rewarded.
	AdUnitType *string `json:"AdUnitType,omitnil,omitempty" name:"AdUnitType"`
}

func (r *DescribeMNPAdvertisingDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPAdvertisingDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "TimeEnd")
	delete(f, "Platform")
	delete(f, "AdUnitType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPAdvertisingDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPAdvertisingDetailResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*MAUDetailData `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPAdvertisingDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPAdvertisingDetailResponseParams `json:"Response"`
}

func (r *DescribeMNPAdvertisingDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPAdvertisingDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPAllStageVersionsRequestParams struct {
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNPAllStageVersionsRequest struct {
	*tchttp.BaseRequest
	
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNPAllStageVersionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPAllStageVersionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPAllStageVersionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPAllStageVersionsResponseParams struct {
	// Response data.
	Data []*DescribeMPAllStageVersionsResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPAllStageVersionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPAllStageVersionsResponseParams `json:"Response"`
}

func (r *DescribeMNPAllStageVersionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPAllStageVersionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPAppSecretRequestParams struct {
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNPAppSecretRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNPAppSecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPAppSecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPAppSecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPAppSecretResp struct {
	// <p>Mini program secret key status. Valid values: 0: Not generated; 1: Active; 2: Frozen; 3: Reset.</p>
	SecretStatus *int64 `json:"SecretStatus,omitnil,omitempty" name:"SecretStatus"`

	// <p>Public service URL that developers need to access when integrating login, payment, and subscription message features.</p>
	OpenServerURL *string `json:"OpenServerURL,omitnil,omitempty" name:"OpenServerURL"`
}

// Predefined struct for user
type DescribeMNPAppSecretResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *DescribeMNPAppSecretResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPAppSecretResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPAppSecretResponseParams `json:"Response"`
}

func (r *DescribeMNPAppSecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPAppSecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPApprovalListData struct {
	// <p>Approval number.</p>
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Approval status. Valid values: 0: Pending; 1: Processing; 2: Rejected; 3: Approved; 4: Cancelled.</p>
	ApprovalStatus *int64 `json:"ApprovalStatus,omitnil,omitempty" name:"ApprovalStatus"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini program version.</p>
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`

	// <p>Mini program version ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>Applicant.</p>
	ApplyUser *string `json:"ApplyUser,omitnil,omitempty" name:"ApplyUser"`

	// <p>Application time.</p>
	ApplyTime *string `json:"ApplyTime,omitnil,omitempty" name:"ApplyTime"`

	// <p>Mini program name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini program icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Superapp name.</p>
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// <p>Superapp icon.</p>
	ApplicationLogo *string `json:"ApplicationLogo,omitnil,omitempty" name:"ApplicationLogo"`

	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Team name.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// <p>Mini program approval QR code URL.</p>
	MNPQrCodeUrl *string `json:"MNPQrCodeUrl,omitnil,omitempty" name:"MNPQrCodeUrl"`

	// <p>Mini program category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Approver.</p>
	ApprovalUser *string `json:"ApprovalUser,omitnil,omitempty" name:"ApprovalUser"`

	// <p>Approval time.</p>
	ApprovalTime *string `json:"ApprovalTime,omitnil,omitempty" name:"ApprovalTime"`

	// <p>Approval note.</p>
	ApprovalNote *string `json:"ApprovalNote,omitnil,omitempty" name:"ApprovalNote"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItem `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`
}

// Predefined struct for user
type DescribeMNPApprovalListRequestParams struct {
	// Pagination offset.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Approval status. Valid values: 1: Processing; 2: Rejected; 3: Approved; 4: Cancelled.
	ApprovalStatusList []*int64 `json:"ApprovalStatusList,omitnil,omitempty" name:"ApprovalStatusList"`

	// Search keyword (mini program name).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

type DescribeMNPApprovalListRequest struct {
	*tchttp.BaseRequest
	
	// Pagination offset.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Approval status. Valid values: 1: Processing; 2: Rejected; 3: Approved; 4: Cancelled.
	ApprovalStatusList []*int64 `json:"ApprovalStatusList,omitnil,omitempty" name:"ApprovalStatusList"`

	// Search keyword (mini program name).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

func (r *DescribeMNPApprovalListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPApprovalListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PlatformId")
	delete(f, "ApprovalStatusList")
	delete(f, "Keyword")
	delete(f, "ApplicationId")
	delete(f, "TeamId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPApprovalListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPApprovalListResp struct {
	// Total number of entries.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// List data.
	DataList []*DescribeMNPApprovalListData `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeMNPApprovalListResponseParams struct {
	// Response data.
	Data *DescribeMNPApprovalListResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPApprovalListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPApprovalListResponseParams `json:"Response"`
}

func (r *DescribeMNPApprovalListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPApprovalListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPAuditDetailAppAuditInfo struct {
	// <p>Approval number.</p>
	AuditNo *string `json:"AuditNo,omitnil,omitempty" name:"AuditNo"`

	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Superapp name.</p>
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// <p>Superapp icon.</p>
	ApplicationLogo *string `json:"ApplicationLogo,omitnil,omitempty" name:"ApplicationLogo"`

	// <p>Approver.</p>
	AuditUser *string `json:"AuditUser,omitnil,omitempty" name:"AuditUser"`

	// <p>Creation time.</p>
	AuditTime *string `json:"AuditTime,omitnil,omitempty" name:"AuditTime"`

	// <p>Approval status. Valid values: 0: Pending; 1: Processing; 2: Rejected; 3: Approved; 4: Cancelled.</p>
	AuditStatus *int64 `json:"AuditStatus,omitnil,omitempty" name:"AuditStatus"`

	// <p>Approval note.</p>
	AuditNote *string `json:"AuditNote,omitnil,omitempty" name:"AuditNote"`

	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Team name.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`
}

type DescribeMNPAuditListAppInfoResp struct {
	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Superapp icon</p>
	ApplicationIcon *string `json:"ApplicationIcon,omitnil,omitempty" name:"ApplicationIcon"`

	// <p>Superapp name.</p>
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`
}

// Predefined struct for user
type DescribeMNPCategoryRequestParams struct {
	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNPCategoryRequest struct {
	*tchttp.BaseRequest
	
	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNPCategoryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPCategoryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPCategoryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPCategoryResponseParams struct {
	// Response data.
	Data []*MNPTypeDefine `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPCategoryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPCategoryResponseParams `json:"Response"`
}

func (r *DescribeMNPCategoryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPCategoryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPDomainACLRequestParams struct {
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNPDomainACLRequest struct {
	*tchttp.BaseRequest
	
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNPDomainACLRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPDomainACLRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPDomainACLRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPDomainACLResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*DescribeDomainInfoParam `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPDomainACLResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPDomainACLResponseParams `json:"Response"`
}

func (r *DescribeMNPDomainACLResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPDomainACLResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPListData struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini game icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini game name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Team name.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// <p>Mini game category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Mini game available status. Valid values: 1: Available; 2: Not available.</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Mini game introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Creator.</p>
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Last modifier.</p>
	UpdateUser *string `json:"UpdateUser,omitnil,omitempty" name:"UpdateUser"`

	// <p>Last modified time.</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>Superapp name.</p>
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// <p>Binding effective status for the superapp. Valid values: 1: Not effective; 2: Effective.</p>
	EffectStatus *int64 `json:"EffectStatus,omitnil,omitempty" name:"EffectStatus"`

	// <p>Effective mini program version ID bound to the superapp.</p>
	EffectMNPVersionId *int64 `json:"EffectMNPVersionId,omitnil,omitempty" name:"EffectMNPVersionId"`

	// <p>Effective mini program version number bound to the superapp.</p>
	EffectMNPVersion *string `json:"EffectMNPVersion,omitnil,omitempty" name:"EffectMNPVersion"`

	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Team type ID. Valid values: 1: Mini program team; 2: Superapp team; 3: Service provider team.</p>
	TeamTypeId *int64 `json:"TeamTypeId,omitnil,omitempty" name:"TeamTypeId"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItem `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`
}

// Predefined struct for user
type DescribeMNPListRequestParams struct {
	// Pagination offset.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Search keyword (mini program name).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`
}

type DescribeMNPListRequest struct {
	*tchttp.BaseRequest
	
	// Pagination offset.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Search keyword (mini program name).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`
}

func (r *DescribeMNPListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PlatformId")
	delete(f, "Keyword")
	delete(f, "TeamId")
	delete(f, "ApplicationId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPListResp struct {
	// Total number of entries.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// List data.
	DataList []*DescribeMNPListData `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeMNPListResponseParams struct {
	// Response data.
	Data *DescribeMNPListResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPListResponseParams `json:"Response"`
}

func (r *DescribeMNPListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPMAUDataDetailRequestParams struct {
	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Mini program appid. If not empty, results are filtered by mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program team ID. Pass -1 to leave unspecified.
	MNPTeamId *int64 `json:"MNPTeamId,omitnil,omitempty" name:"MNPTeamId"`
}

type DescribeMNPMAUDataDetailRequest struct {
	*tchttp.BaseRequest
	
	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Mini program appid. If not empty, results are filtered by mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program team ID. Pass -1 to leave unspecified.
	MNPTeamId *int64 `json:"MNPTeamId,omitnil,omitempty" name:"MNPTeamId"`
}

func (r *DescribeMNPMAUDataDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPMAUDataDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DataType")
	delete(f, "PlatformId")
	delete(f, "ApplicationId")
	delete(f, "MNPId")
	delete(f, "MNPTeamId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPMAUDataDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPMAUDataDetailResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*MAUDetail `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPMAUDataDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPMAUDataDetailResponseParams `json:"Response"`
}

func (r *DescribeMNPMAUDataDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPMAUDataDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPMAULineChartRequestParams struct {
	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Mini program appid. If not empty, results are filtered by mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program team ID.
	MNPTeamId *int64 `json:"MNPTeamId,omitnil,omitempty" name:"MNPTeamId"`
}

type DescribeMNPMAULineChartRequest struct {
	*tchttp.BaseRequest
	
	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Mini program appid. If not empty, results are filtered by mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program team ID.
	MNPTeamId *int64 `json:"MNPTeamId,omitnil,omitempty" name:"MNPTeamId"`
}

func (r *DescribeMNPMAULineChartRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPMAULineChartRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DataType")
	delete(f, "PlatformId")
	delete(f, "ApplicationId")
	delete(f, "MNPId")
	delete(f, "MNPTeamId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPMAULineChartRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPMAULineChartResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*MAUChartData `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPMAULineChartResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPMAULineChartResponseParams `json:"Response"`
}

func (r *DescribeMNPMAULineChartResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPMAULineChartResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPMAUMetricCardRequestParams struct {
	// Start time in YYYYMMDD format.
	SourceMonth *int64 `json:"SourceMonth,omitnil,omitempty" name:"SourceMonth"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time in YYYYMMDD format.
	TargetMonth *int64 `json:"TargetMonth,omitnil,omitempty" name:"TargetMonth"`

	// Superapp ID prefixed with "app".
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Mini program appid. If not empty, results are filtered by mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program team ID. If not empty, results are filtered by mini program team ID.
	MNPTeamId *int64 `json:"MNPTeamId,omitnil,omitempty" name:"MNPTeamId"`
}

type DescribeMNPMAUMetricCardRequest struct {
	*tchttp.BaseRequest
	
	// Start time in YYYYMMDD format.
	SourceMonth *int64 `json:"SourceMonth,omitnil,omitempty" name:"SourceMonth"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// End time in YYYYMMDD format.
	TargetMonth *int64 `json:"TargetMonth,omitnil,omitempty" name:"TargetMonth"`

	// Superapp ID prefixed with "app".
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Mini program appid. If not empty, results are filtered by mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program team ID. If not empty, results are filtered by mini program team ID.
	MNPTeamId *int64 `json:"MNPTeamId,omitnil,omitempty" name:"MNPTeamId"`
}

func (r *DescribeMNPMAUMetricCardRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPMAUMetricCardRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "SourceMonth")
	delete(f, "DataType")
	delete(f, "PlatformId")
	delete(f, "TargetMonth")
	delete(f, "ApplicationId")
	delete(f, "MNPId")
	delete(f, "MNPTeamId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPMAUMetricCardRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPMAUMetricCardResponseParams struct {
	// Response data.
	Data *MAUIndicatorCard `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPMAUMetricCardResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPMAUMetricCardResponseParams `json:"Response"`
}

func (r *DescribeMNPMAUMetricCardResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPMAUMetricCardResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPManagerDetailData struct {
	// <p>Mini program category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini program name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini program icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini program introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Mini program description.</p>
	MNPDesc *string `json:"MNPDesc,omitnil,omitempty" name:"MNPDesc"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Creator.</p>
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// <p>Access status. Valid values: 1: Not connected; 2: Connected.</p>
	AccessStatus *int64 `json:"AccessStatus,omitnil,omitempty" name:"AccessStatus"`

	// <p>Team name.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Mini program available status. Valid values: 1: Available; 2: Not available.</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>The mini program name and description in multiple languages.</p>
	I18nList []*MNPDetailI18nVO `json:"I18nList,omitnil,omitempty" name:"I18nList"`

	// <p>Team type ID. Valid values: 1: Mini program team; 2: Superapp team; 3: Service provider team.</p>
	TeamTypeId *int64 `json:"TeamTypeId,omitnil,omitempty" name:"TeamTypeId"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItem `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`

	// <p>Merchant ID bound to the team to which the mini program belongs.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	MerchantId *string `json:"MerchantId,omitnil,omitempty" name:"MerchantId"`
}

// Predefined struct for user
type DescribeMNPOfflinePackageURLRequestParams struct {
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNPOfflinePackageURLRequest struct {
	*tchttp.BaseRequest
	
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNPOfflinePackageURLRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPOfflinePackageURLRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPOfflinePackageURLRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPOfflinePackageURLResponseParams struct {
	// Response data.
	Data *StringData `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPOfflinePackageURLResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPOfflinePackageURLResponseParams `json:"Response"`
}

func (r *DescribeMNPOfflinePackageURLResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPOfflinePackageURLResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPPageAnalysisDetailRequestParams struct {
	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Start time in YYYYMMDD format.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// End time in YYYYMMDD format.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

type DescribeMNPPageAnalysisDetailRequest struct {
	*tchttp.BaseRequest
	
	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Start time in YYYYMMDD format.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// End time in YYYYMMDD format.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

func (r *DescribeMNPPageAnalysisDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPPageAnalysisDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DataType")
	delete(f, "PlatformId")
	delete(f, "MNPId")
	delete(f, "TimeBegin")
	delete(f, "TimeEnd")
	delete(f, "Platform")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPPageAnalysisDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPPageAnalysisDetailResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*VisitData `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPPageAnalysisDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPPageAnalysisDetailResponseParams `json:"Response"`
}

func (r *DescribeMNPPageAnalysisDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPPageAnalysisDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPPaymentApprovalInfoRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`
}

type DescribeMNPPaymentApprovalInfoRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`
}

func (r *DescribeMNPPaymentApprovalInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPPaymentApprovalInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "MNPId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPPaymentApprovalInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPPaymentApprovalInfoResponseParams struct {
	// <p>Queries the approval status of mini program payment activation.</p>
	Data *ApplyPaymentOpenDetailRes `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPPaymentApprovalInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPPaymentApprovalInfoResponseParams `json:"Response"`
}

func (r *DescribeMNPPaymentApprovalInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPPaymentApprovalInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPPreviewRequestParams struct {
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program version ID.
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNPPreviewRequest struct {
	*tchttp.BaseRequest
	
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program version ID.
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNPPreviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPPreviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "MNPVersionId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPPreviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPPreviewResp struct {
	// Mini program appid. 
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program name.
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// Mini program description.
	MNPDesc *string `json:"MNPDesc,omitnil,omitempty" name:"MNPDesc"`

	// Mini program version.
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`

	// Mini program version introduction.
	MNPVersionIntro *string `json:"MNPVersionIntro,omitnil,omitempty" name:"MNPVersionIntro"`

	// Mini program QR code URL.
	QRCodeUrl *string `json:"QRCodeUrl,omitnil,omitempty" name:"QRCodeUrl"`

	// Preview path.
	PreviewEntrancePath *string `json:"PreviewEntrancePath,omitnil,omitempty" name:"PreviewEntrancePath"`

	// Information encoded in the QR code.
	QRCodeContent *string `json:"QRCodeContent,omitnil,omitempty" name:"QRCodeContent"`
}

// Predefined struct for user
type DescribeMNPPreviewResponseParams struct {
	// Response data.
	Data *DescribeMNPPreviewResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPPreviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPPreviewResponseParams `json:"Response"`
}

func (r *DescribeMNPPreviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPPreviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPReleasedVersionHistoryRequestParams struct {
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNPReleasedVersionHistoryRequest struct {
	*tchttp.BaseRequest
	
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNPReleasedVersionHistoryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPReleasedVersionHistoryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPReleasedVersionHistoryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPReleasedVersionHistoryResponseParams struct {
	// Response data.
	Data *DescribeRevertOnlineVersionPageResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPReleasedVersionHistoryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPReleasedVersionHistoryResponseParams `json:"Response"`
}

func (r *DescribeMNPReleasedVersionHistoryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPReleasedVersionHistoryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPReportDataLineChartRequestParams struct {
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Fixed value: mnp_data_analysis.
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// Index ID (optional):
	// active_device_num: Active users
	// new_device_num: New users
	// total_user_num: Total users
	// share_num: Number of shares
	// miniapp_open_num: Number of opens
	// avg_device_open_num: Average opens per user
	// avg_device_open_duration: Average duration per user
	// avg_count_open_duration: Average duration per session.
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// Input parameter base64 string: {"DataType":"1","Platform":0,"BeginDate":20251118,"EndDate":20251124}.
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`
}

type DescribeMNPReportDataLineChartRequest struct {
	*tchttp.BaseRequest
	
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Fixed value: mnp_data_analysis.
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// Index ID (optional):
	// active_device_num: Active users
	// new_device_num: New users
	// total_user_num: Total users
	// share_num: Number of shares
	// miniapp_open_num: Number of opens
	// avg_device_open_num: Average opens per user
	// avg_device_open_duration: Average duration per user
	// avg_count_open_duration: Average duration per session.
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// Input parameter base64 string: {"DataType":"1","Platform":0,"BeginDate":20251118,"EndDate":20251124}.
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`
}

func (r *DescribeMNPReportDataLineChartRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPReportDataLineChartRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "ReportId")
	delete(f, "IndexId")
	delete(f, "QueryData")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPReportDataLineChartRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPReportDataLineChartResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*ReportDataResult `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPReportDataLineChartResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPReportDataLineChartResponseParams `json:"Response"`
}

func (r *DescribeMNPReportDataLineChartResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPReportDataLineChartResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPReportDetailRequestParams struct {
	// Start time in YYYYMMDD format.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`

	// End time in YYYYMMDD format.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`
}

type DescribeMNPReportDetailRequest struct {
	*tchttp.BaseRequest
	
	// Start time in YYYYMMDD format.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`

	// End time in YYYYMMDD format.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`
}

func (r *DescribeMNPReportDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPReportDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "MNPId")
	delete(f, "DataType")
	delete(f, "PlatformId")
	delete(f, "Platform")
	delete(f, "TimeEnd")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPReportDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPReportDetailResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*AccessAnalysisDetail `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPReportDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPReportDetailResponseParams `json:"Response"`
}

func (r *DescribeMNPReportDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPReportDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPRequestParams struct {
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNPRequest struct {
	*tchttp.BaseRequest
	
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNPRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPResponseParams struct {
	// Response data.
	Data *DescribeMNPManagerDetailData `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPResponseParams `json:"Response"`
}

func (r *DescribeMNPResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPRetentionDataRequestParams struct {
	// Start time.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// End time.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

type DescribeMNPRetentionDataRequest struct {
	*tchttp.BaseRequest
	
	// Start time.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// End time.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

func (r *DescribeMNPRetentionDataRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPRetentionDataRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "DataType")
	delete(f, "TimeEnd")
	delete(f, "Platform")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPRetentionDataRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPRetentionDataResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*RetentionData `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPRetentionDataResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPRetentionDataResponseParams `json:"Response"`
}

func (r *DescribeMNPRetentionDataResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPRetentionDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPSensitiveAPIPermissionApprovalData struct {
	// API ID.
	APIId *string `json:"APIId,omitnil,omitempty" name:"APIId"`

	// API method.
	APIMethod *string `json:"APIMethod,omitnil,omitempty" name:"APIMethod"`

	// Reason for request.
	ApplyReason *string `json:"ApplyReason,omitnil,omitempty" name:"ApplyReason"`

	// Reason for rejection.
	RejectReason *string `json:"RejectReason,omitnil,omitempty" name:"RejectReason"`

	// Approval status. Valid values: 20: Rejected; 30: Approved.
	ApprovalStatus *int64 `json:"ApprovalStatus,omitnil,omitempty" name:"ApprovalStatus"`

	// API feature description.
	APIDesc *string `json:"APIDesc,omitnil,omitempty" name:"APIDesc"`

	// API type. Valid values: 1: System; 2: Custom.
	APIType *int64 `json:"APIType,omitnil,omitempty" name:"APIType"`
}

type DescribeMNPSensitiveAPIPermissionApprovalListData struct {
	// Approval number.
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// Sensitive API ID.
	APIId *string `json:"APIId,omitnil,omitempty" name:"APIId"`

	// API name.
	APIName *string `json:"APIName,omitnil,omitempty" name:"APIName"`

	// API method.
	APIMethod *string `json:"APIMethod,omitnil,omitempty" name:"APIMethod"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program name.
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// Applicant.
	ApplyUser *string `json:"ApplyUser,omitnil,omitempty" name:"ApplyUser"`

	// Application time.
	ApplyTime *string `json:"ApplyTime,omitnil,omitempty" name:"ApplyTime"`

	// Application note.
	ApplyNote *string `json:"ApplyNote,omitnil,omitempty" name:"ApplyNote"`

	// Approval status. Valid values: 1: Processing; 20: Rejected; 30: Approved.
	ApprovalStatus *int64 `json:"ApprovalStatus,omitnil,omitempty" name:"ApprovalStatus"`

	// Approver.
	ApprovalUser *string `json:"ApprovalUser,omitnil,omitempty" name:"ApprovalUser"`

	// Approval time.
	ApprovalTime *string `json:"ApprovalTime,omitnil,omitempty" name:"ApprovalTime"`

	// Approval note.
	ApprovalNote *string `json:"ApprovalNote,omitnil,omitempty" name:"ApprovalNote"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Superapp name.
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// Superapp icon.
	ApplicationLogo *string `json:"ApplicationLogo,omitnil,omitempty" name:"ApplicationLogo"`

	// API type. Valid values: 1: System; 2: Custom.
	APIType *int64 `json:"APIType,omitnil,omitempty" name:"APIType"`

	// API feature description.
	APIDesc *string `json:"APIDesc,omitnil,omitempty" name:"APIDesc"`
}

// Predefined struct for user
type DescribeMNPSensitiveAPIPermissionApprovalListRequestParams struct {
	// Pagination offset.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Approval status. Valid values: 1: Processing; 20: Rejected; 30: Approved.
	ApprovalStatusList []*int64 `json:"ApprovalStatusList,omitnil,omitempty" name:"ApprovalStatusList"`

	// Search keyword (API name, API method or superapp name).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

type DescribeMNPSensitiveAPIPermissionApprovalListRequest struct {
	*tchttp.BaseRequest
	
	// Pagination offset.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Approval status. Valid values: 1: Processing; 20: Rejected; 30: Approved.
	ApprovalStatusList []*int64 `json:"ApprovalStatusList,omitnil,omitempty" name:"ApprovalStatusList"`

	// Search keyword (API name, API method or superapp name).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

func (r *DescribeMNPSensitiveAPIPermissionApprovalListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPSensitiveAPIPermissionApprovalListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PlatformId")
	delete(f, "ApprovalStatusList")
	delete(f, "Keyword")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPSensitiveAPIPermissionApprovalListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPSensitiveAPIPermissionApprovalListResp struct {
	// Total number of entries.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// List data.
	DataList []*DescribeMNPSensitiveAPIPermissionApprovalListData `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeMNPSensitiveAPIPermissionApprovalListResponseParams struct {
	// Response data.
	Data *DescribeMNPSensitiveAPIPermissionApprovalListResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPSensitiveAPIPermissionApprovalListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPSensitiveAPIPermissionApprovalListResponseParams `json:"Response"`
}

func (r *DescribeMNPSensitiveAPIPermissionApprovalListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPSensitiveAPIPermissionApprovalListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPSensitiveAPIPermissionApprovalRequestParams struct {
	// Approval number.
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeMNPSensitiveAPIPermissionApprovalRequest struct {
	*tchttp.BaseRequest
	
	// Approval number.
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeMNPSensitiveAPIPermissionApprovalRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPSensitiveAPIPermissionApprovalRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApprovalNo")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPSensitiveAPIPermissionApprovalRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPSensitiveAPIPermissionApprovalResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *DescribeMNPSensitiveAPIPermissionApprovalData `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPSensitiveAPIPermissionApprovalResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPSensitiveAPIPermissionApprovalResponseParams `json:"Response"`
}

func (r *DescribeMNPSensitiveAPIPermissionApprovalResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPSensitiveAPIPermissionApprovalResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPSensitiveAPIPermissionListData struct {
	// API ID.
	APIId *string `json:"APIId,omitnil,omitempty" name:"APIId"`

	// API name.
	APIName *string `json:"APIName,omitnil,omitempty" name:"APIName"`

	// API method.
	APIMethod *string `json:"APIMethod,omitnil,omitempty" name:"APIMethod"`

	// API status.
	APIStatus *int64 `json:"APIStatus,omitnil,omitempty" name:"APIStatus"`

	// API application status.
	APIApplyStatus *int64 `json:"APIApplyStatus,omitnil,omitempty" name:"APIApplyStatus"`

	// Reason for rejection.
	RejectReason *string `json:"RejectReason,omitnil,omitempty" name:"RejectReason"`

	// Approval number.
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Superapp icon.
	ApplicationIcon *string `json:"ApplicationIcon,omitnil,omitempty" name:"ApplicationIcon"`

	// Superapp name.
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// API type. Valid values: 1: System; 2: Custom.
	APIType *int64 `json:"APIType,omitnil,omitempty" name:"APIType"`

	// API feature description.
	APIDesc *string `json:"APIDesc,omitnil,omitempty" name:"APIDesc"`
}

// Predefined struct for user
type DescribeMNPSensitiveAPIPermissionListRequestParams struct {
	// Pagination offset.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Application ID
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Search keyword (API name).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

type DescribeMNPSensitiveAPIPermissionListRequest struct {
	*tchttp.BaseRequest
	
	// Pagination offset.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Application ID
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Search keyword (API name).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

func (r *DescribeMNPSensitiveAPIPermissionListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPSensitiveAPIPermissionListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "ApplicationId")
	delete(f, "Keyword")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPSensitiveAPIPermissionListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPSensitiveAPIPermissionListResp struct {
	// Total number of entries.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// List data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	DataList []*DescribeMNPSensitiveAPIPermissionListData `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeMNPSensitiveAPIPermissionListResponseParams struct {
	// Response data.
	Data *DescribeMNPSensitiveAPIPermissionListResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPSensitiveAPIPermissionListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPSensitiveAPIPermissionListResponseParams `json:"Response"`
}

func (r *DescribeMNPSensitiveAPIPermissionListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPSensitiveAPIPermissionListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPSubscribeMessageTemplateDetailResp struct {
	// <p>Creator.</p>
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Scenario description.</p>
	ScenarioDescription *string `json:"ScenarioDescription,omitnil,omitempty" name:"ScenarioDescription"`

	// <p>Subscription message template information.</p>
	TemplateInfo *MNPSubscribeMessageTemplateDetailResp `json:"TemplateInfo,omitnil,omitempty" name:"TemplateInfo"`
}

type DescribeMNPSubscribeMessageTemplateInfoResp struct {
	// <p>Template title.</p>
	TemplateTitle *string `json:"TemplateTitle,omitnil,omitempty" name:"TemplateTitle"`

	// <p>Template title in multiple languages.</p>
	TemplateTitleI18nList []*I18nItem `json:"TemplateTitleI18nList,omitnil,omitempty" name:"TemplateTitleI18nList"`

	// <p>Default language.</p>
	DefaultLang *string `json:"DefaultLang,omitnil,omitempty" name:"DefaultLang"`

	// <p>Supported languages.</p>
	SupportLang []*string `json:"SupportLang,omitnil,omitempty" name:"SupportLang"`

	// <p>Template ID.</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>Keywords.</p>
	Keywords *string `json:"Keywords,omitnil,omitempty" name:"Keywords"`

	// <p>Template keyword in multiple languages.</p>
	KeywordI18nList []*SubscribeMessageTemplateLibraryKeywordI18nInfoResp `json:"KeywordI18nList,omitnil,omitempty" name:"KeywordI18nList"`

	// <p>Template type. Valid values: 2: One-time message; 3: Long-term subscription message.</p>
	TemplateType *int64 `json:"TemplateType,omitnil,omitempty" name:"TemplateType"`

	// <p>Creator.</p>
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Status. Valid values: 1: Active.</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`
}

// Predefined struct for user
type DescribeMNPSubscribeMessageTemplateLibraryListRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Limit.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Subscription message template type. Valid values: 2: One-time message; 3: Long-term subscription message.</p>
	QueryType *int64 `json:"QueryType,omitnil,omitempty" name:"QueryType"`

	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Search keyword.</p>
	QueryStr *string `json:"QueryStr,omitnil,omitempty" name:"QueryStr"`
}

type DescribeMNPSubscribeMessageTemplateLibraryListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Limit.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Subscription message template type. Valid values: 2: One-time message; 3: Long-term subscription message.</p>
	QueryType *int64 `json:"QueryType,omitnil,omitempty" name:"QueryType"`

	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Search keyword.</p>
	QueryStr *string `json:"QueryStr,omitnil,omitempty" name:"QueryStr"`
}

func (r *DescribeMNPSubscribeMessageTemplateLibraryListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPSubscribeMessageTemplateLibraryListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "MNPId")
	delete(f, "Limit")
	delete(f, "QueryType")
	delete(f, "Offset")
	delete(f, "QueryStr")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPSubscribeMessageTemplateLibraryListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPSubscribeMessageTemplateLibraryListResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *DescribeSubscribeMessageTemplateLibraryListResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPSubscribeMessageTemplateLibraryListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPSubscribeMessageTemplateLibraryListResponseParams `json:"Response"`
}

func (r *DescribeMNPSubscribeMessageTemplateLibraryListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPSubscribeMessageTemplateLibraryListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPSubscribeMessageTemplateLibraryRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Subscription message template library ID.</p>
	TemplateLibraryId *string `json:"TemplateLibraryId,omitnil,omitempty" name:"TemplateLibraryId"`
}

type DescribeMNPSubscribeMessageTemplateLibraryRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Subscription message template library ID.</p>
	TemplateLibraryId *string `json:"TemplateLibraryId,omitnil,omitempty" name:"TemplateLibraryId"`
}

func (r *DescribeMNPSubscribeMessageTemplateLibraryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPSubscribeMessageTemplateLibraryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "MNPId")
	delete(f, "TemplateLibraryId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPSubscribeMessageTemplateLibraryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPSubscribeMessageTemplateLibraryResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *DescribeSubscribeMessageTemplateLibraryResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPSubscribeMessageTemplateLibraryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPSubscribeMessageTemplateLibraryResponseParams `json:"Response"`
}

func (r *DescribeMNPSubscribeMessageTemplateLibraryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPSubscribeMessageTemplateLibraryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPSubscribeMessageTemplateListRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Limit.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeMNPSubscribeMessageTemplateListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Limit.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeMNPSubscribeMessageTemplateListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPSubscribeMessageTemplateListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "MNPId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPSubscribeMessageTemplateListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPSubscribeMessageTemplateListResp struct {
	// <p>Total count.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Mini program subscription message template data.</p>
	DataList []*DescribeMNPSubscribeMessageTemplateInfoResp `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeMNPSubscribeMessageTemplateListResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *DescribeMNPSubscribeMessageTemplateListResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPSubscribeMessageTemplateListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPSubscribeMessageTemplateListResponseParams `json:"Response"`
}

func (r *DescribeMNPSubscribeMessageTemplateListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPSubscribeMessageTemplateListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPSubscribeMessageTemplateRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Subscription message template ID.</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

type DescribeMNPSubscribeMessageTemplateRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Subscription message template ID.</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`
}

func (r *DescribeMNPSubscribeMessageTemplateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPSubscribeMessageTemplateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "MNPId")
	delete(f, "TemplateId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPSubscribeMessageTemplateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPSubscribeMessageTemplateResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *DescribeMNPSubscribeMessageTemplateDetailResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPSubscribeMessageTemplateResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPSubscribeMessageTemplateResponseParams `json:"Response"`
}

func (r *DescribeMNPSubscribeMessageTemplateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPSubscribeMessageTemplateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPTeamMerchantInfoRes struct {
	// <p>Merchant ID.</p>
	MerchantID *string `json:"MerchantID,omitnil,omitempty" name:"MerchantID"`

	// <p>Approval status. Valid values: 0: In progress; 10: Approved; 20: Rejected.</p>
	ApprovalStatus *int64 `json:"ApprovalStatus,omitnil,omitempty" name:"ApprovalStatus"`

	// <p>Merchant binding ID of the mini program team, used to unbind the merchant.</p>
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>Merchant name.</p>
	MerchantName *string `json:"MerchantName,omitnil,omitempty" name:"MerchantName"`

	// <p>Payment currency.</p>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`
}

// Predefined struct for user
type DescribeMNPVersionAuditDetailRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Approval number.</p>
	AuditNo *string `json:"AuditNo,omitnil,omitempty" name:"AuditNo"`
}

type DescribeMNPVersionAuditDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Approval number.</p>
	AuditNo *string `json:"AuditNo,omitnil,omitempty" name:"AuditNo"`
}

func (r *DescribeMNPVersionAuditDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPVersionAuditDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "AuditNo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPVersionAuditDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPVersionAuditDetailResp struct {
	// <p>Approval number.</p>
	AuditNo *string `json:"AuditNo,omitnil,omitempty" name:"AuditNo"`

	// <p>Mini program or mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini program or mini game name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini program icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini program category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Mini program introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Mini program version.</p>
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`

	// <p>Mini program version introduction.</p>
	MNPVersionIntro *string `json:"MNPVersionIntro,omitnil,omitempty" name:"MNPVersionIntro"`

	// <p>Applicant.</p>
	ApplyUser *string `json:"ApplyUser,omitnil,omitempty" name:"ApplyUser"`

	// <p>Application time.</p>
	ApplyTime *string `json:"ApplyTime,omitnil,omitempty" name:"ApplyTime"`

	// <p>Approver.</p>
	AuditUser *string `json:"AuditUser,omitnil,omitempty" name:"AuditUser"`

	// <p>Approval time.</p>
	AuditTime *string `json:"AuditTime,omitnil,omitempty" name:"AuditTime"`

	// <p>Approval status. Valid values: 0: Pending; 1: Processing; 2: Rejected; 3: Approved; 4: Cancelled.</p>
	AuditStatus *int64 `json:"AuditStatus,omitnil,omitempty" name:"AuditStatus"`

	// <p>Number of associated superapps.</p>
	MNPRelAppCount *int64 `json:"MNPRelAppCount,omitnil,omitempty" name:"MNPRelAppCount"`

	// <p>Information encoded in the mini program QR code.</p>
	QRCodeContent *string `json:"QRCodeContent,omitnil,omitempty" name:"QRCodeContent"`

	// <p>Approval note.</p>
	AuditNote *string `json:"AuditNote,omitnil,omitempty" name:"AuditNote"`

	// <p>Mini program version ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItem `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`

	// <p>Superapp approval information.</p>
	AppAuditList []*DescribeMNPAuditDetailAppAuditInfo `json:"AppAuditList,omitnil,omitempty" name:"AppAuditList"`
}

// Predefined struct for user
type DescribeMNPVersionAuditDetailResponseParams struct {
	// <p>Response data.</p>
	Data *DescribeMNPVersionAuditDetailResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPVersionAuditDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPVersionAuditDetailResponseParams `json:"Response"`
}

func (r *DescribeMNPVersionAuditDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPVersionAuditDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPVersionAuditInfoResp struct {
	// <p>Approval number.</p>
	AuditNo *string `json:"AuditNo,omitnil,omitempty" name:"AuditNo"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini program name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini program icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini program category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Mini program version.</p>
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`

	// <p>Version description.</p>
	MNPVersionIntro *string `json:"MNPVersionIntro,omitnil,omitempty" name:"MNPVersionIntro"`

	// <p>Applicant.</p>
	ApplyUser *string `json:"ApplyUser,omitnil,omitempty" name:"ApplyUser"`

	// <p>Application time.</p>
	ApplyTime *string `json:"ApplyTime,omitnil,omitempty" name:"ApplyTime"`

	// <p>Approver.</p>
	AuditUser *string `json:"AuditUser,omitnil,omitempty" name:"AuditUser"`

	// <p>Approval time.</p>
	AuditTime *string `json:"AuditTime,omitnil,omitempty" name:"AuditTime"`

	// <p>Approval status. Valid values: 0: Pending; 1: Processing; 2: Rejected; 3: Approved; 4: Cancelled.</p>
	AuditStatus *int64 `json:"AuditStatus,omitnil,omitempty" name:"AuditStatus"`

	// <p>Number of associated superapps.</p>
	MNPRelAppCount *int64 `json:"MNPRelAppCount,omitnil,omitempty" name:"MNPRelAppCount"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItem `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`

	// <p>Superapp approval information.</p>
	AuditAppList []*DescribeMNPAuditListAppInfoResp `json:"AuditAppList,omitnil,omitempty" name:"AuditAppList"`

	// <p>Mini program version ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>Whether it is an auto approval. Valid values: 0 (No), 1 (Yes).</p>
	IsAutoAudit *int64 `json:"IsAutoAudit,omitnil,omitempty" name:"IsAutoAudit"`
}

// Predefined struct for user
type DescribeMNPVersionAuditListRequestParams struct {
	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Pagination count</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`
}

type DescribeMNPVersionAuditListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Pagination count</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`
}

func (r *DescribeMNPVersionAuditListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPVersionAuditListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PlatformId")
	delete(f, "MNPId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPVersionAuditListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPVersionAuditListResp struct {
	// <p>Total number of entries.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>List data.</p>
	DataList []*DescribeMNPVersionAuditInfoResp `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeMNPVersionAuditListResponseParams struct {
	// <p>Response data.</p>
	Data *DescribeMNPVersionAuditListResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPVersionAuditListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPVersionAuditListResponseParams `json:"Response"`
}

func (r *DescribeMNPVersionAuditListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPVersionAuditListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeMNPVersionRequestParams struct {
	// <p>Task ID returned by the CreateMNPVersion API.</p>
	BusinessId *string `json:"BusinessId,omitnil,omitempty" name:"BusinessId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>CI/CD key ID.</p>
	PipelineId *string `json:"PipelineId,omitnil,omitempty" name:"PipelineId"`
}

type DescribeMNPVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>Task ID returned by the CreateMNPVersion API.</p>
	BusinessId *string `json:"BusinessId,omitnil,omitempty" name:"BusinessId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>CI/CD key ID.</p>
	PipelineId *string `json:"PipelineId,omitnil,omitempty" name:"PipelineId"`
}

func (r *DescribeMNPVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BusinessId")
	delete(f, "PlatformId")
	delete(f, "PipelineId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeMNPVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMNPVersionResp struct {
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Task ID.</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// Task status. Valid values: 1: Pending; 20: Running; 30: Failed; 60: Succeeded.
	TaskStatus *int64 `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// <p>Task status information.</p>
	TaskMsg *string `json:"TaskMsg,omitnil,omitempty" name:"TaskMsg"`

	// <p>Mini program version ID (returned upon successful compilation).</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>QR code expiration time.</p>
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>Version QR code.</p>
	QRCode *string `json:"QRCode,omitnil,omitempty" name:"QRCode"`

	// <p>Compilation package information.</p>
	SubPackageInfos []*MNPVersionSubPackageInfo `json:"SubPackageInfos,omitnil,omitempty" name:"SubPackageInfos"`
}

// Predefined struct for user
type DescribeMNPVersionResponseParams struct {
	// <p>Response data.</p>
	Data *DescribeMNPVersionResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeMNPVersionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeMNPVersionResponseParams `json:"Response"`
}

func (r *DescribeMNPVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeMNPVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeMPAllStageVersionsResp struct {
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini program version primary key ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>Mini program name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini program icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini program category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Mini program introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Mini program description.</p>
	MNPDesc *string `json:"MNPDesc,omitnil,omitempty" name:"MNPDesc"`

	// <p>Creator.</p>
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Mini program version.</p>
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`

	// <p>Version introduction.</p>
	MNPVersionIntro *string `json:"MNPVersionIntro,omitnil,omitempty" name:"MNPVersionIntro"`

	// <p>Phase:  Valid values: Develop; Platform; Online.</p>
	Phase *string `json:"Phase,omitnil,omitempty" name:"Phase"`

	// <p>Approval status. Valid values: 0: Pending; 1: Processing; 2: Rejected; 3: Approved; 4: Cancelled.</p>
	ApprovalStatus *int64 `json:"ApprovalStatus,omitnil,omitempty" name:"ApprovalStatus"`

	// <p>Approval number.</p>
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// <p>Whether this is a preview. Valid values: 0: No; 1: Yes.</p>
	ShowCase *int64 `json:"ShowCase,omitnil,omitempty" name:"ShowCase"`

	// <p>Rollback version number.</p>
	RollbackVersion *int64 `json:"RollbackVersion,omitnil,omitempty" name:"RollbackVersion"`

	// <p>Available status. Valid value: 0: All; 1 Available; 2: In canary release.</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Current version approval status. Valid values: 0: Pending; 1: Processing; 2: Rejected; 3: Approved; 4: Cancelled.</p>
	VersionCurrentStatus *int64 `json:"VersionCurrentStatus,omitnil,omitempty" name:"VersionCurrentStatus"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItem `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`
}

// Predefined struct for user
type DescribePaymentDataDetailRequestParams struct {
	// Start time.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPIds []*string `json:"MNPIds,omitnil,omitempty" name:"MNPIds"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// End time.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

type DescribePaymentDataDetailRequest struct {
	*tchttp.BaseRequest
	
	// Start time.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPIds []*string `json:"MNPIds,omitnil,omitempty" name:"MNPIds"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// End time.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

func (r *DescribePaymentDataDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePaymentDataDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "MNPIds")
	delete(f, "PlatformId")
	delete(f, "DataType")
	delete(f, "TimeEnd")
	delete(f, "Platform")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePaymentDataDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePaymentDataDetailResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*PaymentDetail `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePaymentDataDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribePaymentDataDetailResponseParams `json:"Response"`
}

func (r *DescribePaymentDataDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePaymentDataDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePaymentDataLineChartRequestParams struct {
	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Fixed value: payment_data_analysis.
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// Index ID (optional):
	// order_user_num: Number of users placing orders
	// order_num: Total orders
	// total_amount: Total amount
	// order_unpaid_num: Total unpaid orders
	// unpaid_amount: Unpaid amount
	// order_paid_num: Total paid orders
	// paid_amount: Amount paid
	// order_refund_num: Total refunded orders
	// refund_amount: Total amount refunded.
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// Input parameter base64 string: {"Platform":0,"MnpIds":["mp9e7qluz4i3z3km"],"BeginDate":20251031,"EndDate":20251129,"DataType":"1","PaymentType":1}.
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`
}

type DescribePaymentDataLineChartRequest struct {
	*tchttp.BaseRequest
	
	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Fixed value: payment_data_analysis.
	ReportId *string `json:"ReportId,omitnil,omitempty" name:"ReportId"`

	// Index ID (optional):
	// order_user_num: Number of users placing orders
	// order_num: Total orders
	// total_amount: Total amount
	// order_unpaid_num: Total unpaid orders
	// unpaid_amount: Unpaid amount
	// order_paid_num: Total paid orders
	// paid_amount: Amount paid
	// order_refund_num: Total refunded orders
	// refund_amount: Total amount refunded.
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`

	// Input parameter base64 string: {"Platform":0,"MnpIds":["mp9e7qluz4i3z3km"],"BeginDate":20251031,"EndDate":20251129,"DataType":"1","PaymentType":1}.
	QueryData *string `json:"QueryData,omitnil,omitempty" name:"QueryData"`
}

func (r *DescribePaymentDataLineChartRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePaymentDataLineChartRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "ReportId")
	delete(f, "IndexId")
	delete(f, "QueryData")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePaymentDataLineChartRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePaymentDataLineChartResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data []*ReportDataResult `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePaymentDataLineChartResponse struct {
	*tchttp.BaseResponse
	Response *DescribePaymentDataLineChartResponseParams `json:"Response"`
}

func (r *DescribePaymentDataLineChartResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePaymentDataLineChartResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePaymentDataOverviewRequestParams struct {
	// Start time.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPIds []*string `json:"MNPIds,omitnil,omitempty" name:"MNPIds"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// End time.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

type DescribePaymentDataOverviewRequest struct {
	*tchttp.BaseRequest
	
	// Start time.
	TimeBegin *int64 `json:"TimeBegin,omitnil,omitempty" name:"TimeBegin"`

	// Mini program appid.
	MNPIds []*string `json:"MNPIds,omitnil,omitempty" name:"MNPIds"`

	// Tenant ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Data type. Valid values: 0: Non-production data; 1: Production data.
	DataType *int64 `json:"DataType,omitnil,omitempty" name:"DataType"`

	// End time.
	TimeEnd *int64 `json:"TimeEnd,omitnil,omitempty" name:"TimeEnd"`

	// Operating system. Valid values: 0: All; 2: Android; 3: iOS.
	Platform *int64 `json:"Platform,omitnil,omitempty" name:"Platform"`
}

func (r *DescribePaymentDataOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePaymentDataOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TimeBegin")
	delete(f, "MNPIds")
	delete(f, "PlatformId")
	delete(f, "DataType")
	delete(f, "TimeEnd")
	delete(f, "Platform")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePaymentDataOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePaymentDataOverviewResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *MNPPaymentOverview `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePaymentDataOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribePaymentDataOverviewResponseParams `json:"Response"`
}

func (r *DescribePaymentDataOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePaymentDataOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeRevertOnlineVersionPageResp struct {
	// Total number of entries.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// List data.
	DataList []*QueryOnlineVersionResp `json:"DataList,omitnil,omitempty" name:"DataList"`
}

type DescribeRoleListData struct {
	// Role ID.
	RoleId *int64 `json:"RoleId,omitnil,omitempty" name:"RoleId"`

	// Role name.
	RoleName *string `json:"RoleName,omitnil,omitempty" name:"RoleName"`

	// Team name.
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// Creation time.
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// Role type. Valid values: 1: Preset role; 2: Custom role. 
	RoleType *int64 `json:"RoleType,omitnil,omitempty" name:"RoleType"`
}

// Predefined struct for user
type DescribeRoleListRequestParams struct {
	// Pagination offset. 
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Search keyword (role name).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

type DescribeRoleListRequest struct {
	*tchttp.BaseRequest
	
	// Pagination offset. 
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Search keyword (role name).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

func (r *DescribeRoleListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRoleListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PlatformId")
	delete(f, "Keyword")
	delete(f, "TeamId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRoleListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeRoleListResp struct {
	// Total number of entries.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// List data.
	DataList []*DescribeRoleListData `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeRoleListResponseParams struct {
	// Response data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *DescribeRoleListResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRoleListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRoleListResponseParams `json:"Response"`
}

func (r *DescribeRoleListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRoleListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeSubscribeMessageTemplateLibraryInfoResp struct {
	// <p>Subscription message template title.</p>
	TemplateTitle *string `json:"TemplateTitle,omitnil,omitempty" name:"TemplateTitle"`

	// <p>Subscription message template title in multiple languages.</p>
	TemplateTitleI18nList []*I18nItem `json:"TemplateTitleI18nList,omitnil,omitempty" name:"TemplateTitleI18nList"`

	// <p>Default language.</p>
	DefaultLang *string `json:"DefaultLang,omitnil,omitempty" name:"DefaultLang"`

	// <p>Supported languages.</p>
	SupportLang *string `json:"SupportLang,omitnil,omitempty" name:"SupportLang"`

	// <p>Keywords.</p>
	Keywords *string `json:"Keywords,omitnil,omitempty" name:"Keywords"`

	// <p>Subscription message keyword in multiple languages.</p>
	KeywordI18nList []*SubscribeMessageTemplateLibraryKeywordI18nInfoResp `json:"KeywordI18nList,omitnil,omitempty" name:"KeywordI18nList"`

	// <p>Description.</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Subscription message template ID.</p>
	TemplateLibraryId *string `json:"TemplateLibraryId,omitnil,omitempty" name:"TemplateLibraryId"`

	// <p>Template type. Valid values: 2: One-time message; 3: Long-term subscription message.</p>
	TemplateType *int64 `json:"TemplateType,omitnil,omitempty" name:"TemplateType"`
}

type DescribeSubscribeMessageTemplateLibraryKeywordData struct {
	// <p>Subscription message template library keyword ID.</p>
	KeywordId *string `json:"KeywordId,omitnil,omitempty" name:"KeywordId"`

	// <p>Subscription message template library keywords.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Subscription message template library keyword type.</p>
	KeywordType *string `json:"KeywordType,omitnil,omitempty" name:"KeywordType"`

	// <p>Subscription message template library keyword default value.</p>
	DefaultValue *string `json:"DefaultValue,omitnil,omitempty" name:"DefaultValue"`

	// <p>Subscription message template library keyword in multiple languages.</p>
	KeywordList []*I18nItem `json:"KeywordList,omitnil,omitempty" name:"KeywordList"`

	// <p>Subscription message template library keyword default value multilingual type.</p>
	DefaultValueList []*I18nItem `json:"DefaultValueList,omitnil,omitempty" name:"DefaultValueList"`
}

type DescribeSubscribeMessageTemplateLibraryKeywordInfoResp struct {
	// <p>Template keyword ID.</p>
	KeywordId *string `json:"KeywordId,omitnil,omitempty" name:"KeywordId"`

	// <p>Template keyword.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>Template keyword type.</p>
	KeywordType *string `json:"KeywordType,omitnil,omitempty" name:"KeywordType"`

	// <p>Template keyword default value.</p>
	DefaultValue *string `json:"DefaultValue,omitnil,omitempty" name:"DefaultValue"`

	// <p>Template keyword in multiple languages.</p>
	KeywordList []*I18nItem `json:"KeywordList,omitnil,omitempty" name:"KeywordList"`

	// <p>Template keyword default values in multiple languages.</p>
	DefaultValueList []*I18nItem `json:"DefaultValueList,omitnil,omitempty" name:"DefaultValueList"`
}

type DescribeSubscribeMessageTemplateLibraryListResp struct {
	// <p>Total count.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Subscription message template library list.</p>
	DataList []*DescribeSubscribeMessageTemplateLibraryInfoResp `json:"DataList,omitnil,omitempty" name:"DataList"`
}

type DescribeSubscribeMessageTemplateLibraryResp struct {
	// <p>Mini program name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini program icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Template title.</p>
	TemplateTitle *string `json:"TemplateTitle,omitnil,omitempty" name:"TemplateTitle"`

	// <p>Template title in multiple languages.</p>
	TitleList []*I18nItem `json:"TitleList,omitnil,omitempty" name:"TitleList"`

	// <p>Default language.</p>
	DefaultLang *string `json:"DefaultLang,omitnil,omitempty" name:"DefaultLang"`

	// <p>Supported languages.</p>
	SupportLang *string `json:"SupportLang,omitnil,omitempty" name:"SupportLang"`

	// <p>Template keyword in multiple languages.</p>
	KeywordList []*DescribeSubscribeMessageTemplateLibraryKeywordInfoResp `json:"KeywordList,omitnil,omitempty" name:"KeywordList"`

	// <p>Template type. Valid values: 2: One-time message; 3: Long-term subscription message.</p>
	TemplateType *int64 `json:"TemplateType,omitnil,omitempty" name:"TemplateType"`
}

type DescribeTeamDetailResp struct {
	// <p>Team name.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// <p>Team role type. Valid values: 1: Mini program team; 2: Superapp team.</p>
	TeamRoleType *int64 `json:"TeamRoleType,omitnil,omitempty" name:"TeamRoleType"`

	// <p>Administrator account.</p>
	AdminUserAccount *string `json:"AdminUserAccount,omitnil,omitempty" name:"AdminUserAccount"`

	// <p>Creator.</p>
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Number of team members.</p>
	MemberCount *int64 `json:"MemberCount,omitnil,omitempty" name:"MemberCount"`

	// <p>Number of bound mini program teams.</p>
	BindMiniTeamCount *int64 `json:"BindMiniTeamCount,omitnil,omitempty" name:"BindMiniTeamCount"`

	// <p>Team name.</p>
	BindTeamName *string `json:"BindTeamName,omitnil,omitempty" name:"BindTeamName"`

	// <p>Team registration link.</p>
	RegisterLink *string `json:"RegisterLink,omitnil,omitempty" name:"RegisterLink"`

	// <p>Superapp name. Only returned for querying details of mini program teams.</p>
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// <p>Team expiration time. 0 indicates no expiration.</p>
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>Team status. Valid values: 1: Active; 2: Disabled; 3: Expired.</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Administrator name.</p>
	AdminUserName *string `json:"AdminUserName,omitnil,omitempty" name:"AdminUserName"`
}

type DescribeTeamListInfoResp struct {
	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Team name.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// <p>Admin user ID.</p>
	AdminUserId *string `json:"AdminUserId,omitnil,omitempty" name:"AdminUserId"`

	// <p>Admin account.</p>
	AdminUserAccount *string `json:"AdminUserAccount,omitnil,omitempty" name:"AdminUserAccount"`

	// <p>Admin username.</p>
	AdminUserName *string `json:"AdminUserName,omitnil,omitempty" name:"AdminUserName"`

	// <p>Number of team members.</p>
	MemberCount *int64 `json:"MemberCount,omitnil,omitempty" name:"MemberCount"`

	// <p>Team registration link.</p>
	RegisterLink *string `json:"RegisterLink,omitnil,omitempty" name:"RegisterLink"`

	// <p>Team role types.</p>
	TeamRoleTypeList []*int64 `json:"TeamRoleTypeList,omitnil,omitempty" name:"TeamRoleTypeList"`

	// <p>Associated team ID.</p>
	RelatedTeamId *int64 `json:"RelatedTeamId,omitnil,omitempty" name:"RelatedTeamId"`

	// <p>Team expiration time. 0 indicates no expiration.</p>
	ExpireTime *int64 `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>Team status. Valid values: 1: Active; 2: Disabled; 3: Expired.</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Information of multiple team admin users.</p>
	AdminUsers []*TeamAdminUserInfo `json:"AdminUsers,omitnil,omitempty" name:"AdminUsers"`
}

// Predefined struct for user
type DescribeTeamListRequestParams struct {
	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Pagination count.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Team name.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

type DescribeTeamListRequest struct {
	*tchttp.BaseRequest
	
	// <p>Pagination offset.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Pagination count.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Team name.</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

func (r *DescribeTeamListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTeamListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PlatformId")
	delete(f, "Keyword")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTeamListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTeamListResponseParams struct {
	// <p>Response data.</p>
	Data *DescribeTeamPageResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTeamListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTeamListResponseParams `json:"Response"`
}

func (r *DescribeTeamListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTeamListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeTeamMemberInfoResp struct {
	// User ID.
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// User account.
	UserAccount *string `json:"UserAccount,omitnil,omitempty" name:"UserAccount"`

	// User name.
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Team name.
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// Team role name.
	TeamRoleName *string `json:"TeamRoleName,omitnil,omitempty" name:"TeamRoleName"`

	// Team role ID.
	TeamRoleId *int64 `json:"TeamRoleId,omitnil,omitempty" name:"TeamRoleId"`

	// Whether it can be edited.
	CanEdit *bool `json:"CanEdit,omitnil,omitempty" name:"CanEdit"`
}

type DescribeTeamMemberListPageResp struct {
	// Total number of entries.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// List data.
	DataList []*DescribeTeamMemberInfoResp `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeTeamMemberListRequestParams struct {
	// Pagination offset.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Search keyword (user name).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// Role ID.
	RoleIds []*int64 `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`
}

type DescribeTeamMemberListRequest struct {
	*tchttp.BaseRequest
	
	// Pagination offset.
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Search keyword (user name).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// Role ID.
	RoleIds []*int64 `json:"RoleIds,omitnil,omitempty" name:"RoleIds"`
}

func (r *DescribeTeamMemberListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTeamMemberListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PlatformId")
	delete(f, "TeamId")
	delete(f, "Keyword")
	delete(f, "RoleIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTeamMemberListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTeamMemberListResponseParams struct {
	// Response data.
	Data *DescribeTeamMemberListPageResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTeamMemberListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTeamMemberListResponseParams `json:"Response"`
}

func (r *DescribeTeamMemberListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTeamMemberListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeTeamPageResp struct {
	// Total number of entries.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// List data.
	DataList []*DescribeTeamListInfoResp `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeTeamRequestParams struct {
	// Team ID
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Platform ID
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeTeamRequest struct {
	*tchttp.BaseRequest
	
	// Team ID
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// Platform ID
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeTeamRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTeamRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTeamRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTeamResponseParams struct {
	// Response data.
	Data *DescribeTeamDetailResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTeamResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTeamResponseParams `json:"Response"`
}

func (r *DescribeTeamResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTeamResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTempSecret4UploadFile2CosRequestParams struct {
	// Service name
	BusinessName *string `json:"BusinessName,omitnil,omitempty" name:"BusinessName"`

	// File suffix
	Suffix *string `json:"Suffix,omitnil,omitempty" name:"Suffix"`

	// Platform ID
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeTempSecret4UploadFile2CosRequest struct {
	*tchttp.BaseRequest
	
	// Service name
	BusinessName *string `json:"BusinessName,omitnil,omitempty" name:"BusinessName"`

	// File suffix
	Suffix *string `json:"Suffix,omitnil,omitempty" name:"Suffix"`

	// Platform ID
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeTempSecret4UploadFile2CosRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTempSecret4UploadFile2CosRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BusinessName")
	delete(f, "Suffix")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTempSecret4UploadFile2CosRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTempSecret4UploadFile2CosResponseParams struct {
	// Response data
	Data *UploadFileTempSecret `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTempSecret4UploadFile2CosResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTempSecret4UploadFile2CosResponseParams `json:"Response"`
}

func (r *DescribeTempSecret4UploadFile2CosResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTempSecret4UploadFile2CosResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeUserDetailResp struct {
	// User ID.
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// User account.
	UserAccount *string `json:"UserAccount,omitnil,omitempty" name:"UserAccount"`

	// User account type. Valid values: 1: Super admin; 2: Platform admin; 3: Regular member. If left empty, all types are returned.
	AccountType *int64 `json:"AccountType,omitnil,omitempty" name:"AccountType"`

	// User name.
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`
}

type DescribeUserListData struct {
	// <p>User ID.</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// <p>User account.</p>
	UserAccount *string `json:"UserAccount,omitnil,omitempty" name:"UserAccount"`

	// User account type. Valid values: 1: Super admin; 2: Platform admin; 3: Regular member.
	AccountType *int64 `json:"AccountType,omitnil,omitempty" name:"AccountType"`

	// <p>User name.</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>Creation time.</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// Status. Valid values: 1: Active; 2: Disabled.
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Team name.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`
}

// Predefined struct for user
type DescribeUserListRequestParams struct {
	// Pagination offset. 
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Search keyword (username or account).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// User account type. Valid values: 1: Super admin; 2: Platform admin; 3: Regular member. If left empty, all types are returned. 
	AccountType *int64 `json:"AccountType,omitnil,omitempty" name:"AccountType"`

	// Team ID. If left empty, all teams are returned.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

type DescribeUserListRequest struct {
	*tchttp.BaseRequest
	
	// Pagination offset. 
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// Number of entries per page.
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Search keyword (username or account).
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// User account type. Valid values: 1: Super admin; 2: Platform admin; 3: Regular member. If left empty, all types are returned. 
	AccountType *int64 `json:"AccountType,omitnil,omitempty" name:"AccountType"`

	// Team ID. If left empty, all teams are returned.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`
}

func (r *DescribeUserListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PlatformId")
	delete(f, "Keyword")
	delete(f, "AccountType")
	delete(f, "TeamId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type DescribeUserListResp struct {
	// Total number of entries.
	// Note: This field may return null, indicating that no valid values can be obtained.
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// List data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	DataList []*DescribeUserListData `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeUserListResponseParams struct {
	// Response data.
	Data *DescribeUserListResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserListResponseParams `json:"Response"`
}

func (r *DescribeUserListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserRequestParams struct {
	// User ID.
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type DescribeUserRequest struct {
	*tchttp.BaseRequest
	
	// User ID.
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *DescribeUserRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "UserId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUserRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUserResponseParams struct {
	// Response data.
	Data *DescribeUserDetailResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUserResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUserResponseParams `json:"Response"`
}

func (r *DescribeUserResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUserResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DisableApplicationSensitiveAPIRequestParams struct {
	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// API ID.
	APIId *string `json:"APIId,omitnil,omitempty" name:"APIId"`
}

type DisableApplicationSensitiveAPIRequest struct {
	*tchttp.BaseRequest
	
	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// API ID.
	APIId *string `json:"APIId,omitnil,omitempty" name:"APIId"`
}

func (r *DisableApplicationSensitiveAPIRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisableApplicationSensitiveAPIRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "APIId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DisableApplicationSensitiveAPIRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DisableApplicationSensitiveAPIResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DisableApplicationSensitiveAPIResponse struct {
	*tchttp.BaseResponse
	Response *DisableApplicationSensitiveAPIResponseParams `json:"Response"`
}

func (r *DisableApplicationSensitiveAPIResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisableApplicationSensitiveAPIResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DisableMNPPaymentRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Primary key ID, obtained from the API response of approving mini program payment activation.</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`
}

type DisableMNPPaymentRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Primary key ID, obtained from the API response of approving mini program payment activation.</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`
}

func (r *DisableMNPPaymentRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisableMNPPaymentRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "ApplicationId")
	delete(f, "ID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DisableMNPPaymentRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DisableMNPPaymentResponseParams struct {
	// <p>Response parameters structure for disabling mini program payment.</p>
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DisableMNPPaymentResponse struct {
	*tchttp.BaseResponse
	Response *DisableMNPPaymentResponseParams `json:"Response"`
}

func (r *DisableMNPPaymentResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DisableMNPPaymentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DownloadApplicationConfigResp struct {
	// Configuration information in Base64 encoding.
	// Note: This field may return null, indicating that no valid values can be obtained.
	File *string `json:"File,omitnil,omitempty" name:"File"`
}

// Predefined struct for user
type EnableApplicationSensitiveAPIRequestParams struct {
	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// API ID.
	APIId *string `json:"APIId,omitnil,omitempty" name:"APIId"`
}

type EnableApplicationSensitiveAPIRequest struct {
	*tchttp.BaseRequest
	
	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// API ID.
	APIId *string `json:"APIId,omitnil,omitempty" name:"APIId"`
}

func (r *EnableApplicationSensitiveAPIRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableApplicationSensitiveAPIRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "APIId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "EnableApplicationSensitiveAPIRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type EnableApplicationSensitiveAPIResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type EnableApplicationSensitiveAPIResponse struct {
	*tchttp.BaseResponse
	Response *EnableApplicationSensitiveAPIResponseParams `json:"Response"`
}

func (r *EnableApplicationSensitiveAPIResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *EnableApplicationSensitiveAPIResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GlobalDomainDeleteResp struct {
	// Operation result.
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`
}

type GlobalDomainModifyRespResp struct {
	// Operation result. Valid values: 0: Succeeded; 1: Exists in the allowlist; 2: Exists in the blocklist. 
	Result *int64 `json:"Result,omitnil,omitempty" name:"Result"`
}

type I18nItem struct {
	// <p>Language.</p>
	Lang *string `json:"Lang,omitnil,omitempty" name:"Lang"`

	// <p>Value in the corresponding language.</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type MAUChartData struct {
	// Date in YYYYMM format.
	DataTime *int64 `json:"DataTime,omitnil,omitempty" name:"DataTime"`

	// MAU count.
	MAUCount *int64 `json:"MAUCount,omitnil,omitempty" name:"MAUCount"`

	// Data update time. Only has a value when MAUCount is greater than 0.
	UpdateTime *int64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type MAUDetail struct {
	// Mini program name.
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// MAU details.
	DataList []*MAULineChartData `json:"DataList,omitnil,omitempty" name:"DataList"`
}

type MAUDetailData struct {
	// Date.
	DataTime *string `json:"DataTime,omitnil,omitempty" name:"DataTime"`

	// Mini program name.
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// Mini program category.
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// Estimated revenue.
	EstimatedEarnings *string `json:"EstimatedEarnings,omitnil,omitempty" name:"EstimatedEarnings"`

	// Number of requests.
	RequestsNumber *int64 `json:"RequestsNumber,omitnil,omitempty" name:"RequestsNumber"`

	// Number of impressions.
	Impressions *int64 `json:"Impressions,omitnil,omitempty" name:"Impressions"`

	// eCPM (effective cost per mille).
	ECPM *string `json:"ECPM,omitnil,omitempty" name:"ECPM"`

	// Number of taps.
	ClicksNumber *int64 `json:"ClicksNumber,omitnil,omitempty" name:"ClicksNumber"`
}

type MAUIndicatorCard struct {
	// Growth rate, calculated as (targetData - sourceData) / sourceData. Returns 0 when SourceMAUNum is 0.
	ComparisonRatio *string `json:"ComparisonRatio,omitnil,omitempty" name:"ComparisonRatio"`

	// Comparison result. Valid values: 1: Increase; 2: Decrease. Returns 0 when SourceMAUNum is 0.
	ComparisonResult *int64 `json:"ComparisonResult,omitnil,omitempty" name:"ComparisonResult"`

	// Previous month MAU. 
	SourceMAUNum *int64 `json:"SourceMAUNum,omitnil,omitempty" name:"SourceMAUNum"`

	// Current month MAU.
	TargetMAUNum *int64 `json:"TargetMAUNum,omitnil,omitempty" name:"TargetMAUNum"`

	// Data timestamp.
	FlushTime *int64 `json:"FlushTime,omitnil,omitempty" name:"FlushTime"`
}

type MAULineChartData struct {
	// Date in YYYYMM format.
	// Note: This field may return null, indicating that no valid values can be obtained.
	DataTime *int64 `json:"DataTime,omitnil,omitempty" name:"DataTime"`

	// MAU count. 
	// Note: This field may return null, indicating that no valid values can be obtained.
	MAUCount *string `json:"MAUCount,omitnil,omitempty" name:"MAUCount"`
}

type MNGMAULineChartData struct {
	// Date in YYYYMM format. 
	// Note: This field may return null, indicating that no valid values can be obtained.
	DataTime *int64 `json:"DataTime,omitnil,omitempty" name:"DataTime"`

	// MAU count.
	// Note: This field may return null, indicating that no valid values can be obtained.
	MAUCount *int64 `json:"MAUCount,omitnil,omitempty" name:"MAUCount"`

	// Last modified time.
	UpdateTime *int64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type MNGPaymentOverview struct {
	// ARPPU. Calculated as: paying revenue / paying users * 100%.
	ARPPu *string `json:"ARPPu,omitnil,omitempty" name:"ARPPu"`

	// Data time in YYYYMMDD format.
	DataTime *string `json:"DataTime,omitnil,omitempty" name:"DataTime"`

	// New paying user ratio. Calculated as: NewUserNum / OrderUserNum * 100%.
	NewPaidUseRatio *string `json:"NewPaidUseRatio,omitnil,omitempty" name:"NewPaidUseRatio"`

	// Number of new paying users.
	NewPaidUserNum *int64 `json:"NewPaidUserNum,omitnil,omitempty" name:"NewPaidUserNum"`

	// Total payment amount from new users.
	NewUserPaidAmount *string `json:"NewUserPaidAmount,omitnil,omitempty" name:"NewUserPaidAmount"`

	// Total payment amount.
	PaidAmount *string `json:"PaidAmount,omitnil,omitempty" name:"PaidAmount"`

	// Number of paying users.
	PaidUserNum *int64 `json:"PaidUserNum,omitnil,omitempty" name:"PaidUserNum"`

	// Refund amount.
	RefundAmount *string `json:"RefundAmount,omitnil,omitempty" name:"RefundAmount"`

	// Number of refund orders.
	RefundNum *int64 `json:"RefundNum,omitnil,omitempty" name:"RefundNum"`

	// Last modified time (timestamp in seconds).
	UpdateTime *int64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type MNGSubscribeMessageTemplateDetailResp struct {
	// <p>Subscription message template ID.</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>Subscription message template title.</p>
	TemplateTitle *string `json:"TemplateTitle,omitnil,omitempty" name:"TemplateTitle"`

	// <p>Subscription message template title in multiple languages.</p>
	TitleList []*I18nItem `json:"TitleList,omitnil,omitempty" name:"TitleList"`

	// <p>Subscription message template default language.</p>
	DefaultLang *string `json:"DefaultLang,omitnil,omitempty" name:"DefaultLang"`

	// <p>Subscription message template supported languages.</p>
	Languages []*string `json:"Languages,omitnil,omitempty" name:"Languages"`

	// <p>Subscription message template keywords.</p>
	KeywordList []*DescribeMNGSubscribeMessageTemplateLibraryKeywordData `json:"KeywordList,omitnil,omitempty" name:"KeywordList"`

	// <p>Mini game name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini game icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Template type. Valid values: 2: One-time message; 3: Long-term subscription message.</p>
	TemplateType *int64 `json:"TemplateType,omitnil,omitempty" name:"TemplateType"`
}

type MNGTypeDefine struct {
	// <p>Mini game category name.</p>
	TypeName *string `json:"TypeName,omitnil,omitempty" name:"TypeName"`

	// <p>Mini game category.</p>
	TypeValue []*string `json:"TypeValue,omitnil,omitempty" name:"TypeValue"`

	// <p>Category ID.</p>
	TypeId *int64 `json:"TypeId,omitnil,omitempty" name:"TypeId"`

	// <p>Creation time.</p>
	CreateTime *int64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>Creator.</p>
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// <p>Whether it is a system category.</p>
	IsSystem *bool `json:"IsSystem,omitnil,omitempty" name:"IsSystem"`
}

type MNPAdOverview struct {
	// Estimated revenue.
	// Note: This field may return null, indicating that no valid values can be obtained.
	EstimatedEarnings *string `json:"EstimatedEarnings,omitnil,omitempty" name:"EstimatedEarnings"`

	// eCPM (effective cost per mille).
	// Note: This field may return null, indicating that no valid values can be obtained.
	ECPM *string `json:"ECPM,omitnil,omitempty" name:"ECPM"`

	// Number of requests.
	// Note: This field may return null, indicating that no valid values can be obtained.
	RequestsNumber *int64 `json:"RequestsNumber,omitnil,omitempty" name:"RequestsNumber"`

	// Number of impressions.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Impressions *int64 `json:"Impressions,omitnil,omitempty" name:"Impressions"`

	// Number of taps.
	// Note: This field may return null, indicating that no valid values can be obtained.
	ClicksNumber *int64 `json:"ClicksNumber,omitnil,omitempty" name:"ClicksNumber"`
}

type MNPAdvertisingOverview struct {
	// Data.
	// Note: This field may return null, indicating that no valid values can be obtained.
	OverviewData *MNPAdOverview `json:"OverviewData,omitnil,omitempty" name:"OverviewData"`
}

type MNPDetailI18nVO struct {
	// <p>Language ID.</p>
	ID *int64 `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>Language type. Valid values: en-US: English; zh-CN: Simplified Chinese; zh-Hant: Traditional Chinese; fr-FR: French; ar-SA: Arabic; id-ID: Indonesian; vi-VN: Vietnamese. Default value: en-US.</p>
	Lang *string `json:"Lang,omitnil,omitempty" name:"Lang"`

	// <p>Whether this is the default language. Valid values: 0: No; 1: Yes. Default value: 0.</p>
	IsDefault *int64 `json:"IsDefault,omitnil,omitempty" name:"IsDefault"`

	// <p>Mini program name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini program introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`
}

type MNPI18NSyncDto struct {
	// Language type. Valid values: en-US: English; zh-CN: Simplified Chinese; zh-Hant: Traditional Chinese; fr-FR: French; ar-SA: Arabic; id-ID: Indonesian; vi-VN: Vietnamese.
	Lang *string `json:"Lang,omitnil,omitempty" name:"Lang"`

	// <p>Whether this is the default language. Valid values: 0: No; 1: Yes. Default value: 0.</p>
	IsDefault *int64 `json:"IsDefault,omitnil,omitempty" name:"IsDefault"`

	// <p>Mini program name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini program introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`
}

type MNPPaymentOverview struct {
	// Mini program count with orders.
	// Note: This field may return null, indicating that no valid values can be obtained.
	OrderMNPNum *int64 `json:"OrderMNPNum,omitnil,omitempty" name:"OrderMNPNum"`

	// Total orders.
	// 
	// Note: This field may return null, indicating that no valid values can be obtained.
	OrderNum *int64 `json:"OrderNum,omitnil,omitempty" name:"OrderNum"`

	// Total paid orders.
	// 
	// Note: This field may return null, indicating that no valid values can be obtained.
	OrderPaidNum *int64 `json:"OrderPaidNum,omitnil,omitempty" name:"OrderPaidNum"`

	// Number of refund orders.
	// 
	// Note: This field may return null, indicating that no valid values can be obtained.
	OrderRefundNum *int64 `json:"OrderRefundNum,omitnil,omitempty" name:"OrderRefundNum"`

	// Total unpaid orders.
	// Note: This field may return null, indicating that no valid values can be obtained.
	OrderUnpaidNum *int64 `json:"OrderUnpaidNum,omitnil,omitempty" name:"OrderUnpaidNum"`

	// Total order users.
	// Note: This field may return null, indicating that no valid values can be obtained.
	OrderUserNum *int64 `json:"OrderUserNum,omitnil,omitempty" name:"OrderUserNum"`

	// Total paying users.
	// Note: This field may return null, indicating that no valid values can be obtained.
	PaidUserNum *int64 `json:"PaidUserNum,omitnil,omitempty" name:"PaidUserNum"`

	// Amount paid.
	// Note: This field may return null, indicating that no valid values can be obtained.
	PaidAmount *string `json:"PaidAmount,omitnil,omitempty" name:"PaidAmount"`

	// Total amount refunded.
	// Note: This field may return null, indicating that no valid values can be obtained.
	RefundAmount *string `json:"RefundAmount,omitnil,omitempty" name:"RefundAmount"`

	// Total order amount.
	// Note: This field may return null, indicating that no valid values can be obtained.
	TotalAmount *string `json:"TotalAmount,omitnil,omitempty" name:"TotalAmount"`

	// Unpaid amount.
	// Note: This field may return null, indicating that no valid values can be obtained.
	UnpaidAmount *string `json:"UnpaidAmount,omitnil,omitempty" name:"UnpaidAmount"`

	// Timestamp.
	// Note: This field may return null, indicating that no valid values can be obtained.
	UpdateTime *int64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// Data time.
	// Note: This field may return null, indicating that no valid values can be obtained.
	DataTime *string `json:"DataTime,omitnil,omitempty" name:"DataTime"`
}

type MNPSubscribeMessageTemplateDetailResp struct {
	// <p>Subscription message template ID.</p>
	TemplateId *string `json:"TemplateId,omitnil,omitempty" name:"TemplateId"`

	// <p>Subscription message template title.</p>
	TemplateTitle *string `json:"TemplateTitle,omitnil,omitempty" name:"TemplateTitle"`

	// <p>Subscription message template title in multiple languages.</p>
	TitleList []*I18nItem `json:"TitleList,omitnil,omitempty" name:"TitleList"`

	// <p>Subscription message template default language.</p>
	DefaultLang *string `json:"DefaultLang,omitnil,omitempty" name:"DefaultLang"`

	// <p>Subscription message template supported languages.</p>
	Languages []*string `json:"Languages,omitnil,omitempty" name:"Languages"`

	// <p>Subscription message template keywords.</p>
	KeywordList []*DescribeSubscribeMessageTemplateLibraryKeywordData `json:"KeywordList,omitnil,omitempty" name:"KeywordList"`

	// <p>Mini program name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini program icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Template type. Valid values: 2: One-time message; 3: Long-term subscription message.</p>
	TemplateType *int64 `json:"TemplateType,omitnil,omitempty" name:"TemplateType"`
}

type MNPTypeDefine struct {
	// Mini program category name.
	TypeName *string `json:"TypeName,omitnil,omitempty" name:"TypeName"`

	// Mini program category values.
	TypeValue []*string `json:"TypeValue,omitnil,omitempty" name:"TypeValue"`

	// Category ID.
	TypeId *int64 `json:"TypeId,omitnil,omitempty" name:"TypeId"`

	// Creation time.
	CreateTime *int64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// Creator.
	CreateUser *string `json:"CreateUser,omitnil,omitempty" name:"CreateUser"`

	// Whether it is a system category.
	IsSystem *bool `json:"IsSystem,omitnil,omitempty" name:"IsSystem"`
}

type MNPVersionSubPackageInfo struct {
	// <p>Package name.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Package size.</p>
	Size *int64 `json:"Size,omitnil,omitempty" name:"Size"`
}

type MerchantBindApprovalResp struct {
	// <p>Operation response result. A value of true indicates that the operation succeeded.</p>
	ApprovalResult *bool `json:"ApprovalResult,omitnil,omitempty" name:"ApprovalResult"`

	// <p>Approval number. Required as an input parameter when calling the API to approve merchant binding.</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

// Predefined struct for user
type ModifyApplicationConfigRequestParams struct {
	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp configuration ID.
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// Package name. Corresponds to the package name on Android and the bundle ID on iOS.
	AppKey *string `json:"AppKey,omitnil,omitempty" name:"AppKey"`

	// Superapp URL.
	AppURL *string `json:"AppURL,omitnil,omitempty" name:"AppURL"`
}

type ModifyApplicationConfigRequest struct {
	*tchttp.BaseRequest
	
	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Superapp configuration ID.
	Id *int64 `json:"Id,omitnil,omitempty" name:"Id"`

	// Package name. Corresponds to the package name on Android and the bundle ID on iOS.
	AppKey *string `json:"AppKey,omitnil,omitempty" name:"AppKey"`

	// Superapp URL.
	AppURL *string `json:"AppURL,omitnil,omitempty" name:"AppURL"`
}

func (r *ModifyApplicationConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApplicationConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApplicationId")
	delete(f, "PlatformId")
	delete(f, "Id")
	delete(f, "AppKey")
	delete(f, "AppURL")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyApplicationConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApplicationConfigResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyApplicationConfigResponse struct {
	*tchttp.BaseResponse
	Response *ModifyApplicationConfigResponseParams `json:"Response"`
}

func (r *ModifyApplicationConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApplicationConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApplicationRequestParams struct {
	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Superapp name.
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// Superapp introduction.
	Intro *string `json:"Intro,omitnil,omitempty" name:"Intro"`

	// Superapp icon.
	Logo *string `json:"Logo,omitnil,omitempty" name:"Logo"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Android app package name.
	//
	// Deprecated: AndroidAppKey is deprecated.
	AndroidAppKey *string `json:"AndroidAppKey,omitnil,omitempty" name:"AndroidAppKey"`

	// iOS app bundle ID.
	//
	// Deprecated: IosAppKey is deprecated.
	IosAppKey *string `json:"IosAppKey,omitnil,omitempty" name:"IosAppKey"`

	// Remarks.
	//
	// Deprecated: Remark is deprecated.
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// Scheme.
	Scheme *string `json:"Scheme,omitnil,omitempty" name:"Scheme"`
}

type ModifyApplicationRequest struct {
	*tchttp.BaseRequest
	
	// Superapp ID.
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// Superapp name.
	ApplicationName *string `json:"ApplicationName,omitnil,omitempty" name:"ApplicationName"`

	// Superapp introduction.
	Intro *string `json:"Intro,omitnil,omitempty" name:"Intro"`

	// Superapp icon.
	Logo *string `json:"Logo,omitnil,omitempty" name:"Logo"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Android app package name.
	AndroidAppKey *string `json:"AndroidAppKey,omitnil,omitempty" name:"AndroidAppKey"`

	// iOS app bundle ID.
	IosAppKey *string `json:"IosAppKey,omitnil,omitempty" name:"IosAppKey"`

	// Remarks.
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// Scheme.
	Scheme *string `json:"Scheme,omitnil,omitempty" name:"Scheme"`
}

func (r *ModifyApplicationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApplicationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApplicationId")
	delete(f, "ApplicationName")
	delete(f, "Intro")
	delete(f, "Logo")
	delete(f, "PlatformId")
	delete(f, "AndroidAppKey")
	delete(f, "IosAppKey")
	delete(f, "Remark")
	delete(f, "Scheme")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyApplicationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyApplicationResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyApplicationResponse struct {
	*tchttp.BaseResponse
	Response *ModifyApplicationResponseParams `json:"Response"`
}

func (r *ModifyApplicationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyApplicationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGlobalDomainRequestParams struct {
	// Domain ID.
	DomainId *int64 `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// Domain URL.
	DomainUrl *string `json:"DomainUrl,omitnil,omitempty" name:"DomainUrl"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type ModifyGlobalDomainRequest struct {
	*tchttp.BaseRequest
	
	// Domain ID.
	DomainId *int64 `json:"DomainId,omitnil,omitempty" name:"DomainId"`

	// Domain URL.
	DomainUrl *string `json:"DomainUrl,omitnil,omitempty" name:"DomainUrl"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *ModifyGlobalDomainRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGlobalDomainRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DomainId")
	delete(f, "DomainUrl")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyGlobalDomainRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGlobalDomainResponseParams struct {
	// Response data.
	Data *GlobalDomainModifyRespResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyGlobalDomainResponse struct {
	*tchttp.BaseResponse
	Response *ModifyGlobalDomainResponseParams `json:"Response"`
}

func (r *ModifyGlobalDomainResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGlobalDomainResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMNGAppSecretStatusRequestParams struct {
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Operation status. Valid values: 1: Freeze; 2: Unfreeze.</p>
	SecretStatus *int64 `json:"SecretStatus,omitnil,omitempty" name:"SecretStatus"`
}

type ModifyMNGAppSecretStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Operation status. Valid values: 1: Freeze; 2: Unfreeze.</p>
	SecretStatus *int64 `json:"SecretStatus,omitnil,omitempty" name:"SecretStatus"`
}

func (r *ModifyMNGAppSecretStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMNGAppSecretStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "SecretStatus")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyMNGAppSecretStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type ModifyMNGAppSecretStatusResp struct {
	// <p>Operation result.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`
}

// Predefined struct for user
type ModifyMNGAppSecretStatusResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *ModifyMNGAppSecretStatusResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyMNGAppSecretStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyMNGAppSecretStatusResponseParams `json:"Response"`
}

func (r *ModifyMNGAppSecretStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMNGAppSecretStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMNGDomainRequestParams struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>List of domains.</p>
	Domain []*CreateDomainParam `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type ModifyMNGDomainRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>List of domains.</p>
	Domain []*CreateDomainParam `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *ModifyMNGDomainRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMNGDomainRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyMNGDomainRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMNGDomainResponseParams struct {
	// <p>Response data.</p>
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyMNGDomainResponse struct {
	*tchttp.BaseResponse
	Response *ModifyMNGDomainResponseParams `json:"Response"`
}

func (r *ModifyMNGDomainResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMNGDomainResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMNGRequestParams struct {
	// <p>Mini game category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Mini game name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini game introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Mini game description.</p>
	MNPDesc *string `json:"MNPDesc,omitnil,omitempty" name:"MNPDesc"`

	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini game icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini game name and introduction in multiple languages.</p>
	I18nList []*MNPI18NSyncDto `json:"I18nList,omitnil,omitempty" name:"I18nList"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItemReq `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`
}

type ModifyMNGRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini game category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Mini game name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini game introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Mini game description.</p>
	MNPDesc *string `json:"MNPDesc,omitnil,omitempty" name:"MNPDesc"`

	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini game icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini game name and introduction in multiple languages.</p>
	I18nList []*MNPI18NSyncDto `json:"I18nList,omitnil,omitempty" name:"I18nList"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItemReq `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`
}

func (r *ModifyMNGRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMNGRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPType")
	delete(f, "MNPName")
	delete(f, "MNPIntro")
	delete(f, "MNPDesc")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "MNPIcon")
	delete(f, "I18nList")
	delete(f, "AgeRatings")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyMNGRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMNGResponseParams struct {
	// <p>Response data.</p>
	Data *ResourceIdInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyMNGResponse struct {
	*tchttp.BaseResponse
	Response *ModifyMNGResponseParams `json:"Response"`
}

func (r *ModifyMNGResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMNGResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMNPAppSecretStatusRequestParams struct {
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Operation status. Valid values: 1: Freeze; 2: Unfreeze.</p>
	SecretStatus *int64 `json:"SecretStatus,omitnil,omitempty" name:"SecretStatus"`
}

type ModifyMNPAppSecretStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Operation status. Valid values: 1: Freeze; 2: Unfreeze.</p>
	SecretStatus *int64 `json:"SecretStatus,omitnil,omitempty" name:"SecretStatus"`
}

func (r *ModifyMNPAppSecretStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMNPAppSecretStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "SecretStatus")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyMNPAppSecretStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type ModifyMNPAppSecretStatusResp struct {
	// <p>Operation result.</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`
}

// Predefined struct for user
type ModifyMNPAppSecretStatusResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *ModifyMNPAppSecretStatusResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyMNPAppSecretStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyMNPAppSecretStatusResponseParams `json:"Response"`
}

func (r *ModifyMNPAppSecretStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMNPAppSecretStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMNPDomainRequestParams struct {
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Domain list.
	Domain []*CreateDomainParam `json:"Domain,omitnil,omitempty" name:"Domain"`
}

type ModifyMNPDomainRequest struct {
	*tchttp.BaseRequest
	
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Domain list.
	Domain []*CreateDomainParam `json:"Domain,omitnil,omitempty" name:"Domain"`
}

func (r *ModifyMNPDomainRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMNPDomainRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "Domain")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyMNPDomainRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMNPDomainResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyMNPDomainResponse struct {
	*tchttp.BaseResponse
	Response *ModifyMNPDomainResponseParams `json:"Response"`
}

func (r *ModifyMNPDomainResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMNPDomainResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMNPRequestParams struct {
	// <p>Mini program category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Mini program name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini program introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Mini program description.</p>
	MNPDesc *string `json:"MNPDesc,omitnil,omitempty" name:"MNPDesc"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini program name and introduction in multiple languages.</p>
	I18nList []*MNPI18NSyncDto `json:"I18nList,omitnil,omitempty" name:"I18nList"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItemReq `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`
}

type ModifyMNPRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini program category.</p>
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// <p>Mini program name.</p>
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// <p>Mini program introduction.</p>
	MNPIntro *string `json:"MNPIntro,omitnil,omitempty" name:"MNPIntro"`

	// <p>Mini program description.</p>
	MNPDesc *string `json:"MNPDesc,omitnil,omitempty" name:"MNPDesc"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program icon.</p>
	MNPIcon *string `json:"MNPIcon,omitnil,omitempty" name:"MNPIcon"`

	// <p>Mini program name and introduction in multiple languages.</p>
	I18nList []*MNPI18NSyncDto `json:"I18nList,omitnil,omitempty" name:"I18nList"`

	// <p>Age rating information.</p>
	AgeRatings []*AgeRatingItemReq `json:"AgeRatings,omitnil,omitempty" name:"AgeRatings"`
}

func (r *ModifyMNPRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMNPRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPType")
	delete(f, "MNPName")
	delete(f, "MNPIntro")
	delete(f, "MNPDesc")
	delete(f, "MNPId")
	delete(f, "PlatformId")
	delete(f, "MNPIcon")
	delete(f, "I18nList")
	delete(f, "AgeRatings")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyMNPRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyMNPResponseParams struct {
	// <p>Response data.</p>
	Data *ResourceIdInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyMNPResponse struct {
	*tchttp.BaseResponse
	Response *ModifyMNPResponseParams `json:"Response"`
}

func (r *ModifyMNPResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyMNPResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyTeamMemberRequestParams struct {
	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// User ID.
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// Role ID.
	RoleId *int64 `json:"RoleId,omitnil,omitempty" name:"RoleId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type ModifyTeamMemberRequest struct {
	*tchttp.BaseRequest
	
	// Team ID.
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// User ID.
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// Role ID.
	RoleId *int64 `json:"RoleId,omitnil,omitempty" name:"RoleId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *ModifyTeamMemberRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyTeamMemberRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamId")
	delete(f, "UserId")
	delete(f, "RoleId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyTeamMemberRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyTeamMemberResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyTeamMemberResponse struct {
	*tchttp.BaseResponse
	Response *ModifyTeamMemberResponseParams `json:"Response"`
}

func (r *ModifyTeamMemberResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyTeamMemberResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyTeamRequestParams struct {
	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Team name.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Team admin.</p>
	AdminUserId *string `json:"AdminUserId,omitnil,omitempty" name:"AdminUserId"`

	// <p>Team admin user IDs.</p>
	AdminUserIds []*string `json:"AdminUserIds,omitnil,omitempty" name:"AdminUserIds"`
}

type ModifyTeamRequest struct {
	*tchttp.BaseRequest
	
	// <p>Team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Team name.</p>
	TeamName *string `json:"TeamName,omitnil,omitempty" name:"TeamName"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Team admin.</p>
	AdminUserId *string `json:"AdminUserId,omitnil,omitempty" name:"AdminUserId"`

	// <p>Team admin user IDs.</p>
	AdminUserIds []*string `json:"AdminUserIds,omitnil,omitempty" name:"AdminUserIds"`
}

func (r *ModifyTeamRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyTeamRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TeamId")
	delete(f, "TeamName")
	delete(f, "PlatformId")
	delete(f, "AdminUserId")
	delete(f, "AdminUserIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyTeamRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyTeamResponseParams struct {
	// <p>Response data.</p>
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyTeamResponse struct {
	*tchttp.BaseResponse
	Response *ModifyTeamResponseParams `json:"Response"`
}

func (r *ModifyTeamResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyTeamResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserRequestParams struct {
	// User ID.
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// User name.
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// User account type. Valid values: 2: Platform administrator; 3: Regular member.
	AccountType *int64 `json:"AccountType,omitnil,omitempty" name:"AccountType"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type ModifyUserRequest struct {
	*tchttp.BaseRequest
	
	// User ID.
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// User name.
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// User account type. Valid values: 2: Platform administrator; 3: Regular member.
	AccountType *int64 `json:"AccountType,omitnil,omitempty" name:"AccountType"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *ModifyUserRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "UserId")
	delete(f, "UserName")
	delete(f, "AccountType")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyUserRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUserResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyUserResponse struct {
	*tchttp.BaseResponse
	Response *ModifyUserResponseParams `json:"Response"`
}

func (r *ModifyUserResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUserResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Overview struct {
	// Number of superapps.
	AppNum *int64 `json:"AppNum,omitnil,omitempty" name:"AppNum"`

	// Number of teams.
	CorpNum *int64 `json:"CorpNum,omitnil,omitempty" name:"CorpNum"`

	// Refresh timestamp.
	FlushTime *string `json:"FlushTime,omitnil,omitempty" name:"FlushTime"`

	// Number of mini programs.
	MiniAppNum *int64 `json:"MiniAppNum,omitnil,omitempty" name:"MiniAppNum"`

	// Number of mini games.
	MiniGameNum *int64 `json:"MiniGameNum,omitnil,omitempty" name:"MiniGameNum"`

	// Number of mini game visits.
	MiniGameVisitNum *int64 `json:"MiniGameVisitNum,omitnil,omitempty" name:"MiniGameVisitNum"`

	// Number of mini program updates.
	UpdateNum *int64 `json:"UpdateNum,omitnil,omitempty" name:"UpdateNum"`

	// Number of mini program visits.
	VisitNum *int64 `json:"VisitNum,omitnil,omitempty" name:"VisitNum"`
}

type OverviewDetail struct {
	// Time.
	DataTime *string `json:"DataTime,omitnil,omitempty" name:"DataTime"`

	// Name.
	MNPName *string `json:"MNPName,omitnil,omitempty" name:"MNPName"`

	// Category.
	MNPType *string `json:"MNPType,omitnil,omitempty" name:"MNPType"`

	// Estimated revenue.
	EstimatedEarnings *string `json:"EstimatedEarnings,omitnil,omitempty" name:"EstimatedEarnings"`

	// Number of requests.
	RequestsNumber *int64 `json:"RequestsNumber,omitnil,omitempty" name:"RequestsNumber"`

	// Number of impressions.
	Impressions *int64 `json:"Impressions,omitnil,omitempty" name:"Impressions"`

	// eCPM (effective cost per mille).
	ECPM *string `json:"ECPM,omitnil,omitempty" name:"ECPM"`

	// Number of taps.
	ClicksNumber *int64 `json:"ClicksNumber,omitnil,omitempty" name:"ClicksNumber"`
}

type PaymentActiveRetention struct {
	// Day 1 active retention of paying users.
	OneDayRetentionUsers *int64 `json:"OneDayRetentionUsers,omitnil,omitempty" name:"OneDayRetentionUsers"`

	// Day 2 active retention of paying users.
	TwoDayRetentionUsers *int64 `json:"TwoDayRetentionUsers,omitnil,omitempty" name:"TwoDayRetentionUsers"`

	// Day 3 active retention of paying users.
	ThreeDayRetentionUsers *int64 `json:"ThreeDayRetentionUsers,omitnil,omitempty" name:"ThreeDayRetentionUsers"`

	// Day 4 active retention of paying users.
	FourDayRetentionUsers *int64 `json:"FourDayRetentionUsers,omitnil,omitempty" name:"FourDayRetentionUsers"`

	// Day 5 active retention of paying users.
	FiveDayRetentionUsers *int64 `json:"FiveDayRetentionUsers,omitnil,omitempty" name:"FiveDayRetentionUsers"`

	// Day 6 active retention of paying users.
	SixDayRetentionUsers *int64 `json:"SixDayRetentionUsers,omitnil,omitempty" name:"SixDayRetentionUsers"`

	// Day 7 active retention of paying users.
	SevenDayRetentionUsers *int64 `json:"SevenDayRetentionUsers,omitnil,omitempty" name:"SevenDayRetentionUsers"`

	// Day 14 active retention of paying users.
	FourteenDayRetentionUsers *int64 `json:"FourteenDayRetentionUsers,omitnil,omitempty" name:"FourteenDayRetentionUsers"`

	// Day 15 active retention of paying users.
	FifteenDayRetentionUsers *int64 `json:"FifteenDayRetentionUsers,omitnil,omitempty" name:"FifteenDayRetentionUsers"`

	// Day 30 active retention of paying users.
	ThirtyDayRetentionUsers *int64 `json:"ThirtyDayRetentionUsers,omitnil,omitempty" name:"ThirtyDayRetentionUsers"`

	// Number of paying users.
	PaymentUserNum *int64 `json:"PaymentUserNum,omitnil,omitempty" name:"PaymentUserNum"`

	// Data time in YYYYMMDD format.
	DataTime *string `json:"DataTime,omitnil,omitempty" name:"DataTime"`
}

type PaymentDetail struct {
	// Date in YYYYMMDD format.
	DataTime *string `json:"DataTime,omitnil,omitempty" name:"DataTime"`

	// Mini program count with orders.
	OrderMNPNum *int64 `json:"OrderMNPNum,omitnil,omitempty" name:"OrderMNPNum"`

	// Total orders.
	OrderNum *int64 `json:"OrderNum,omitnil,omitempty" name:"OrderNum"`

	// Paid orders.
	OrderPaidNum *int64 `json:"OrderPaidNum,omitnil,omitempty" name:"OrderPaidNum"`

	// Number of refund orders.
	OrderRefundNum *int64 `json:"OrderRefundNum,omitnil,omitempty" name:"OrderRefundNum"`

	// Total unpaid orders.
	OrderUnpaidNum *int64 `json:"OrderUnpaidNum,omitnil,omitempty" name:"OrderUnpaidNum"`

	// Number of ordering users (by OpenID).
	OrderUserNum *int64 `json:"OrderUserNum,omitnil,omitempty" name:"OrderUserNum"`

	// Amount paid.
	PaidAmount *string `json:"PaidAmount,omitnil,omitempty" name:"PaidAmount"`

	// Amount refunded.
	RefundAmount *string `json:"RefundAmount,omitnil,omitempty" name:"RefundAmount"`

	// Total amount.
	TotalAmount *string `json:"TotalAmount,omitnil,omitempty" name:"TotalAmount"`

	// Unpaid amount.
	UnpaidAmount *string `json:"UnpaidAmount,omitnil,omitempty" name:"UnpaidAmount"`

	// Data update timestamp.
	UpdateTime *int64 `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type PresetResp struct {
	// RSA public key.
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`
}

// Predefined struct for user
type ProcessMNPApprovalRequestParams struct {
	// Approval number.
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Approval details.
	ApprovalItems []*ApprovalItem `json:"ApprovalItems,omitnil,omitempty" name:"ApprovalItems"`
}

type ProcessMNPApprovalRequest struct {
	*tchttp.BaseRequest
	
	// Approval number.
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Approval details.
	ApprovalItems []*ApprovalItem `json:"ApprovalItems,omitnil,omitempty" name:"ApprovalItems"`
}

func (r *ProcessMNPApprovalRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ProcessMNPApprovalRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApprovalNo")
	delete(f, "PlatformId")
	delete(f, "ApprovalItems")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ProcessMNPApprovalRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ProcessMNPApprovalResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ProcessMNPApprovalResponse struct {
	*tchttp.BaseResponse
	Response *ProcessMNPApprovalResponseParams `json:"Response"`
}

func (r *ProcessMNPApprovalResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ProcessMNPApprovalResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ProcessMNPSensitiveAPIPermissionApprovalRequestParams struct {
	// Approval number.
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// Approval status. Valid values: 1: Processing; 20: Rejected; 30: Approved.
	ApprovalStatus *int64 `json:"ApprovalStatus,omitnil,omitempty" name:"ApprovalStatus"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Approval note.
	ApprovalNote *string `json:"ApprovalNote,omitnil,omitempty" name:"ApprovalNote"`
}

type ProcessMNPSensitiveAPIPermissionApprovalRequest struct {
	*tchttp.BaseRequest
	
	// Approval number.
	ApprovalNo *string `json:"ApprovalNo,omitnil,omitempty" name:"ApprovalNo"`

	// Approval status. Valid values: 1: Processing; 20: Rejected; 30: Approved.
	ApprovalStatus *int64 `json:"ApprovalStatus,omitnil,omitempty" name:"ApprovalStatus"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Approval note.
	ApprovalNote *string `json:"ApprovalNote,omitnil,omitempty" name:"ApprovalNote"`
}

func (r *ProcessMNPSensitiveAPIPermissionApprovalRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ProcessMNPSensitiveAPIPermissionApprovalRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ApprovalNo")
	delete(f, "ApprovalStatus")
	delete(f, "PlatformId")
	delete(f, "ApprovalNote")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ProcessMNPSensitiveAPIPermissionApprovalRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ProcessMNPSensitiveAPIPermissionApprovalResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ProcessMNPSensitiveAPIPermissionApprovalResponse struct {
	*tchttp.BaseResponse
	Response *ProcessMNPSensitiveAPIPermissionApprovalResponseParams `json:"Response"`
}

func (r *ProcessMNPSensitiveAPIPermissionApprovalResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ProcessMNPSensitiveAPIPermissionApprovalResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type QueryMNGOnlineVersionResp struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Version number.</p>
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`

	// <p>Version ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>Version note.</p>
	MNPVersionNote *string `json:"MNPVersionNote,omitnil,omitempty" name:"MNPVersionNote"`

	// <p>Last modified time.</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

// Predefined struct for user
type QueryMNPMerchantInfoRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	QueryTeamID *string `json:"QueryTeamID,omitnil,omitempty" name:"QueryTeamID"`
}

type QueryMNPMerchantInfoRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	QueryTeamID *string `json:"QueryTeamID,omitnil,omitempty" name:"QueryTeamID"`
}

func (r *QueryMNPMerchantInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryMNPMerchantInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "QueryTeamID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "QueryMNPMerchantInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type QueryMNPMerchantInfoResponseParams struct {
	// <p>Response parameters structure for querying the merchant approval status of a mini program team.</p>
	Data *DescribeMNPTeamMerchantInfoRes `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type QueryMNPMerchantInfoResponse struct {
	*tchttp.BaseResponse
	Response *QueryMNPMerchantInfoResponseParams `json:"Response"`
}

func (r *QueryMNPMerchantInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *QueryMNPMerchantInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type QueryOnlineVersionResp struct {
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Version number.
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`

	// Version ID.
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// Version note.
	MNPVersionNote *string `json:"MNPVersionNote,omitnil,omitempty" name:"MNPVersionNote"`

	// Last modified time.
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

// Predefined struct for user
type ReleaseMNGVersionRequestParams struct {
	// <p>Mini game version ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type ReleaseMNGVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini game version ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *ReleaseMNGVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReleaseMNGVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPVersionId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ReleaseMNGVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ReleaseMNGVersionResponseParams struct {
	// <p>Response data.</p>
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ReleaseMNGVersionResponse struct {
	*tchttp.BaseResponse
	Response *ReleaseMNGVersionResponseParams `json:"Response"`
}

func (r *ReleaseMNGVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReleaseMNGVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ReleaseMNPVersionRequestParams struct {
	// Mini program version ID.
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type ReleaseMNPVersionRequest struct {
	*tchttp.BaseRequest
	
	// Mini program version ID.
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *ReleaseMNPVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReleaseMNPVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPVersionId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ReleaseMNPVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ReleaseMNPVersionResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ReleaseMNPVersionResponse struct {
	*tchttp.BaseResponse
	Response *ReleaseMNPVersionResponseParams `json:"Response"`
}

func (r *ReleaseMNPVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ReleaseMNPVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveMNGRequestParams struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type RemoveMNGRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *RemoveMNGRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveMNGRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RemoveMNGRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveMNGResponseParams struct {
	// <p>Response data.</p>
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RemoveMNGResponse struct {
	*tchttp.BaseResponse
	Response *RemoveMNGResponseParams `json:"Response"`
}

func (r *RemoveMNGResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveMNGResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveMNPRequestParams struct {
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type RemoveMNPRequest struct {
	*tchttp.BaseRequest
	
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *RemoveMNPRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveMNPRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RemoveMNPRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveMNPResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RemoveMNPResponse struct {
	*tchttp.BaseResponse
	Response *RemoveMNPResponseParams `json:"Response"`
}

func (r *RemoveMNPResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveMNPResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ReportDataResult struct {
	// <p>Base64-encoded result data.</p>
	DataResult *string `json:"DataResult,omitnil,omitempty" name:"DataResult"`

	// <p>Executed SQL statement.</p>
	ExecSql *string `json:"ExecSql,omitnil,omitempty" name:"ExecSql"`

	// <p>Execution duration, in milliseconds.</p>
	ExecTime *int64 `json:"ExecTime,omitnil,omitempty" name:"ExecTime"`

	// <p>Metric ID.</p>
	IndexId *string `json:"IndexId,omitnil,omitempty" name:"IndexId"`
}

// Predefined struct for user
type RequestPaymentEnableRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Note for requesting payment activation.</p>
	ApplyNote *string `json:"ApplyNote,omitnil,omitempty" name:"ApplyNote"`
}

type RequestPaymentEnableRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Note for requesting payment activation.</p>
	ApplyNote *string `json:"ApplyNote,omitnil,omitempty" name:"ApplyNote"`
}

func (r *RequestPaymentEnableRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RequestPaymentEnableRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "MNPId")
	delete(f, "ApplyNote")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RequestPaymentEnableRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RequestPaymentEnableResponseParams struct {
	// <p>Response parameters structure for mini program payment activation. The returned approval number is required when calling the API to approve payment activation.</p>
	Data *ChangePaymentV2BindMerchantRes `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RequestPaymentEnableResponse struct {
	*tchttp.BaseResponse
	Response *RequestPaymentEnableResponseParams `json:"Response"`
}

func (r *RequestPaymentEnableResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RequestPaymentEnableResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RequestPaymentMerchantBindingRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Merchant ID.</p>
	MerchantID *string `json:"MerchantID,omitnil,omitempty" name:"MerchantID"`

	// <p>Merchant name.</p>
	MerchantName *string `json:"MerchantName,omitnil,omitempty" name:"MerchantName"`
}

type RequestPaymentMerchantBindingRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program appid.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Merchant ID.</p>
	MerchantID *string `json:"MerchantID,omitnil,omitempty" name:"MerchantID"`

	// <p>Merchant name.</p>
	MerchantName *string `json:"MerchantName,omitnil,omitempty" name:"MerchantName"`
}

func (r *RequestPaymentMerchantBindingRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RequestPaymentMerchantBindingRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "TeamId")
	delete(f, "MerchantID")
	delete(f, "MerchantName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RequestPaymentMerchantBindingRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RequestPaymentMerchantBindingResponseParams struct {
	// <p>Response parameters structure for requesting payment merchant binding by a mini program team.</p>
	Data *MerchantBindApprovalResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RequestPaymentMerchantBindingResponse struct {
	*tchttp.BaseResponse
	Response *RequestPaymentMerchantBindingResponseParams `json:"Response"`
}

func (r *RequestPaymentMerchantBindingResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RequestPaymentMerchantBindingResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ResetMNGAppSecretRequestParams struct {
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type ResetMNGAppSecretRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *ResetMNGAppSecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ResetMNGAppSecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ResetMNGAppSecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type ResetMNGAppSecretResp struct {
	// <p>Mini game secret key.</p>
	SecretKey *string `json:"SecretKey,omitnil,omitempty" name:"SecretKey"`
}

// Predefined struct for user
type ResetMNGAppSecretResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *ResetMNGAppSecretResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ResetMNGAppSecretResponse struct {
	*tchttp.BaseResponse
	Response *ResetMNGAppSecretResponseParams `json:"Response"`
}

func (r *ResetMNGAppSecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ResetMNGAppSecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ResetMNPAppSecretRequestParams struct {
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

type ResetMNPAppSecretRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini program appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`
}

func (r *ResetMNPAppSecretRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ResetMNPAppSecretRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "PlatformId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ResetMNPAppSecretRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

type ResetMNPAppSecretResp struct {
	// <p>Mini program secret key.</p>
	SecretKey *string `json:"SecretKey,omitnil,omitempty" name:"SecretKey"`
}

// Predefined struct for user
type ResetMNPAppSecretResponseParams struct {
	// <p>Response data.</p>
	// Note: This field may return null, indicating that no valid values can be obtained.
	Data *ResetMNPAppSecretResp `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ResetMNPAppSecretResponse struct {
	*tchttp.BaseResponse
	Response *ResetMNPAppSecretResponseParams `json:"Response"`
}

func (r *ResetMNPAppSecretResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ResetMNPAppSecretResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ResourceIdInfo struct {
	// Resource ID returned by the operation. Valid values: 0: No preview exists; 1: Preview exists and was uploaded by the current user; 2: Preview exists and was uploaded by another user. Example value: 2940.
	ResourceId *int64 `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type ResourceIdStringInfo struct {
	// Resource ID returned by the operation.
	// Note: This field may return null, indicating that no valid values can be obtained.
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type RetentionData struct {
	// Number of active users.
	ActiveUserCount *int64 `json:"ActiveUserCount,omitnil,omitempty" name:"ActiveUserCount"`

	// Day 1 retention of active users.
	OneDayRetentionUsers *int64 `json:"OneDayRetentionUsers,omitnil,omitempty" name:"OneDayRetentionUsers"`

	// Day 2 retention of active users.
	TwoDayRetentionUsers *int64 `json:"TwoDayRetentionUsers,omitnil,omitempty" name:"TwoDayRetentionUsers"`

	// Day 3 retention of active users.
	ThreeDayRetentionUsers *int64 `json:"ThreeDayRetentionUsers,omitnil,omitempty" name:"ThreeDayRetentionUsers"`

	// Day 4 retention of active users.
	FourDayRetentionUsers *int64 `json:"FourDayRetentionUsers,omitnil,omitempty" name:"FourDayRetentionUsers"`

	// Day 5 retention of active users.
	FiveDayRetentionUsers *int64 `json:"FiveDayRetentionUsers,omitnil,omitempty" name:"FiveDayRetentionUsers"`

	// Day 6 retention of active users.
	SixDayRetentionUsers *int64 `json:"SixDayRetentionUsers,omitnil,omitempty" name:"SixDayRetentionUsers"`

	// Day 7 retention of active users.
	SevenDayRetentionUsers *int64 `json:"SevenDayRetentionUsers,omitnil,omitempty" name:"SevenDayRetentionUsers"`

	// Day 14 retention of active users.
	FourteenDayRetentionUsers *int64 `json:"FourteenDayRetentionUsers,omitnil,omitempty" name:"FourteenDayRetentionUsers"`

	// Day 30 retention of active users.
	ThirtyDayRetentionUsers *int64 `json:"ThirtyDayRetentionUsers,omitnil,omitempty" name:"ThirtyDayRetentionUsers"`

	// Number of new users.
	NewUserCount *int64 `json:"NewUserCount,omitnil,omitempty" name:"NewUserCount"`

	// Day 1 retention of new users.
	OneDayRetentionNewUsers *int64 `json:"OneDayRetentionNewUsers,omitnil,omitempty" name:"OneDayRetentionNewUsers"`

	// Day 2 retention of new users.
	TwoDayRetentionNewUsers *int64 `json:"TwoDayRetentionNewUsers,omitnil,omitempty" name:"TwoDayRetentionNewUsers"`

	// Day 3 retention of new users.
	ThreeDayRetentionNewUsers *int64 `json:"ThreeDayRetentionNewUsers,omitnil,omitempty" name:"ThreeDayRetentionNewUsers"`

	// Day 4 retention of new users.
	FourDayRetentionNewUsers *int64 `json:"FourDayRetentionNewUsers,omitnil,omitempty" name:"FourDayRetentionNewUsers"`

	// Day 5 retention of new users.
	FiveDayRetentionNewUsers *int64 `json:"FiveDayRetentionNewUsers,omitnil,omitempty" name:"FiveDayRetentionNewUsers"`

	// Day 6 retention of new users.
	SixDayRetentionNewUsers *int64 `json:"SixDayRetentionNewUsers,omitnil,omitempty" name:"SixDayRetentionNewUsers"`

	// Day 7 retention of new users.
	SevenDayRetentionNewUsers *int64 `json:"SevenDayRetentionNewUsers,omitnil,omitempty" name:"SevenDayRetentionNewUsers"`

	// Day 14 retention of new users.
	FourteenDayRetentionNewUsers *int64 `json:"FourteenDayRetentionNewUsers,omitnil,omitempty" name:"FourteenDayRetentionNewUsers"`

	// Day 30 retention of new users.
	ThirtyDayRetentionNewUsers *int64 `json:"ThirtyDayRetentionNewUsers,omitnil,omitempty" name:"ThirtyDayRetentionNewUsers"`

	// Data time in YYYYMMDD format.
	DataTime *string `json:"DataTime,omitnil,omitempty" name:"DataTime"`
}

// Predefined struct for user
type RollbackMNGVersionRequestParams struct {
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini game version ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini game version number.</p>
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`
}

type RollbackMNGVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>Mini game appid.</p>
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// <p>Mini game version ID.</p>
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini game version number.</p>
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`
}

func (r *RollbackMNGVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RollbackMNGVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "MNPVersionId")
	delete(f, "PlatformId")
	delete(f, "MNPVersion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RollbackMNGVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RollbackMNGVersionResponseParams struct {
	// <p>Response data.</p>
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RollbackMNGVersionResponse struct {
	*tchttp.BaseResponse
	Response *RollbackMNGVersionResponseParams `json:"Response"`
}

func (r *RollbackMNGVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RollbackMNGVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RollbackMNPVersionRequestParams struct {
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program version ID.
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Mini program version number.
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`
}

type RollbackMNPVersionRequest struct {
	*tchttp.BaseRequest
	
	// Mini program appid.
	MNPId *string `json:"MNPId,omitnil,omitempty" name:"MNPId"`

	// Mini program version ID.
	MNPVersionId *int64 `json:"MNPVersionId,omitnil,omitempty" name:"MNPVersionId"`

	// Platform ID.
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// Mini program version number.
	MNPVersion *string `json:"MNPVersion,omitnil,omitempty" name:"MNPVersion"`
}

func (r *RollbackMNPVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RollbackMNPVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MNPId")
	delete(f, "MNPVersionId")
	delete(f, "PlatformId")
	delete(f, "MNPVersion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RollbackMNPVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RollbackMNPVersionResponseParams struct {
	// Response data.
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RollbackMNPVersionResponse struct {
	*tchttp.BaseResponse
	Response *RollbackMNPVersionResponseParams `json:"Response"`
}

func (r *RollbackMNPVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RollbackMNPVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StringData struct {
	// String response data. 
	Data *string `json:"Data,omitnil,omitempty" name:"Data"`
}

type SubscribeMessageTemplateLibraryKeywordI18nInfoResp struct {
	// <p>Multilanguage list.</p>
	I18nList []*I18nItem `json:"I18nList,omitnil,omitempty" name:"I18nList"`
}

type TeamAdminUserInfo struct {
	// <p>Admin user ID.</p>
	AdminUserId *string `json:"AdminUserId,omitnil,omitempty" name:"AdminUserId"`

	// <p>Admin user account.</p>
	AdminUserAccount *string `json:"AdminUserAccount,omitnil,omitempty" name:"AdminUserAccount"`

	// <p>Admin username.</p>
	AdminUserName *string `json:"AdminUserName,omitnil,omitempty" name:"AdminUserName"`
}

// Predefined struct for user
type UnbindMNPPaymentMerchantRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Primary key ID, obtained from the API response of approving the merchant binding of a mini program team.</p>
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`
}

type UnbindMNPPaymentMerchantRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Mini program team ID.</p>
	TeamId *string `json:"TeamId,omitnil,omitempty" name:"TeamId"`

	// <p>Primary key ID, obtained from the API response of approving the merchant binding of a mini program team.</p>
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`
}

func (r *UnbindMNPPaymentMerchantRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindMNPPaymentMerchantRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "TeamId")
	delete(f, "ID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UnbindMNPPaymentMerchantRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnbindMNPPaymentMerchantResponseParams struct {
	// <p>Response parameters structure for the mini program team actively unbinding the merchant account.</p>
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UnbindMNPPaymentMerchantResponse struct {
	*tchttp.BaseResponse
	Response *UnbindMNPPaymentMerchantResponseParams `json:"Response"`
}

func (r *UnbindMNPPaymentMerchantResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindMNPPaymentMerchantResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnbindPaymentMerchantRequestParams struct {
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Primary key ID, obtained from the API response of approving the merchant binding of a mini program team.</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`
}

type UnbindPaymentMerchantRequest struct {
	*tchttp.BaseRequest
	
	// <p>Platform ID.</p>
	PlatformId *string `json:"PlatformId,omitnil,omitempty" name:"PlatformId"`

	// <p>Superapp ID.</p>
	ApplicationId *string `json:"ApplicationId,omitnil,omitempty" name:"ApplicationId"`

	// <p>Primary key ID, obtained from the API response of approving the merchant binding of a mini program team.</p>
	ID *uint64 `json:"ID,omitnil,omitempty" name:"ID"`
}

func (r *UnbindPaymentMerchantRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindPaymentMerchantRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PlatformId")
	delete(f, "ApplicationId")
	delete(f, "ID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UnbindPaymentMerchantRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnbindPaymentMerchantResponseParams struct {
	// <p>Response parameters structure for the superapp actively unbinding the merchant account of a mini program team.</p>
	Data *BooleanInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UnbindPaymentMerchantResponse struct {
	*tchttp.BaseResponse
	Response *UnbindPaymentMerchantResponseParams `json:"Response"`
}

func (r *UnbindPaymentMerchantResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindPaymentMerchantResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UploadFileTempSecret struct {
	// Storage bucket.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// Region.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// Upload path.
	// Note: This field may return null, indicating that no valid values can be obtained.
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// Temporary secret ID.
	// Note: This field may return null, indicating that no valid values can be obtained.
	TempSecretId *string `json:"TempSecretId,omitnil,omitempty" name:"TempSecretId"`

	// Temporary secret key.
	// Note: This field may return null, indicating that no valid values can be obtained.
	TempSecretKey *string `json:"TempSecretKey,omitnil,omitempty" name:"TempSecretKey"`

	// Token credential. 
	// Note: This field may return null, indicating that no valid values can be obtained.
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`

	// Whether global acceleration is enabled. Valid values: 0: No; 1: Yes.
	AccelerateEnable *int64 `json:"AccelerateEnable,omitnil,omitempty" name:"AccelerateEnable"`
}

type VisitData struct {
	// Number of visits.
	VisitCount *int64 `json:"VisitCount,omitnil,omitempty" name:"VisitCount"`

	// Average pages viewed per device. Calculated as: visit_page_count / active_device_num.
	AvgDeviceVisitDeep *string `json:"AvgDeviceVisitDeep,omitnil,omitempty" name:"AvgDeviceVisitDeep"`

	// Average pages viewed per session. Calculated as: visit_page_count / miniapp_open_num.
	AvgCountVisitDeep *string `json:"AvgCountVisitDeep,omitnil,omitempty" name:"AvgCountVisitDeep"`

	// Average page visit duration. Calculated as: miniapp_total_duration / visit_page_count.
	AvgPageVisitDuration *string `json:"AvgPageVisitDuration,omitnil,omitempty" name:"AvgPageVisitDuration"`

	// Average visit duration per session. Calculated as: miniapp_total_duration / miniapp_open_num.
	AvgCountVisitDuration *string `json:"AvgCountVisitDuration,omitnil,omitempty" name:"AvgCountVisitDuration"`

	// Refresh time in YYYYMMDD format.
	DataTime *int64 `json:"DataTime,omitnil,omitempty" name:"DataTime"`
}