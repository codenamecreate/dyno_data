package api

import (
	"net/http"

	awsinternal "github.com/codenamecreate/dyno_data/internal/aws"
)

// SSOHandlers exposes device-code login endpoints.
type SSOHandlers struct {
	Flow awsinternal.DeviceFlow
}

type ssoStartRequest struct {
	Profile    string `json:"profile,omitempty"`
	StartURL   string `json:"startUrl,omitempty"`
	SSORegion  string `json:"ssoRegion,omitempty"`
}

func (h *Handler) SSOStart(w http.ResponseWriter, r *http.Request) {
	var req ssoStartRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	flow := awsinternal.DeviceFlow{}
	out, err := flow.StartDeviceLogin(r.Context(), awsinternal.StartDeviceLoginInput{
		Profile:   req.Profile,
		StartURL:  req.StartURL,
		SSORegion: req.SSORegion,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

type ssoPollRequest struct {
	LoginID string `json:"loginId"`
}

func (h *Handler) SSOPoll(w http.ResponseWriter, r *http.Request) {
	var req ssoPollRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.LoginID == "" {
		writeError(w, http.StatusBadRequest, errMissing("loginId"))
		return
	}
	flow := awsinternal.DeviceFlow{}
	result, err := flow.PollDeviceToken(r.Context(), req.LoginID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

type ssoLoginIDBody struct {
	LoginID string `json:"loginId"`
}

func (h *Handler) SSOAccounts(w http.ResponseWriter, r *http.Request) {
	var req ssoLoginIDBody
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	list, err := awsinternal.ListSSOAccounts(r.Context(), req.LoginID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"accounts": list})
}

type ssoRolesRequest struct {
	LoginID   string `json:"loginId"`
	AccountID string `json:"accountId"`
}

func (h *Handler) SSORoles(w http.ResponseWriter, r *http.Request) {
	var req ssoRolesRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	list, err := awsinternal.ListSSORoles(r.Context(), req.LoginID, req.AccountID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"roles": list})
}

type ssoRoleCredsRequest struct {
	LoginID   string `json:"loginId"`
	AccountID string `json:"accountId"`
	RoleName  string `json:"roleName"`
}

func (h *Handler) SSORoleCredentials(w http.ResponseWriter, r *http.Request) {
	var req ssoRoleCredsRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	creds, err := awsinternal.FetchSSORoleCredentials(r.Context(), req.LoginID, req.AccountID, req.RoleName)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"accessKeyId":     creds.AccessKeyID,
		"secretAccessKey": creds.SecretAccessKey,
		"sessionToken":    creds.SessionToken,
		"expiration":      creds.Expiration.UTC().Format("2006-01-02T15:04:05Z"),
	})
}

func errMissing(field string) error {
	return &missingFieldError{field: field}
}

type missingFieldError struct{ field string }

func (e *missingFieldError) Error() string {
	return e.field + " is required"
}