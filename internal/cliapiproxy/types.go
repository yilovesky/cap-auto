package cliapiproxy

import "encoding/json"

type passthrough map[string]any

func decodePassthrough(data []byte) (passthrough, error) {
	if len(data) == 0 || string(data) == "null" {
		return passthrough{}, nil
	}
	var raw passthrough
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

type Config struct {
	Data passthrough `json:"-"`
}

func (c *Config) UnmarshalJSON(data []byte) error {
	raw, err := decodePassthrough(data)
	if err != nil {
		return err
	}
	c.Data = raw
	return nil
}

type Usage struct {
	Data passthrough `json:"-"`
}

func (u *Usage) UnmarshalJSON(data []byte) error {
	raw, err := decodePassthrough(data)
	if err != nil {
		return err
	}
	u.Data = raw
	return nil
}

type LogEntry struct {
	Data passthrough `json:"-"`
}

func (l *LogEntry) UnmarshalJSON(data []byte) error {
	raw, err := decodePassthrough(data)
	if err != nil {
		return err
	}
	l.Data = raw
	return nil
}

type RequestErrorLogEntry struct {
	Data passthrough `json:"-"`
}

func (r *RequestErrorLogEntry) UnmarshalJSON(data []byte) error {
	raw, err := decodePassthrough(data)
	if err != nil {
		return err
	}
	r.Data = raw
	return nil
}

type AuthFile struct {
	Filename      string      `json:"filename,omitempty"`
	Status        string      `json:"status,omitempty"`
	StatusMessage string      `json:"status_message,omitempty"`
	Disabled      bool        `json:"disabled,omitempty"`
	Unavailable   bool        `json:"unavailable,omitempty"`
	RuntimeOnly   bool        `json:"runtime_only,omitempty"`
	Source        string      `json:"source,omitempty"`
	Email         string      `json:"email,omitempty"`
	AccountType   string      `json:"account_type,omitempty"`
	Account       string      `json:"account,omitempty"`
	LastRefresh   string      `json:"last_refresh,omitempty"`
	Data          passthrough `json:"-"`
}

func (a *AuthFile) UnmarshalJSON(data []byte) error {
	type alias AuthFile
	var decoded alias
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	raw, err := decodePassthrough(data)
	if err != nil {
		return err
	}
	*a = AuthFile(decoded)
	a.Data = raw
	return nil
}

type AuthStatus struct {
	Data passthrough `json:"-"`
}

func (a *AuthStatus) UnmarshalJSON(data []byte) error {
	raw, err := decodePassthrough(data)
	if err != nil {
		return err
	}
	a.Data = raw
	return nil
}

type LatestVersion struct {
	Version   string      `json:"version,omitempty"`
	Available bool        `json:"available,omitempty"`
	Data      passthrough `json:"-"`
}

func (l *LatestVersion) UnmarshalJSON(data []byte) error {
	type alias LatestVersion
	var decoded alias
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	raw, err := decodePassthrough(data)
	if err != nil {
		return err
	}
	*l = LatestVersion(decoded)
	l.Data = raw
	return nil
}

type OAuthURLResponse struct {
	URL  string      `json:"url,omitempty"`
	Data passthrough `json:"-"`
}

func (o *OAuthURLResponse) UnmarshalJSON(data []byte) error {
	type alias OAuthURLResponse
	var decoded alias
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	raw, err := decodePassthrough(data)
	if err != nil {
		return err
	}
	*o = OAuthURLResponse(decoded)
	o.Data = raw
	return nil
}
