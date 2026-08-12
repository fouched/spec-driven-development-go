package dispatcher

type RouteContext struct {
	Method     string
	Path       string
	PathParams map[string]string
	Headers    map[string]string
	Body       string
	RequestID  string
}

func (c RouteContext) Header(name string) string {
	if c.Headers == nil {
		return ""
	}
	if v, ok := c.Headers[name]; ok {
		return v
	}
	return c.Headers[toCanonicalHeader(name)]
}

func toCanonicalHeader(name string) string {
	switch name {
	case "content-type":
		return "Content-Type"
	case "authorization":
		return "Authorization"
	default:
		return name
	}
}
