// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/errors"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/httputils"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

const (
	authorizationPrefix = "ZStack"

	headerKeyAuthorization = "Authorization"
	headerKeyDate          = "Date"
	headerSessionId        = "x-session-id"

	responseKeyInventories = "inventories"
	responseKeyInventory   = "inventory"
	responseKeyLocation    = "location"
	responseKeyData        = "data"
	responseKeyTotal       = "total"

	accountLoginPath = "/v1/accounts/login"
	userLoginPath    = "/v1/accounts/users/login"
	logoutPathPrefix = "/v1/accounts/sessions/"
)

type ZSHttpClient struct {
	*ZSConfig

	sessionId string //  Valid when using account or user login authentication

	httpClient        *http.Client
	accessKeyTimeZone *time.Location
	managementZone    *time.Location
	receiptOrigins    []string
}

func NewZSHttpClient(config *ZSConfig) *ZSHttpClient {
	// Initialize httpClient
	httpClient := httputils.GetAdaptiveTimeoutClient()
	httputils.SetClientProxyFunc(httpClient, config.proxyFunc)
	ts, _ := httpClient.Transport.(*http.Transport)
	origin, _ := url.Parse((&ZSHttpClient{ZSConfig: config}).getRequestURL(""))
	if config.apiTransport != nil {
		ts = config.apiTransport
	}
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	if strings.EqualFold(config.apiScheme, "https") {
		ts = ts.Clone()
		if ts.TLSClientConfig != nil {
			ts.TLSClientConfig.InsecureSkipVerify = false
			ts.TLSClientConfig.ServerName = ""
		}
	}
	httpClient.Transport = httputils.GetCheckTransport(ts,
		func(req *http.Request) (func(resp *http.Response), error) {
			// The legacy WebLogin endpoint has its own fixed port on the same host.
			webLogin := config.apiTransport == nil && config.apiScheme == "" && req.Method == http.MethodPost && req.URL.String() == fmt.Sprintf("http://%s:%d/graphql", config.hostname, WebZStackPort)
			if origin == nil || req.URL.User != nil || (!webLogin && (req.URL.Scheme != origin.Scheme || req.URL.Host != origin.Host)) {
				return nil, errors.Errorf("management request changed origin")
			}
			if !config.readOnly {
				return nil, nil
			}
			if req.Method == http.MethodGet || req.Method == http.MethodHead {
				return nil, nil
			}

			uri, err := apiRequestPath(req.URL.String(), config.contextPath)
			if err != nil {
				return nil, err
			}
			// Authentication login
			if req.Method == http.MethodPut && (uri == accountLoginPath || uri == userLoginPath) {
				return nil, nil
			}
			// Authentication logout
			if req.Method == http.MethodDelete && strings.HasPrefix(uri, logoutPathPrefix) {
				return nil, nil
			}

			return nil, errors.Wrapf(errors.ErrAccountReadOnly, "%s %s", req.Method, req.URL.Path)
		})
	return &ZSHttpClient{
		ZSConfig:          config,
		httpClient:        httpClient,
		accessKeyTimeZone: config.accessKeyTimeZone,
		managementZone:    config.managementZone, receiptOrigins: config.receiptOrigins,
	}
}

// Valid when using account or user login authentication
func (cli *ZSHttpClient) LoadSession(sessionId string) {
	cli.sessionId = sessionId
}
func (cli *ZSHttpClient) unloadSession() {
	cli.sessionId = ""
}

////////////////////////////// List(Query) ///////////////////////

func (cli *ZSHttpClient) ListAll(ctx context.Context, resource string, params *param.QueryParam, retVal interface{}) error {
	result := []jsonutils.JSONObject{}
	start, limit := 0, 50
	for {
		params = params.Start(start).Limit(limit).ReplyWithCount(true)

		urlStr := cli.getListURL(resource, params.Values)
		_, resp, err := cli.httpList(ctx, urlStr)
		if err != nil {
			return err
		}

		objs, err := resp.GetArray(responseKeyInventories)
		if err != nil {
			return err
		}

		result = append(result, objs...)
		if start+limit > len(result) {
			inventories := jsonutils.Marshal(map[string][]jsonutils.JSONObject{responseKeyInventories: result})
			return inventories.Unmarshal(retVal, responseKeyInventories)
		}

		start += limit
	}
}

