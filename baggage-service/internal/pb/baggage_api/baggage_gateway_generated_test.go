package baggage_api

import (
	"context"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type gatewayTestClient struct {
	registerRequest *RegisterBaggageRequest
	getRequest      *GetBaggageByIDRequest
	updateRequest   *UpdateBaggageStatusRequest
	err             error
}

func (c *gatewayTestClient) RegisterBaggage(
	_ context.Context,
	req *RegisterBaggageRequest,
	_ ...grpc.CallOption,
) (*RegisterBaggageResponse, error) {
	c.registerRequest = req
	return &RegisterBaggageResponse{}, c.err
}

func (c *gatewayTestClient) GetBaggageByID(
	_ context.Context,
	req *GetBaggageByIDRequest,
	_ ...grpc.CallOption,
) (*GetBaggageByIDResponse, error) {
	c.getRequest = req
	return &GetBaggageByIDResponse{}, c.err
}

func (c *gatewayTestClient) UpdateBaggageStatus(
	_ context.Context,
	req *UpdateBaggageStatusRequest,
	_ ...grpc.CallOption,
) (*UpdateBaggageStatusResponse, error) {
	c.updateRequest = req
	return &UpdateBaggageStatusResponse{}, c.err
}

type gatewayTestServer struct {
	UnimplementedBaggageServiceServer
	registerRequest *RegisterBaggageRequest
	getRequest      *GetBaggageByIDRequest
	updateRequest   *UpdateBaggageStatusRequest
	err             error
}

func (s *gatewayTestServer) RegisterBaggage(
	_ context.Context,
	req *RegisterBaggageRequest,
) (*RegisterBaggageResponse, error) {
	s.registerRequest = req
	return &RegisterBaggageResponse{}, s.err
}

func (s *gatewayTestServer) GetBaggageByID(
	_ context.Context,
	req *GetBaggageByIDRequest,
) (*GetBaggageByIDResponse, error) {
	s.getRequest = req
	return &GetBaggageByIDResponse{}, s.err
}

func (s *gatewayTestServer) UpdateBaggageStatus(
	_ context.Context,
	req *UpdateBaggageStatusRequest,
) (*UpdateBaggageStatusResponse, error) {
	s.updateRequest = req
	return &UpdateBaggageStatusResponse{}, s.err
}

func gatewayRequest(body string) *http.Request {
	return &http.Request{
		Body: io.NopCloser(strings.NewReader(body)),
	}
}

func TestGatewayRegisterRequestHandlers(t *testing.T) {
	ctx := context.Background()
	marshaler := &runtime.JSONPb{}
	client := &gatewayTestClient{}

	t.Run("client success", func(t *testing.T) {
		req := gatewayRequest(`{"ownerName":"Иванов Иван","flightNumber":"SU123"}`)
		_, _, err := request_BaggageService_RegisterBaggage_0(
			ctx, marshaler, client, req, nil,
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if client.registerRequest == nil {
			t.Fatal("client was not called")
		}
	})

	t.Run("client invalid JSON", func(t *testing.T) {
		req := gatewayRequest(`{invalid}`)
		_, _, err := request_BaggageService_RegisterBaggage_0(
			ctx, marshaler, client, req, nil,
		)
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("expected InvalidArgument, got %v", err)
		}
	})

	t.Run("client unexpected trailing data", func(t *testing.T) {
		req := gatewayRequest(`{} {}`)
		_, _, err := request_BaggageService_RegisterBaggage_0(
			ctx, marshaler, client, req, nil,
		)
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("expected InvalidArgument, got %v", err)
		}
	})

	t.Run("local server success", func(t *testing.T) {
		server := &gatewayTestServer{}
		req := gatewayRequest(`{}`)
		_, _, err := local_request_BaggageService_RegisterBaggage_0(
			ctx, marshaler, server, req, nil,
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if server.registerRequest == nil {
			t.Fatal("server was not called")
		}
	})

	t.Run("local server invalid JSON", func(t *testing.T) {
		server := &gatewayTestServer{}
		req := gatewayRequest(`{invalid}`)
		_, _, err := local_request_BaggageService_RegisterBaggage_0(
			ctx, marshaler, server, req, nil,
		)
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("expected InvalidArgument, got %v", err)
		}
	})
}

func TestGatewayGetBaggageRequestHandlers(t *testing.T) {
	ctx := context.Background()
	marshaler := &runtime.JSONPb{}
	client := &gatewayTestClient{}

	t.Run("client success", func(t *testing.T) {
		req := gatewayRequest("")
		_, _, err := request_BaggageService_GetBaggageByID_0(
			ctx, marshaler, client, req, map[string]string{"id": "42"},
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if client.getRequest == nil || client.getRequest.Id != 42 {
			t.Fatal("client did not receive expected ID")
		}
	})

	t.Run("client missing ID", func(t *testing.T) {
		req := gatewayRequest("")
		_, _, err := request_BaggageService_GetBaggageByID_0(
			ctx, marshaler, client, req, nil,
		)
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("expected InvalidArgument, got %v", err)
		}
	})

	t.Run("client invalid ID", func(t *testing.T) {
		req := gatewayRequest("")
		_, _, err := request_BaggageService_GetBaggageByID_0(
			ctx, marshaler, client, req, map[string]string{"id": "abc"},
		)
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("expected InvalidArgument, got %v", err)
		}
	})

	t.Run("local server success", func(t *testing.T) {
		server := &gatewayTestServer{}
		req := gatewayRequest("")
		_, _, err := local_request_BaggageService_GetBaggageByID_0(
			ctx, marshaler, server, req, map[string]string{"id": "15"},
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if server.getRequest == nil || server.getRequest.Id != 15 {
			t.Fatal("server did not receive expected ID")
		}
	})

	t.Run("local server missing ID", func(t *testing.T) {
		server := &gatewayTestServer{}
		req := gatewayRequest("")
		_, _, err := local_request_BaggageService_GetBaggageByID_0(
			ctx, marshaler, server, req, nil,
		)
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("expected InvalidArgument, got %v", err)
		}
	})
}

