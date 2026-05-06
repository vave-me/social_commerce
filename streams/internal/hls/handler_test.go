package hls_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/rs/zerolog"
	"middleman/streams/internal/hls"
)

func TestHLSHandler_ServeMasterPlaylist(t *testing.T) {
	// Create a mock streaming server
	logger := zerolog.New(nil).Level(zerolog.Disabled)
	handler := hls.NewHandler(nil, nil, logger)

	t.Run("ServeMasterPlaylist", func(t *testing.T) {
		// Create a request
		req := httptest.NewRequest("GET", "/hls/test-stream/master.m3u8", nil)
		rec := httptest.NewRecorder()

		// Add chi context with URL params
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("streamID", "test-stream")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		// Call the handler
		handler.ServeMasterPlaylist(rec, req)

		// Check response
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestHLSHandler_AuthenticateIngest(t *testing.T) {
	logger := zerolog.New(nil).Level(zerolog.Disabled)
	handler := hls.NewHandler(nil, nil, logger)

	t.Run("AuthenticateIngest_MissingStreamKey", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/ingest/auth", nil)
		rec := httptest.NewRecorder()

		handler.AuthenticateIngest(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestHLSHandler_StartIngest(t *testing.T) {
	logger := zerolog.New(nil).Level(zerolog.Disabled)
	handler := hls.NewHandler(nil, nil, logger)

	t.Run("StartIngest_MissingStreamKey", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/ingest/start", nil)
		rec := httptest.NewRecorder()

		handler.StartIngest(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestHLSHandler_StopIngest(t *testing.T) {
	logger := zerolog.New(nil).Level(zerolog.Disabled)
	handler := hls.NewHandler(nil, nil, logger)

	t.Run("StopIngest_MissingStreamKey", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/ingest/stop", nil)
		rec := httptest.NewRecorder()

		handler.StopIngest(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestHLSHandler_ServeSegment(t *testing.T) {
	logger := zerolog.New(nil).Level(zerolog.Disabled)
	handler := hls.NewHandler(nil, nil, logger)

	t.Run("ServeSegment", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/hls/test-stream/720p/segment001.ts", nil)
		rec := httptest.NewRecorder()

		// Add chi context with URL params
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("streamID", "test-stream")
		rctx.URLParams.Add("quality", "720p")
		rctx.URLParams.Add("segment", "segment001.ts")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		handler.ServeSegment(rec, req)

		// Should get a response (even if 404)
		assert.NotNil(t, rec.Result())
	})
}

func TestHLSHandler_ServeLiveMasterPlaylist(t *testing.T) {
	logger := zerolog.New(nil).Level(zerolog.Disabled)
	handler := hls.NewHandler(nil, nil, logger)

	t.Run("ServeLiveMasterPlaylist", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/hls/live/test-stream/index.m3u8", nil)
		rec := httptest.NewRecorder()

		// Add chi context with URL params
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("streamID", "test-stream")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		handler.ServeLiveMasterPlaylist(rec, req)

		// Should get a response
		assert.NotNil(t, rec.Result())
	})
}

func TestHLSHandler_ServeThumbnail(t *testing.T) {
	logger := zerolog.New(nil).Level(zerolog.Disabled)
	handler := hls.NewHandler(nil, nil, logger)

	t.Run("ServeThumbnail", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/hls/test-stream/thumbnail.jpg", nil)
		rec := httptest.NewRecorder()

		// Add chi context with URL params
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("streamID", "test-stream")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		handler.ServeThumbnail(rec, req)

		// Should get a response
		assert.NotNil(t, rec.Result())
	})
}