func (cli *ZSHttpClient) Page(ctx context.Context, resource string, params *param.QueryParam, retVal interface{}) (int, error) {
	return cli.PageWithKey(ctx, resource, responseKeyInventories, params, retVal)
}

func (cli *ZSHttpClient) PageWithKey(ctx context.Context, resource, responseKey string, params *param.QueryParam, retVal interface{}) (int, error) {
	params.ReplyWithCount(true)
	err := cli.ListWithRespKey(ctx, resource, responseKey, params, retVal)
	if err != nil {
		return 0, err
	}

	return strconv.Atoi(params.Get(responseKeyTotal))
}

func (cli *ZSHttpClient) List(ctx context.Context, resource string, params *param.QueryParam, retVal interface{}) error {
	return cli.ListWithRespKey(ctx, resource, responseKeyInventories, params, retVal)
}

func (cli *ZSHttpClient) ListWithRespKey(ctx context.Context, resource, responseKey string, params *param.QueryParam, retVal interface{}) error {
	urlStr := cli.getListURL(resource, params.Values)
	_, resp, err := cli.httpList(ctx, urlStr)
	if err != nil {
		return err
	}

	if resp == nil {
		return errors.Errorf("empty management query response")
	}
	if len(responseKey) == 0 {
		return decodeSDKValue(resp, "", retVal)
	}

	if len(params.Get("replyWithCount")) > 0 {
		total, err := resp.GetString(responseKeyTotal)
		if err != nil {
			return err
		}

		params.Set(responseKeyTotal, total)
	}

	return decodeSDKValue(resp, responseKey, retVal)
}

func (cli *ZSHttpClient) httpList(ctx context.Context, urlStr string) (http.Header, jsonutils.JSONObject, error) {
	_, h, resp, err := cli.exchange(ctx, http.MethodGet, urlStr, nil)
	return h, resp, err
}

func (cli *ZSHttpClient) getListURL(resource string, params url.Values) string {
	url := cli.getURL(resource, "", "")
	if len(params) > 0 {
		url = fmt.Sprintf("%s?%s", url, params.Encode())
	}
	return url
}

////////////////////////////// Get(Retrieve Details) ///////////////////////

func (cli *ZSHttpClient) Get(ctx context.Context, resource, resourceId string, params interface{}, retVal interface{}) error {
	if err := validPathParts(resourceId); err != nil {
		return err
	}
	urlStr := cli.getGetURL(resource, resourceId, "")
	if params != nil {
		urlValues, err := param.ConvertStruct2UrlValues(params)
		if err != nil {
			return err
		}
		urlStr = fmt.Sprintf("%s?%s", urlStr, urlValues.Encode())
	}

	_, _, resp, err := cli.httpGet(ctx, urlStr, false)
	if err != nil {
		return err
	}
	inventories, err := resp.GetArray(responseKeyInventories)
	if err != nil {
		return err
	}

	if len(inventories) == 0 {
		return errors.ErrNotFound
	}

	if len(inventories) > 1 {
		return errors.ErrDuplicateId
	}

	return inventories[0].Unmarshal(retVal)
}

func (cli *ZSHttpClient) GetWithRespKey(ctx context.Context, resource, resourceId, responseKey string, params interface{}, retVal interface{}) error {
	return cli.GetWithSpec(ctx, resource, resourceId, "", responseKey, params, retVal)
}

func (cli *ZSHttpClient) GetWithSpec(ctx context.Context, resource, resourceId, spec, responseKey string, params interface{}, retVal interface{}) error {
	urlStr := cli.getGetURL(resource, resourceId, spec)
	if params != nil {
		urlValues, err := param.ConvertStruct2UrlValues(params)
		if err != nil {
			return err
		}
		urlStr = fmt.Sprintf("%s?%s", urlStr, urlValues.Encode())
	}
	_, _, resp, err := cli.httpGet(ctx, urlStr, false)
	if err != nil {
		return err
	}

	if retVal == nil {
		return nil
	}

	if len(responseKey) == 0 {
		return decodeSDKValue(resp, "", retVal)
	}

	return decodeSDKValue(resp, responseKey, retVal)
}