func TestGatewayUpdateStatusRequestHandlers(t *testing.T) {
	ctx := context.Background()
	marshaler := &runtime.JSONPb{}
	client := &gatewayTestClient{}

	t.Run("client success", func(t *testing.T) {
		req := gatewayRequest(`{}`)
		_, _, err := request_BaggageService_UpdateBaggageStatus_0(
			ctx, marshaler, client, req, map[string]string{"id": "27"},
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if client.updateRequest == nil || client.updateRequest.Id != 27 {
			t.Fatal("client did not receive expected ID")
		}
	})

	t.Run("client invalid JSON", func(t *testing.T) {
		req := gatewayRequest(`{invalid}`)
		_, _, err := request_BaggageService_UpdateBaggageStatus_0(
			ctx, marshaler, client, req, map[string]string{"id": "27"},
		)
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("expected InvalidArgument, got %v", err)
		}
	})

	t.Run("client missing ID", func(t *testing.T) {
		req := gatewayRequest(`{}`)
		_, _, err := request_BaggageService_UpdateBaggageStatus_0(
			ctx, marshaler, client, req, nil,
		)
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("expected InvalidArgument, got %v", err)
		}
	})

	t.Run("local server success", func(t *testing.T) {
		server := &gatewayTestServer{}
		req := gatewayRequest(`{}`)
		_, _, err := local_request_BaggageService_UpdateBaggageStatus_0(
			ctx, marshaler, server, req, map[string]string{"id": "31"},
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if server.updateRequest == nil || server.updateRequest.Id != 31 {
			t.Fatal("server did not receive expected ID")
		}
	})

	t.Run("local server invalid ID", func(t *testing.T) {
		server := &gatewayTestServer{}
		req := gatewayRequest(`{}`)
		_, _, err := local_request_BaggageService_UpdateBaggageStatus_0(
			ctx, marshaler, server, req, map[string]string{"id": "wrong"},
		)
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("expected InvalidArgument, got %v", err)
		}
	})
}

func TestGatewayRequestPropagatesClientError(t *testing.T) {
	expectedErr := status.Error(codes.NotFound, "baggage not found")
	client := &gatewayTestClient{err: expectedErr}

	_, _, err := request_BaggageService_GetBaggageByID_0(
		context.Background(),
		&runtime.JSONPb{},
		client,
		gatewayRequest(""),
		map[string]string{"id": "999"},
	)

	if status.Code(err) != codes.NotFound {
		t.Fatalf("expected NotFound, got %v", err)
	}
}

func TestRegisterBaggageServiceHandlerServer(t *testing.T) {
	ctx := context.Background()
	mux := runtime.NewServeMux()
	server := &gatewayTestServer{}

	if err := RegisterBaggageServiceHandlerServer(ctx, mux, server); err != nil {
		t.Fatalf("registration failed: %v", err)
	}

	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"register", http.MethodPost, "/baggage/register", `{"ownerName":"Иванов Иван","flightNumber":"SU123"}`},
		{"get", http.MethodGet, "/baggage/42", ""},
		{"update", http.MethodPut, "/baggage/42", `{}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, req)

			if recorder.Code != http.StatusOK {
				t.Fatalf("expected HTTP 200, got %d: %s", recorder.Code, recorder.Body.String())
			}
		})
	}

	if server.registerRequest == nil || server.getRequest == nil || server.updateRequest == nil {
		t.Fatal("not all server methods were called")
	}
}

func TestRegisterBaggageServiceHandlerClient(t *testing.T) {
	ctx := context.Background()
	mux := runtime.NewServeMux()
	client := &gatewayTestClient{}

	if err := RegisterBaggageServiceHandlerClient(ctx, mux, client); err != nil {
		t.Fatalf("registration failed: %v", err)
	}

	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"register", http.MethodPost, "/baggage/register", `{"ownerName":"Петров Петр","flightNumber":"SU456"}`},
		{"get", http.MethodGet, "/baggage/55", ""},
		{"update", http.MethodPut, "/baggage/55", `{}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, req)

			if recorder.Code != http.StatusOK {
				t.Fatalf("expected HTTP 200, got %d: %s", recorder.Code, recorder.Body.String())
			}
		})
	}

	if client.registerRequest == nil || client.getRequest == nil || client.updateRequest == nil {
		t.Fatal("not all client methods were called")
	}
}
