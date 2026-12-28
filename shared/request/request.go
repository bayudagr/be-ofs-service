package request

type RequestPayload struct {
	Body      interface{}
	PathParam map[string]string
}