func (cli *ZSHttpClient) httpGet(ctx context.Context, urlStr string, async bool) (string, http.Header, jsonutils.JSONObject, error) {
	_, h, resp, err := cli.exchange(ctx, http.MethodGet, urlStr, nil)
	if err != nil {
		return "", nil, nil, err
	}
	if resp.Contains(responseKeyLocation) {
		location, err := resp.GetString(responseKeyLocation)
		if err != nil {
			return "", nil, nil, ErrUnconfirmed
		}
		if _, err := cli.jobID(location); err != nil {
			return "", nil, nil, err
		}
		if async {
			return location, h, resp, nil
		}
		h, result, err := cli.waitJob(ctx, location)
		return location, h, result, err
	}
	return "", h, resp, nil
}

func (cli *ZSHttpClient) getGetURL(resource, resourceId, spec string) string {
	return cli.getURL(resource, resourceId, spec)
}

////////////////////////////// Post(Create) ///////////////////////

func (cli *ZSHttpClient) Post(ctx context.Context, resource string, params interface{}, retVal interface{}) error {
	return cli.PostWithRespKey(ctx, resource, responseKeyInventory, params, retVal)
}

func (cli *ZSHttpClient) PostWithRespKey(ctx context.Context, resource, responseKey string, params interface{}, retVal interface{}) error {
	_, err := cli.PostWithAsync(ctx, resource, responseKey, params, retVal, false)
	return err
}

func (cli *ZSHttpClient) PostWithAsync(ctx context.Context, resource, responseKey string, params interface{}, retVal interface{}, async bool) (string, error) {
	path := resource
	if path == "v1/start/data/protection/" || path == "v1/create/sso/redirect/template/" {
		path = strings.TrimSuffix(path, "/")
	}
	if err := validPathParts(strings.Split(path, "/")...); err != nil {
		return "", err
	}
	if err := validateActionBody(params); err != nil {
		return "", err
	}
	if p, ok := params.(param.CreateVmInstanceParam); ok && resource == "v1/vm-instances" {
		if err := validateTags(p.SystemTags); err != nil {
			return "", err
		}
		if err := validateDisks(p.Params); err != nil {
			return "", err
		}
	}
	urlStr := cli.getPostURL(resource)
	location, _, resp, err := cli.httpPost(ctx, urlStr, jsonMarshal(params), async)
	if err != nil {
		return location, err
	}

	if async || retVal == nil {
		return location, nil
	}

	if len(responseKey) == 0 {
		return location, decodeSDKValue(resp, "", retVal)
	}

	return location, decodeSDKValue(resp, responseKey, retVal)
}

func (cli *ZSHttpClient) httpPost(ctx context.Context, urlStr string, params jsonutils.JSONObject, async bool) (string, http.Header, jsonutils.JSONObject, error) {
	return cli.writeRequest(ctx, http.MethodPost, urlStr, params, async)
}

func (cli *ZSHttpClient) getPostURL(resource string) string {
	return cli.getURL(resource, "", "")
}

////////////////////////////// Put(Update) ///////////////////////

func (cli *ZSHttpClient) Put(ctx context.Context, resource, resourceId string, params interface{}, retVal interface{}) error {
	return cli.PutWithRespKey(ctx, resource, resourceId, responseKeyInventory, params, retVal)
}

func (cli *ZSHttpClient) PutWithRespKey(ctx context.Context, resource, resourceId, responseKey string, params interface{}, retVal interface{}) error {
	_, err := cli.PutWithAsync(ctx, resource, resourceId, "actions", responseKey, params, retVal, false)
	return err
}

func (cli *ZSHttpClient) PutWithSpec(ctx context.Context, resource, resourceId, spec, responseKey string, params interface{}, retVal interface{}) error {
	if err := validPathParts(resourceId); err != nil {
		return err
	}
	if spec != "" {
		if err := validPathParts(strings.Split(spec, "/")...); err != nil {
			return err
		}
	}
	_, err := cli.PutWithAsync(ctx, resource, resourceId, spec, responseKey, params, retVal, false)
	return err
}

func (cli *ZSHttpClient) PutWithAsync(ctx context.Context, resource, resourceId, spec, responseKey string, params interface{}, retVal interface{}, async bool) (string, error) {
	if err := validateActionBody(params); err != nil {
		return "", err
	}
	urlStr := cli.getPutURL(resource, resourceId, spec)
	location, _, resp, err := cli.httpPut(ctx, urlStr, jsonMarshal(params), async)
	if err != nil {
		return location, err
	}

	if async || retVal == nil {
		return location, nil
	}

	if len(responseKey) == 0 {
		return location, decodeSDKValue(resp, "", retVal)
	}

	return location, decodeSDKValue(resp, responseKey, retVal)
}

