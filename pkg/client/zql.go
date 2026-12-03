package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/httputils"
)

// ZqlRaw reads a synchronous ZQL result without converting numbers through float64.
func (cli *ZSClient) ZqlRaw(ctx context.Context, statement string) (json.RawMessage, error) {
	endpoint := cli.getRequestURL("v1/zql") + "?" + url.Values{"zql": {statement}}.Encode()
	header, err := cli.getHeader(endpoint, http.MethodGet)
	if err != nil {
		return nil, err
	}
	header.Set("Accept-Encoding", "identity")
	response, err := httputils.Request(cli.httpClient, ctx, httputils.GET, endpoint, header, nil, false)
	if err != nil {
		return nil, err
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		_, _, err := httputils.ParseJSONResponse("", response, nil, false)
		return nil, err
	}
	defer httputils.CloseResponse(response)
	return io.ReadAll(response.Body)
}
