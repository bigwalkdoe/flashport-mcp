package proxy

// ReplayRequest replays a captured request using the inspector.
func ReplayRequest(ins *Inspector, cap *CapturedRequest, overrideBody string) (status int, respHeaders map[string][]string, respBody string, durationMS int64, err error) {
	status, hdrs, body, ms, err := ins.Replay(cap, overrideBody)
	if err != nil {
		return 0, nil, "", 0, err
	}
	// convert http.Header to map
	m := make(map[string][]string, len(hdrs))
	for k, v := range hdrs {
		m[k] = v
	}
	return status, m, body, ms, nil
}
