package loader

import (
	"github.com/getkin/kin-openapi/openapi3"
)

// normalize converts a resolved *openapi3.T document into the loader IR Spec.
func normalize(doc *openapi3.T) *Spec {
	spec := &Spec{
		Schemas: make(map[string]*Schema),
	}

	if doc.Info != nil {
		spec.Title = doc.Info.Title
		spec.Version = doc.Info.Version
	}

	for _, srv := range doc.Servers {
		spec.Servers = append(spec.Servers, srv.URL)
	}

	for _, tag := range doc.Tags {
		spec.Tags = append(spec.Tags, Tag{
			Name:        tag.Name,
			Description: tag.Description,
		})
	}

	if doc.Paths != nil {
		for path, pathItem := range doc.Paths.Map() {
			for method, op := range pathItem.Operations() {
				if op == nil {
					continue
				}
				spec.Operations = append(spec.Operations, normalizeOperation(path, method, op))
			}
		}
	}

	if doc.Components != nil {
		for name, ref := range doc.Components.Schemas {
			spec.Schemas[name] = normalizeSchema(ref)
		}
	}

	return spec
}

// normalizeOperation converts a single openapi3 operation into the IR Operation.
func normalizeOperation(path, method string, op *openapi3.Operation) *Operation {
	o := &Operation{
		OperationID: op.OperationID,
		Path:        path,
		Method:      method,
		Summary:     op.Summary,
		Description: op.Description,
		Tags:        op.Tags,
		Responses:   make(map[string]*Response),
	}

	for _, paramRef := range op.Parameters {
		if paramRef == nil || paramRef.Value == nil {
			continue
		}
		o.Parameters = append(o.Parameters, normalizeParameter(paramRef.Value))
	}

	if op.RequestBody != nil && op.RequestBody.Value != nil {
		o.RequestBody = normalizeRequestBody(op.RequestBody.Value)
	}

	if op.Responses != nil {
		for status, respRef := range op.Responses.Map() {
			if respRef == nil || respRef.Value == nil {
				continue
			}
			o.Responses[status] = normalizeResponse(respRef.Value)
		}
	}

	return o
}

// normalizeParameter converts an openapi3 parameter into the IR Parameter.
func normalizeParameter(p *openapi3.Parameter) *Parameter {
	param := &Parameter{
		Name:        p.Name,
		In:          p.In,
		Description: p.Description,
		Required:    p.Required,
	}
	if p.Schema != nil {
		param.Schema = normalizeSchema(p.Schema)
	}
	return param
}

// normalizeRequestBody converts an openapi3 request body into the IR RequestBody.
func normalizeRequestBody(rb *openapi3.RequestBody) *RequestBody {
	body := &RequestBody{
		Description: rb.Description,
		Required:    rb.Required,
		Content:     make(map[string]*MediaType),
	}
	for ct, mt := range rb.Content {
		if mt == nil {
			continue
		}
		body.Content[ct] = normalizeMediaType(mt)
	}
	return body
}

// normalizeResponse converts an openapi3 response into the IR Response.
func normalizeResponse(r *openapi3.Response) *Response {
	resp := &Response{
		Content: make(map[string]*MediaType),
	}
	if r.Description != nil {
		resp.Description = *r.Description
	}
	for ct, mt := range r.Content {
		if mt == nil {
			continue
		}
		resp.Content[ct] = normalizeMediaType(mt)
	}
	return resp
}

// normalizeMediaType converts an openapi3 media type into the IR MediaType.
func normalizeMediaType(mt *openapi3.MediaType) *MediaType {
	m := &MediaType{}
	if mt.Schema != nil {
		m.Schema = normalizeSchema(mt.Schema)
	}
	return m
}

// normalizeSchema recursively converts an openapi3 SchemaRef into the IR Schema.
func normalizeSchema(ref *openapi3.SchemaRef) *Schema {
	if ref == nil {
		return nil
	}
	s := &Schema{
		Ref: ref.Ref,
	}
	v := ref.Value
	if v == nil {
		return s
	}

	s.Format = v.Format
	s.Description = v.Description
	s.Required = v.Required
	s.Enum = v.Enum
	s.Example = v.Example
	s.Nullable = v.Nullable

	if v.Type != nil {
		types := v.Type.Slice()
		if len(types) > 0 {
			s.Type = types[0]
		}
	}

	if len(v.Properties) > 0 {
		s.Properties = make(map[string]*Schema)
		for k, propRef := range v.Properties {
			s.Properties[k] = normalizeSchema(propRef)
		}
	}

	if v.Items != nil {
		s.Items = normalizeSchema(v.Items)
	}

	for _, allOfRef := range v.AllOf {
		s.AllOf = append(s.AllOf, normalizeSchema(allOfRef))
	}
	for _, anyOfRef := range v.AnyOf {
		s.AnyOf = append(s.AnyOf, normalizeSchema(anyOfRef))
	}
	for _, oneOfRef := range v.OneOf {
		s.OneOf = append(s.OneOf, normalizeSchema(oneOfRef))
	}

	return s
}