func (cli *ZSHttpClient) httpPut(ctx context.Context, urlStr string, params jsonutils.JSONObject, async bool) (string, http.Header, jsonutils.JSONObject, error) {
	return cli.writeRequest(ctx, http.MethodPut, urlStr, params, async)
}

func (cli *ZSHttpClient) getPutURL(resource, resourceId, spec string) string {
	return cli.getURL(resource, resourceId, spec)
}

////////////////////////////// Delete(Delete) ///////////////////////

func (cli *ZSHttpClient) Delete(ctx context.Context, resource, resourceId, deleteMode string) error {
	return cli.DeleteWithSpec(ctx, resource, resourceId, "", "deleteMode="+url.QueryEscape(deleteMode), nil)
}

func (cli *ZSHttpClient) DeleteWithSpec(ctx context.Context, resource, resourceId, spec, paramsStr string, retVal interface{}) error {
	_, err := cli.DeleteWithAsync(ctx, resource, resourceId, spec, paramsStr, retVal, false)
	return err
}

func (cli *ZSHttpClient) DeleteWithAsync(ctx context.Context, resource, resourceId, spec, paramsStr string, retVal interface{}, async bool) (string, error) {
	if resourceId == "" && resource == "v1/security-groups/rules" && spec == "" {
		values, err := url.ParseQuery(paramsStr)
		if err != nil || len(values["ruleUuids"]) == 0 || checkIDs(values["ruleUuids"]...) != nil {
			return "", missingTarget(resource)
		}
	} else if err := validPathParts(resourceId); err != nil {
		return "", err
	}
	urlStr := cli.getDeleteURL(resource, resourceId, spec, paramsStr)
	location, _, resp, err := cli.httpDelete(ctx, urlStr, async)
	if err != nil {
		return location, err
	}

	if async || retVal == nil {
		return location, nil
	}

	return location, decodeSDKValue(resp, responseKeyInventory, retVal)
}

func (cli *ZSHttpClient) httpDelete(ctx context.Context, urlStr string, async bool) (string, http.Header, jsonutils.JSONObject, error) {
	return cli.writeRequest(ctx, http.MethodDelete, urlStr, nil, async)
}

func (cli *ZSHttpClient) getDeleteURL(resource, resourceId, spec, paramsStr string) string {
	url := cli.getURL(resource, resourceId, spec)
	if len(paramsStr) > 0 {
		if strings.Contains(url, "?") {
			url = fmt.Sprintf("%s&%s", url, paramsStr)
		} else {
			url = fmt.Sprintf("%s?%s", url, paramsStr)
		}
	}
	return url
}

////////////////////////////// Common Func ///////////////////////

func (cli *ZSHttpClient) getURL(resource, resourceId, spec string) string {
	url := cli.getRequestURL(resource)
	if len(resourceId) > 0 {
		url = fmt.Sprintf("%s/%s", url, resourceId)
		if len(spec) > 0 {
			url = fmt.Sprintf("%s/%s", url, spec)
		}
	}
	return url
}

func (cli *ZSHttpClient) getRequestURL(resource string) string {
	scheme := cli.apiScheme
	if scheme == "" {
		scheme = "http"
	}
	host := cli.hostname
	if cli.port != 80 || scheme != "http" {
		host = fmt.Sprintf("%s:%d", host, cli.port)
	}
	if cli.contextPath != "" {
		resource = cli.contextPath + "/" + resource
	}
	return scheme + "://" + host + "/" + resource
}

func (cli *ZSHttpClient) getHeader(url, method string) (http.Header, error) {
	if len(cli.authType) == 0 {
		return nil, errors.Errorf("no auth info is configured")
	}

	switch cli.authType {
	case AuthTypeAccessKey:
		return cli.getAccessKeyHeader(url, method)
	case AuthTypeAccount:
		return cli.getLoginHeader(url, method)
	case AuthTypeAccountUser:
		return cli.getLoginHeader(url, method)
	default:
		return nil, errors.ErrNotSupported
	}
}

