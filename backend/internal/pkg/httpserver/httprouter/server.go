package httprouter

import (
	"context"
	"errors"
	"io"
	"net/http"

	library "github.com/julienschmidt/httprouter"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

type Server struct {
	router      *library.Router
	http        *http.Server
	middlewares []httpserver.Middleware
}

var _ httpserver.Server = (*Server)(nil)

func New(config httpserver.Config, outermostFirst ...httpserver.Middleware) *Server {
	router := library.New()
	server := &Server{
		router: router,
		http: &http.Server{
			Addr:              config.Address,
			Handler:           router,
			ReadHeaderTimeout: config.ReadHeaderTimeout,
			ReadTimeout:       config.ReadTimeout,
			WriteTimeout:      config.WriteTimeout,
			IdleTimeout:       config.IdleTimeout,
		},
		middlewares: outermostFirst,
	}
	router.NotFound = server.withoutParams(httpserver.RouteNotFound)
	router.MethodNotAllowed = server.withoutParams(httpserver.MethodNotAllowed)
	router.GlobalOPTIONS = server.withoutParams(listAllowedMethods)
	return server
}

func (s *Server) Get(path string, handler httpserver.Handler) {
	s.handle(http.MethodGet, path, handler)
}

func (s *Server) Post(path string, handler httpserver.Handler) {
	s.handle(http.MethodPost, path, handler)
}

func (s *Server) Put(path string, handler httpserver.Handler) {
	s.handle(http.MethodPut, path, handler)
}

func (s *Server) Patch(path string, handler httpserver.Handler) {
	s.handle(http.MethodPatch, path, handler)
}

func (s *Server) Delete(path string, handler httpserver.Handler) {
	s.handle(http.MethodDelete, path, handler)
}

func (s *Server) Start() error {
	if err := s.http.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (s *Server) Stop(ctx context.Context) error {
	if err := s.http.Shutdown(ctx); err != nil {
		return errors.Join(err, s.http.Close())
	}
	return nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}

func (s *Server) handle(method, path string, handler httpserver.Handler) {
	s.router.Handle(method, httpserver.ColonPath(path), s.adapt(handler))
}

func (s *Server) adapt(handler httpserver.Handler) library.Handle {
	handler = httpserver.Chain(handler, s.middlewares...)
	return func(w http.ResponseWriter, r *http.Request, params library.Params) {
		response := httpserver.Execute(r.Context(), handler, request{r: r, params: params})
		for name, value := range response.Headers {
			w.Header().Set(name, value)
		}
		w.WriteHeader(response.Status)
		_, _ = w.Write(response.Body)
	}
}

func (s *Server) withoutParams(handler httpserver.Handler) http.Handler {
	handle := s.adapt(handler)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handle(w, r, nil) })
}

func listAllowedMethods(context.Context, httpserver.Request) (httpserver.Response, error) {
	return httpserver.Response{Status: http.StatusOK}, nil
}

type request struct {
	r      *http.Request
	params library.Params
}

func (r request) Method() string                { return r.r.Method }
func (r request) Path() string                  { return r.r.URL.Path }
func (r request) PathParam(name string) string  { return r.params.ByName(name) }
func (r request) QueryParam(name string) string { return r.r.URL.Query().Get(name) }
func (r request) Header(name string) string     { return r.r.Header.Get(name) }
func (r request) Body() io.Reader               { return r.r.Body }
