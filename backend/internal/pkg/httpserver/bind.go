package httpserver

import (
	"context"
	"fmt"
	"reflect"
	"strconv"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/validator"
)

func Bind[Req any](validator validator.Validator, action func(ctx context.Context, request Req) (Response, error)) Handler {
	binder := newBinder(reflect.TypeFor[Req]())

	return func(ctx context.Context, request Request) (Response, error) {
		var bound Req
		if err := binder.bind(request, reflect.ValueOf(&bound).Elem()); err != nil {
			return Response{}, err
		}
		if err := validator.Validate(bound); err != nil {
			return Response{}, err
		}
		return action(ctx, bound)
	}
}

type binder struct {
	hasBody    bool
	parameters []parameter
}

type parameter struct {
	field     int
	name      string
	fallback  string
	errorCode string
	read      func(request Request, name string) string
}

func newBinder(request reflect.Type) binder {
	if request.Kind() != reflect.Struct {
		panic(fmt.Sprintf("httpserver: request %s must be a struct", request))
	}
	var result binder
	for index := range request.NumField() {
		field := request.Field(index)
		if bound, ok := newParameter(index, field); ok {
			bound.mustSupport(request, field)
			result.parameters = append(result.parameters, bound)
		} else if field.Tag.Get("json") != "-" {
			result.hasBody = true
		}
	}
	if result.hasBody {
		result.mustHideParametersFromBody(request)
	}
	return result
}

func newParameter(index int, field reflect.StructField) (parameter, bool) {
	if name, ok := field.Tag.Lookup("path"); ok {
		return parameter{field: index, name: name, errorCode: "INVALID_PATH_PARAMETER", read: Request.PathParam}, true
	}
	if name, ok := field.Tag.Lookup("query"); ok {
		return parameter{
			field: index, name: name, fallback: field.Tag.Get("default"),
			errorCode: "INVALID_QUERY_PARAMETER", read: Request.QueryParam,
		}, true
	}
	return parameter{}, false
}

func (p parameter) mustSupport(request reflect.Type, field reflect.StructField) {
	if !field.IsExported() {
		panic(fmt.Sprintf("httpserver: %s.%s must be exported", request, field.Name))
	}
	if kind := field.Type.Kind(); kind != reflect.String && kind != reflect.Int {
		panic(fmt.Sprintf("httpserver: %s.%s must be a string or int", request, field.Name))
	}
	if err := p.assign(reflect.New(field.Type).Elem(), p.fallback); err != nil {
		panic(fmt.Sprintf("httpserver: %s.%s has an invalid default: %v", request, field.Name, err))
	}
}

func (b binder) mustHideParametersFromBody(request reflect.Type) {
	for _, bound := range b.parameters {
		if field := request.Field(bound.field); field.Tag.Get("json") != "-" {
			panic(fmt.Sprintf(`httpserver: %s.%s needs json:"-" because the request has a body`, request, field.Name))
		}
	}
}

func (b binder) bind(request Request, target reflect.Value) error {
	if b.hasBody {
		if err := DecodeJSON(request.Body(), target.Addr().Interface()); err != nil {
			return err
		}
	}
	for _, bound := range b.parameters {
		raw := bound.read(request, bound.name)
		if raw == "" {
			raw = bound.fallback
		}
		if err := bound.assign(target.Field(bound.field), raw); err != nil {
			return err
		}
	}
	return nil
}

func (p parameter) assign(target reflect.Value, raw string) error {
	if target.Kind() == reflect.String {
		target.SetString(raw)
		return nil
	}
	if raw == "" {
		return nil
	}
	number, err := strconv.Atoi(raw)
	if err != nil {
		return apperror.Trace(apperror.Invalid(p.errorCode, p.name+" must be an integer").WithCause(err))
	}
	target.SetInt(int64(number))
	return nil
}