func apiRequestPath(address, contextPath string) (string, error) {
	u, err := url.Parse(address)
	if err != nil {
		return "", err
	}
	path := u.EscapedPath()
	if prefix := "/" + strings.Trim(contextPath, "/"); prefix != "/" && strings.HasPrefix(path, prefix+"/") {
		path = strings.TrimPrefix(path, prefix)
	}
	return path, nil
}

func (cli *ZSHttpClient) getLoginHeader(url, method string) (http.Header, error) {
	if cli.authType != AuthTypeAccount && cli.authType != AuthTypeAccountUser {
		return nil, errors.ErrNotSupported
	}

	uri, err := apiRequestPath(url, cli.contextPath)
	if err != nil {
		return nil, err
	}

	if uri == accountLoginPath || uri == userLoginPath {
		return nil, nil
	}

	if len(cli.sessionId) == 0 {
		return nil, errors.Errorf("need to login first")
	}

	authorization := fmt.Sprintf("%s %s", "OAuth", cli.sessionId)

	header := http.Header{}
	header.Add(headerKeyAuthorization, authorization)
	header.Add(headerSessionId, cli.sessionId)
	return header, nil
}

func (cli *ZSHttpClient) getAccessKeyHeader(url, method string) (http.Header, error) {
	if cli.authType != AuthTypeAccessKey {
		return nil, errors.ErrNotSupported
	}

	if len(cli.accessKeyId) == 0 || len(cli.accessKeySecret) == 0 {
		return nil, errors.ErrInvalidAccessKey
	}

	header := http.Header{}

	date := cli.accessKeyDate(time.Now())

	uri, err := apiRequestPath(url, cli.contextPath)
	if err != nil {
		return nil, err
	}

	hmac := hmac.New(sha1.New, []byte(cli.accessKeySecret))
	hmac.Write([]byte(fmt.Sprintf("%s\n%s\n%s", method, date, uri)))
	signature := base64.StdEncoding.EncodeToString(hmac.Sum(nil))

	authorization := fmt.Sprintf("%s %s:%s", authorizationPrefix, cli.accessKeyId, signature)

	header.Add(headerKeyAuthorization, authorization)
	header.Add(headerKeyDate, date)
	return header, nil
}

func (cli *ZSHttpClient) accessKeyDate(now time.Time) string {
	if cli.managementZone != nil {
		return now.In(cli.managementZone).Format(time.RFC1123Z)
	}
	if cli.accessKeyTimeZone == nil {
		return formatDateForZStack(now.Local())
	}
	if cli.accessKeyTimeZone == time.UTC {
		return now.UTC().Format(http.TimeFormat)
	}
	return formatDateForZStack(now.In(cli.accessKeyTimeZone))
}

func (cli *ZSHttpClient) Wait(ctx context.Context, location, responseKey string, retVal interface{}) error {
	_, result, err := cli.waitJob(ctx, location)
	if err != nil || retVal == nil {
		return err
	}
	return decodeSDKValue(result, responseKey, retVal)
}

func waitForRetry(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func jsonMarshal(params interface{}) jsonutils.JSONObject {
	return jsonutils.Marshal(params)
}

var offsetToAbbr = map[int]string{
	6*3600 + 30*60: "MMT", // +0630 Myanmar Time
	7 * 3600:       "ICT", // +0700 Indochina Time
}

func formatDateForZStack(t time.Time) string {
	loc := t.Location()
	zoneName, zoneOffset := t.Zone()

	if (strings.HasPrefix(zoneName, "+") || strings.HasPrefix(zoneName, "-")) && len(zoneName) == 5 {
		if abbr, ok := offsetToAbbr[zoneOffset]; ok {
			loc = time.FixedZone(abbr, zoneOffset)
		}
	}

	t = t.In(loc)
	return t.Format("Mon, 02 Jan 2006 15:04:05 MST")
}

// Keep SDK-specific date handling for generated models. Never echo an invalid payload.
func decodeSDKValue(event jsonutils.JSONObject, key string, out any) error {
	if key != "" {
		var err error
		event, err = event.Get(key)
		if err != nil || event == nil || event.String() == "{}" || event.String() == "null" {
			return ErrUnconfirmed
		}
	}
	if event.Unmarshal(out) != nil {
		return ErrUnconfirmed
	}
	return nil
}
