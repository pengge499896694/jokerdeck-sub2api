package routes

import (
	"crypto/rand"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"

	"github.com/gin-gonic/gin"
)

// Remote pairing is intentionally small: a desktop registers a computer, asks
// for a short pairing code, and a phone claims that code for approval on the
// desktop. The current desktop client only implements this lifecycle, so the
// web page stops at "connected"; command execution is a later phase.
const (
	remotePairingTTL = 5 * time.Minute
	remoteCodeLength = 8
)

type remotePhone struct {
	ID         string    `json:"phoneId"`
	Name       string    `json:"name"`
	Token      string    `json:"-"`
	ApprovedAt time.Time `json:"approvedAt"`
	LastSeen   time.Time `json:"lastSeen"`
}

type remoteCommand struct {
	ID        string    `json:"id"`
	Action    string    `json:"action"`
	Product   string    `json:"product"`
	Status    string    `json:"status"`
	Message   string    `json:"message"`
	Created   time.Time `json:"createdAt"`
	Updated   time.Time `json:"updatedAt"`
	PhoneID   string    `json:"phoneId"`
	PhoneName string    `json:"phoneName"`
}

type remoteTokenRef struct {
	UserID     int64
	ComputerID string
	PhoneID    string
}

type remoteApproval struct {
	PhoneID string    `json:"phoneId"`
	Name    string    `json:"name"`
	Created time.Time `json:"createdAt"`
	Status  string    `json:"status"`
}

type remoteComputer struct {
	ID        string
	UserID    int64
	Name      string
	Platform  string
	Enabled   bool
	Phones    map[string]*remotePhone
	Approvals map[string]*remoteApproval
	Commands  map[string]*remoteCommand
	Updated   time.Time
}

type remotePairingState struct {
	Code       string
	ComputerID string
	UserID     int64
	Expires    time.Time
	PhoneID    string
	PhoneName  string
	Status     string
	Token      string
}

type remoteStore struct {
	mu        sync.Mutex
	computers map[string]*remoteComputer
	pairings  map[string]*remotePairingState
	tokens    map[string]remoteTokenRef
}

var remoteHub = &remoteStore{computers: map[string]*remoteComputer{}, pairings: map[string]*remotePairingState{}, tokens: map[string]remoteTokenRef{}}

func remoteCode() string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	buf := make([]byte, remoteCodeLength)
	if _, err := rand.Read(buf); err != nil {
		return ""
	}
	out := make([]byte, len(buf))
	for i, value := range buf {
		out[i] = alphabet[int(value)%len(alphabet)]
	}
	return string(out)
}

func remoteToken() string {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return ""
	}
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	out := make([]byte, len(buf))
	for i, value := range buf {
		out[i] = alphabet[int(value)%len(alphabet)]
	}
	return string(out)
}

func remoteUserID(c *gin.Context) (int64, bool) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "请先登录"})
		return 0, false
	}
	return subject.UserID, true
}

func (s *remoteStore) computer(userID int64, id string) *remoteComputer {
	value := s.computers[id]
	if value == nil || value.UserID != userID {
		return nil
	}
	return value
}

func (s *remoteStore) ensureComputer(userID int64, id, name, platform string) *remoteComputer {
	value := s.computers[id]
	if value == nil {
		value = &remoteComputer{ID: id, UserID: userID, Phones: map[string]*remotePhone{}, Approvals: map[string]*remoteApproval{}, Commands: map[string]*remoteCommand{}}
		s.computers[id] = value
	}
	if value.UserID != userID {
		return nil
	}
	if name != "" {
		value.Name = name
	}
	if platform != "" {
		value.Platform = platform
	}
	value.Updated = time.Now()
	return value
}

func remoteScheme(c *gin.Context) string {
	if c.Request.TLS != nil {
		return "https"
	}
	if forwarded := c.GetHeader("X-Forwarded-Proto"); forwarded != "" {
		return strings.Split(forwarded, ",")[0]
	}
	host := strings.ToLower(c.Request.Host)
	if !strings.HasPrefix(host, "localhost") && !strings.HasPrefix(host, "127.") && !strings.HasPrefix(host, "[::1]") {
		return "https"
	}
	return "http"
}

func remotePageURL(c *gin.Context, code string) string {
	return remoteScheme(c) + "://" + c.Request.Host + "/remote#pair=" + code
}

func remoteStatusPayload(value *remoteComputer, code *remotePairingState, includeCommands bool) gin.H {
	payload := gin.H{"enabled": value.Enabled, "computer_id": value.ID, "computer_name": value.Name, "online": len(value.Phones) > 0}
	if len(value.Phones) > 0 {
		phones := make([]gin.H, 0, len(value.Phones))
		for _, phone := range value.Phones {
			phones = append(phones, gin.H{"phoneId": phone.ID, "name": phone.Name, "approvedAt": phone.ApprovedAt, "lastSeen": phone.LastSeen})
		}
		payload["phones"] = phones
	}
	if len(value.Approvals) > 0 {
		approvals := make([]gin.H, 0, len(value.Approvals))
		for _, approval := range value.Approvals {
			approvals = append(approvals, gin.H{"phoneId": approval.PhoneID, "name": approval.Name, "check": "", "approvedAt": approval.Created})
		}
		payload["approvals"] = approvals
	}
	commands := make([]gin.H, 0)
	cutoff := time.Now().Add(-10 * time.Minute)
	for id, command := range value.Commands {
		if command.Updated.Before(cutoff) {
			delete(value.Commands, id)
			continue
		}
		if includeCommands && command.Status == "pending" {
			// Hand each command to the desktop once. This prevents a desktop
			// restart or a retried poll from launching the same app twice.
			command.Status = "running"
			command.Updated = time.Now()
			commands = append(commands, gin.H{"id": command.ID, "action": command.Action, "product": command.Product, "createdAt": command.Created, "phoneId": command.PhoneID, "phoneName": command.PhoneName})
		}
	}
	payload["commands"] = commands
	if code != nil {
		payload["pairing"] = gin.H{"code": code.Code, "expires_at": code.Expires.Unix(), "url": ""}
	}
	return payload
}

func remoteJSON(c *gin.Context, value any) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": value})
}

func remoteError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"code": status, "message": message})
}

func remoteRegister(c *gin.Context) {
	userID, ok := remoteUserID(c)
	if !ok {
		return
	}
	var body struct {
		ComputerID string `json:"computer_id"`
		Name       string `json:"name"`
		Platform   string `json:"platform"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.ComputerID) == "" {
		remoteError(c, http.StatusBadRequest, "缺少电脑标识")
		return
	}
	remoteHub.mu.Lock()
	value := remoteHub.ensureComputer(userID, body.ComputerID, body.Name, body.Platform)
	remoteHub.mu.Unlock()
	if value == nil {
		remoteError(c, http.StatusConflict, "电脑标识已被其他账号占用")
		return
	}
	remoteJSON(c, gin.H{"computer_id": value.ID, "name": value.Name, "enabled": value.Enabled})
}

func remoteLifecycle(c *gin.Context) {
	userID, ok := remoteUserID(c)
	if !ok {
		return
	}
	computerID := c.Query("computer_id")
	enabled := (*bool)(nil)
	if c.Request.Method == http.MethodPost {
		var body struct {
			ComputerID string `json:"computer_id"`
			Enabled    *bool  `json:"enabled"`
		}
		if err := c.ShouldBindJSON(&body); err == nil {
			if body.ComputerID != "" {
				computerID = body.ComputerID
			}
			enabled = body.Enabled
		}
	}
	if computerID == "" {
		remoteError(c, http.StatusBadRequest, "缺少电脑标识")
		return
	}
	remoteHub.mu.Lock()
	value := remoteHub.ensureComputer(userID, computerID, "", "")
	if value == nil {
		remoteHub.mu.Unlock()
		remoteError(c, http.StatusConflict, "电脑标识已被其他账号占用")
		return
	}
	if enabled != nil {
		value.Enabled = *enabled
		if !*enabled {
			value.Approvals = map[string]*remoteApproval{}
		}
	}
	value.Updated = time.Now()
	var active *remotePairingState
	if value.Enabled {
		for _, pairing := range remoteHub.pairings {
			if pairing.ComputerID == value.ID && pairing.Status == "pending" && pairing.Expires.After(time.Now()) {
				active = pairing
				break
			}
		}
	}
	payload := remoteStatusPayload(value, active, c.Query("commands") == "1")
	remoteHub.mu.Unlock()
	remoteJSON(c, payload)
}

func remotePairStart(c *gin.Context) {
	userID, ok := remoteUserID(c)
	if !ok {
		return
	}
	var body struct {
		ComputerID   string `json:"computer_id"`
		ComputerName string `json:"computer_name"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.ComputerID == "" {
		remoteError(c, http.StatusBadRequest, "缺少电脑标识")
		return
	}
	remoteHub.mu.Lock()
	value := remoteHub.ensureComputer(userID, body.ComputerID, body.ComputerName, "")
	if value == nil {
		remoteHub.mu.Unlock()
		remoteError(c, http.StatusConflict, "电脑标识已被其他账号占用")
		return
	}
	if !value.Enabled {
		remoteHub.mu.Unlock()
		remoteError(c, http.StatusConflict, "请先开启网页远程控制")
		return
	}
	code := remoteCode()
	if code == "" {
		remoteHub.mu.Unlock()
		remoteError(c, http.StatusInternalServerError, "无法生成配对码")
		return
	}
	expires := time.Now().Add(remotePairingTTL)
	remoteHub.pairings[code] = &remotePairingState{Code: code, ComputerID: value.ID, UserID: userID, Expires: expires, Status: "pending"}
	remoteHub.mu.Unlock()
	remoteJSON(c, gin.H{"code": code, "expires_at": expires.Unix(), "url": remotePageURL(c, code)})
}

func remotePairCancel(c *gin.Context) {
	userID, ok := remoteUserID(c)
	if !ok {
		return
	}
	var body struct {
		ComputerID string `json:"computer_id"`
	}
	_ = c.ShouldBindJSON(&body)
	remoteHub.mu.Lock()
	for code, pairing := range remoteHub.pairings {
		if pairing.UserID == userID && (body.ComputerID == "" || pairing.ComputerID == body.ComputerID) && pairing.Status == "pending" {
			pairing.Status = "cancelled"
			delete(remoteHub.pairings, code)
		}
	}
	remoteHub.mu.Unlock()
	remoteJSON(c, gin.H{"cancelled": true})
}

func remotePairClaim(c *gin.Context) {
	var body struct {
		Code      string `json:"code"`
		PhoneName string `json:"phone_name"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.Code) == "" {
		remoteError(c, http.StatusBadRequest, "请输入配对码")
		return
	}
	code := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(body.Code), "-", ""))
	remoteHub.mu.Lock()
	pairing := remoteHub.pairings[code]
	if pairing == nil || pairing.Status != "pending" || pairing.Expires.Before(time.Now()) {
		remoteHub.mu.Unlock()
		remoteError(c, http.StatusNotFound, "配对码不存在或已过期")
		return
	}
	computer := remoteHub.computers[pairing.ComputerID]
	if computer == nil || !computer.Enabled {
		remoteHub.mu.Unlock()
		remoteError(c, http.StatusNotFound, "电脑当前不可用")
		return
	}
	if pairing.PhoneID == "" {
		pairing.PhoneID = "phone-" + remoteToken()[:12]
		pairing.PhoneName = strings.TrimSpace(body.PhoneName)
		if pairing.PhoneName == "" {
			pairing.PhoneName = "手机"
		}
		pairing.Token = remoteToken()
		computer.Approvals[pairing.PhoneID] = &remoteApproval{PhoneID: pairing.PhoneID, Name: pairing.PhoneName, Created: time.Now(), Status: "pending"}
	}
	phoneID, status, name := pairing.PhoneID, pairing.Status, computer.Name
	remoteHub.mu.Unlock()
	remoteJSON(c, gin.H{"phone_id": phoneID, "status": status, "computer_name": name})
}

func remotePairStatus(c *gin.Context) {
	code := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(c.Query("code")), "-", ""))
	remoteHub.mu.Lock()
	pairing := remoteHub.pairings[code]
	if pairing == nil {
		remoteHub.mu.Unlock()
		remoteError(c, http.StatusNotFound, "配对码不存在或已过期")
		return
	}
	status := pairing.Status
	if pairing.Expires.Before(time.Now()) && status == "pending" {
		status = "expired"
	}
	computer := remoteHub.computers[pairing.ComputerID]
	name := ""
	if computer != nil {
		name = computer.Name
	}
	phoneID, phoneToken := pairing.PhoneID, pairing.Token
	remoteHub.mu.Unlock()
	payload := gin.H{"status": status, "phone_id": phoneID, "computer_id": pairing.ComputerID, "computer_name": name}
	if status == "approved" && phoneToken != "" {
		payload["phone_token"] = phoneToken
	}
	remoteJSON(c, payload)
}

func remotePairApprove(c *gin.Context) {
	userID, ok := remoteUserID(c)
	if !ok {
		return
	}
	var body struct {
		ComputerID string `json:"computer_id"`
		PhoneID    string `json:"phone_id"`
		Allow      bool   `json:"allow"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.ComputerID == "" || body.PhoneID == "" {
		remoteError(c, http.StatusBadRequest, "缺少参数")
		return
	}
	remoteHub.mu.Lock()
	computer := remoteHub.computer(userID, body.ComputerID)
	if computer == nil {
		remoteHub.mu.Unlock()
		remoteError(c, http.StatusNotFound, "电脑未注册")
		return
	}
	approval := computer.Approvals[body.PhoneID]
	if approval == nil {
		remoteHub.mu.Unlock()
		remoteError(c, http.StatusNotFound, "待审批设备不存在")
		return
	}
	var phone gin.H
	if body.Allow {
		phone = gin.H{"phoneId": approval.PhoneID, "name": approval.Name, "approvedAt": time.Now(), "lastSeen": time.Now()}
		computer.Phones[approval.PhoneID] = &remotePhone{ID: approval.PhoneID, Name: approval.Name, ApprovedAt: time.Now(), LastSeen: time.Now()}
		for _, pairing := range remoteHub.pairings {
			if pairing.ComputerID == computer.ID && pairing.PhoneID == approval.PhoneID {
				pairing.Status = "approved"
				if pairing.Token != "" {
					computer.Phones[approval.PhoneID].Token = pairing.Token
					remoteHub.tokens[pairing.Token] = remoteTokenRef{UserID: userID, ComputerID: computer.ID, PhoneID: approval.PhoneID}
				}
			}
		}
	} else {
		for _, pairing := range remoteHub.pairings {
			if pairing.ComputerID == computer.ID && pairing.PhoneID == approval.PhoneID {
				pairing.Status = "rejected"
			}
		}
	}
	delete(computer.Approvals, body.PhoneID)
	remoteHub.mu.Unlock()
	remoteJSON(c, gin.H{"allow": body.Allow, "phone": phone})
}

func remoteDeviceRevoke(c *gin.Context) {
	userID, ok := remoteUserID(c)
	if !ok {
		return
	}
	var body struct {
		ComputerID string `json:"computer_id"`
		PhoneID    string `json:"phone_id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		remoteError(c, http.StatusBadRequest, "缺少参数")
		return
	}
	remoteHub.mu.Lock()
	if computer := remoteHub.computer(userID, body.ComputerID); computer != nil {
		if phone := computer.Phones[body.PhoneID]; phone != nil {
			if phone.Token != "" {
				delete(remoteHub.tokens, phone.Token)
			}
			delete(computer.Phones, body.PhoneID)
		}
	}
	remoteHub.mu.Unlock()
	remoteJSON(c, gin.H{"revoked": true})
}

func remotePairRename(c *gin.Context) {
	userID, ok := remoteUserID(c)
	if !ok {
		return
	}
	var body struct {
		ComputerID string `json:"computer_id"`
		PhoneID    string `json:"phone_id"`
		Name       string `json:"name"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.Name) == "" {
		remoteError(c, http.StatusBadRequest, "缺少参数")
		return
	}
	remoteHub.mu.Lock()
	if computer := remoteHub.computer(userID, body.ComputerID); computer != nil {
		if phone := computer.Phones[body.PhoneID]; phone != nil {
			phone.Name = strings.TrimSpace(body.Name)
		}
	}
	remoteHub.mu.Unlock()
	remoteJSON(c, gin.H{"renamed": true})
}

func remoteDeviceRename(c *gin.Context) {
	userID, ok := remoteUserID(c)
	if !ok {
		return
	}
	var body struct {
		ComputerID string `json:"computer_id"`
		Name       string `json:"name"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.Name) == "" {
		remoteError(c, http.StatusBadRequest, "缺少参数")
		return
	}
	remoteHub.mu.Lock()
	computer := remoteHub.computer(userID, body.ComputerID)
	if computer != nil {
		computer.Name = strings.TrimSpace(body.Name)
	}
	remoteHub.mu.Unlock()
	remoteJSON(c, gin.H{"renamed": computer != nil})
}

func remoteCommandSubmit(c *gin.Context) {
	var body struct {
		ComputerID string `json:"computer_id"`
		PhoneToken string `json:"phone_token"`
		Action     string `json:"action"`
		Product    string `json:"product"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		remoteError(c, http.StatusBadRequest, "缺少参数")
		return
	}
	action := strings.ToLower(strings.TrimSpace(body.Action))
	product := strings.ToLower(strings.TrimSpace(body.Product))
	if action != "launch" && action != "close" {
		remoteError(c, http.StatusBadRequest, "不支持的远程操作")
		return
	}
	allowed := map[string]bool{"codex": true, "claude": true, "deepseek": true, "workbuddy": true, "antigravity": true}
	if !allowed[product] {
		remoteError(c, http.StatusBadRequest, "不支持的客户端")
		return
	}
	remoteHub.mu.Lock()
	ref, ok := remoteHub.tokens[body.PhoneToken]
	computer := remoteHub.computers[body.ComputerID]
	if !ok || ref.ComputerID != body.ComputerID || computer == nil || computer.UserID != ref.UserID || computer.Phones[ref.PhoneID] == nil {
		remoteHub.mu.Unlock()
		remoteError(c, http.StatusUnauthorized, "手机尚未获准连接这台电脑")
		return
	}
	id := "cmd-" + remoteToken()[:16]
	command := &remoteCommand{ID: id, Action: action, Product: product, Status: "pending", Created: time.Now(), Updated: time.Now(), PhoneID: ref.PhoneID}
	command.PhoneName = computer.Phones[ref.PhoneID].Name
	computer.Commands[id] = command
	computer.Updated = time.Now()
	remoteHub.mu.Unlock()
	remoteJSON(c, gin.H{"command_id": id, "status": "pending"})
}

func remoteCommandStatus(c *gin.Context) {
	id := strings.TrimSpace(c.Query("id"))
	token := strings.TrimSpace(c.Query("phone_token"))
	remoteHub.mu.Lock()
	ref, ok := remoteHub.tokens[token]
	computer := remoteHub.computers[ref.ComputerID]
	if !ok || computer == nil || computer.Phones[ref.PhoneID] == nil {
		remoteHub.mu.Unlock()
		remoteError(c, http.StatusUnauthorized, "手机尚未获准连接这台电脑")
		return
	}
	command := computer.Commands[id]
	if command == nil || command.PhoneID != ref.PhoneID {
		remoteHub.mu.Unlock()
		remoteError(c, http.StatusNotFound, "命令不存在")
		return
	}
	payload := gin.H{"id": command.ID, "status": command.Status, "message": command.Message}
	remoteHub.mu.Unlock()
	remoteJSON(c, payload)
}

func remoteDeviceResults(c *gin.Context) {
	userID, ok := remoteUserID(c)
	if !ok {
		return
	}
	var body struct {
		ComputerID string `json:"computer_id"`
		Results    []struct {
			ID      string `json:"id"`
			Status  string `json:"status"`
			Message string `json:"message"`
		} `json:"results"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		remoteError(c, http.StatusBadRequest, "缺少参数")
		return
	}
	remoteHub.mu.Lock()
	computer := remoteHub.computer(userID, body.ComputerID)
	if computer != nil {
		for _, result := range body.Results {
			command := computer.Commands[result.ID]
			if command == nil {
				continue
			}
			if result.Status == "done" || result.Status == "error" {
				command.Status = result.Status
			} else {
				command.Status = "error"
			}
			command.Message = strings.TrimSpace(result.Message)
			if len(command.Message) > 500 {
				command.Message = command.Message[:500]
			}
			command.Updated = time.Now()
		}
		computer.Updated = time.Now()
	}
	remoteHub.mu.Unlock()
	remoteJSON(c, gin.H{"received": len(body.Results)})
}

// RegisterRemoteRoutes mounts the pairing API under both /api/remote (first
// client attempt) and /api/v1/remote (fallback) plus the public page.
func RegisterRemoteRoutes(r *gin.Engine, v1 *gin.RouterGroup, jwtAuth middleware.JWTAuthMiddleware) {
	r.GET("/remote", remotePage)
	r.GET("/remote/", remotePage)
	r.GET("/remote/app.js", remotePageScript)

	for _, group := range []*gin.RouterGroup{r.Group("/api/remote"), v1.Group("/remote")} {
		group.POST("/pair/claim", remotePairClaim)
		group.GET("/pair/status", remotePairStatus)
		group.POST("/command", remoteCommandSubmit)
		group.GET("/command/status", remoteCommandStatus)

		authenticated := group.Group("")
		authenticated.Use(gin.HandlerFunc(jwtAuth))
		authenticated.POST("/device/register", remoteRegister)
		authenticated.GET("/device/lifecycle", remoteLifecycle)
		authenticated.POST("/device/lifecycle", remoteLifecycle)
		authenticated.POST("/device/results", remoteDeviceResults)
		authenticated.POST("/pair/start", remotePairStart)
		authenticated.POST("/pair/cancel", remotePairCancel)
		authenticated.POST("/pair/approve", remotePairApprove)
		authenticated.POST("/device/revoke", remoteDeviceRevoke)
		authenticated.POST("/pair/rename", remotePairRename)
		authenticated.POST("/device/rename", remoteDeviceRename)
	}
}

func remotePage(c *gin.Context) {
	page := `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>jokerDeck 手机遥控</title>
<style>
:root{color-scheme:dark}body{margin:0;min-height:100vh;display:grid;place-items:center;background:#0c0e13;color:#e9ecf5;font:15px/1.6 system-ui,-apple-system,"Microsoft YaHei",sans-serif}
main{width:min(420px,calc(100vw - 40px));background:#151823;border:1px solid #272c3b;border-radius:18px;padding:28px;box-shadow:0 24px 80px #0008}
h1{margin:0 0 6px;font-size:22px}p{color:#9aa3b8;margin:0 0 18px}
input{width:100%;box-sizing:border-box;padding:12px 14px;border:1px solid #333a4d;border-radius:10px;background:#0f121a;color:#fff;font:16px/1.2 ui-monospace,Consolas,monospace;letter-spacing:2px;text-transform:uppercase}
button{width:100%;margin-top:12px;padding:12px;border:0;border-radius:10px;background:#5b54c7;color:#fff;font-size:15px;font-weight:600;cursor:pointer}
button:disabled{opacity:.5;cursor:default}.status{margin-top:18px;padding:14px;border-radius:10px;background:#0f121a;border:1px solid #272c3b;color:#c8cfe0;white-space:pre-wrap}
.ok{color:#5ad18a}.bad{color:#ff8585}.hint{margin-top:14px;font-size:12px;color:#6f7890}
.actions{margin-top:16px;display:grid;gap:8px}.row{display:flex;align-items:center;justify-content:space-between;gap:8px;padding:10px 12px;border:1px solid #272c3b;border-radius:10px;background:#0f121a}
.row strong{font-size:14px}.row div{display:flex;gap:8px}.row button{width:auto;margin:0;padding:8px 12px;font-size:13px;background:#2f3547}
.row button.primary{background:#5b54c7}
</style></head><body><main><h1>jokerDeck 手机遥控</h1>
<p>输入电脑端显示的 8 位配对码，等待电脑确认后即可连接。</p>
<form id="pair"><input id="code" maxlength="12" autocomplete="off" placeholder="ABCD-EFGH" aria-label="配对码"><button id="submit" type="submit">请求连接</button></form>
<div class="status" id="status">尚未连接</div>
<div class="actions" id="actions"></div>
<div class="hint">连接请求会显示在电脑端“手机遥控 → 连接新设备”中，请在那台电脑上确认。</div>
</main><script src="/remote/app.js" defer></script></body></html>`
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(page))
}

func remotePageScript(c *gin.Context) {
	script := `(function(){
  var input=document.getElementById('code'),form=document.getElementById('pair'),status=document.getElementById('status'),button=document.getElementById('submit'),actions=document.getElementById('actions');
  var code='',timer=null,token='',computer='';
  function show(text,kind){status.textContent=text;status.className='status'+(kind?' '+kind:'');}
  function normalize(value){return String(value||'').toUpperCase().replace(/[^A-Z0-9]/g,'').slice(0,8);}
  function fromHash(){var m=location.hash.match(/pair=([A-Za-z0-9-]+)/);return m?normalize(m[1]):'';}
  function renderActions(){
    if(!token||!computer||!actions)return;
    actions.innerHTML='';
    [['codex','Codex'],['claude','Claude'],['deepseek','DeepSeek'],['workbuddy','WorkBuddy'],['antigravity','Antigravity']].forEach(function(item){
      var row=document.createElement('div');row.className='row';
      var name=document.createElement('strong');name.textContent=item[1];
      var group=document.createElement('div');
      [['launch','启动'],['close','关闭']].forEach(function(op){
        var b=document.createElement('button');b.type='button';b.textContent=op[1];if(op[0]==='launch')b.className='primary';
        b.addEventListener('click',function(){sendCommand(op[0],item[0]);});
        group.appendChild(b);
      });
      row.appendChild(name);row.appendChild(group);actions.appendChild(row);
    });
  }
  function sendCommand(action,product){
    fetch('/api/v1/remote/command',{method:'POST',headers:{'Content-Type':'application/json',Accept:'application/json'},body:JSON.stringify({computer_id:computer,phone_token:token,action:action,product:product})}).then(function(r){return r.json().then(function(body){return {ok:r.ok,body:body}})}).then(function(result){
      var data=result.body&&result.body.data||result.body||{};
      if(!result.ok){show(data.message||'命令发送失败','bad');return;}
      show(action==='launch'?'已发送启动命令，等待电脑执行…':'已发送关闭命令，等待电脑执行…');
      pollCommand(data.command_id);
    }).catch(function(){show('网络异常，命令未发送','bad');});
  }
  function pollCommand(id){
    if(!id)return;var count=0;
    var t=setInterval(function(){
      fetch('/api/v1/remote/command/status?id='+encodeURIComponent(id)+'&phone_token='+encodeURIComponent(token),{headers:{Accept:'application/json'}}).then(function(r){return r.json()}).then(function(body){
        var data=body&&body.data||body||{};
        if(data.status==='done'){clearInterval(t);show(data.message||'操作完成','ok');}
        else if(data.status==='error'){clearInterval(t);show(data.message||'操作失败','bad');}
      }).catch(function(){});
      if(++count>40)clearInterval(t);
    },1500);
  }
  function poll(){
    if(!code)return;
    fetch('/api/v1/remote/pair/status?code='+encodeURIComponent(code),{headers:{Accept:'application/json'}}).then(function(r){return r.json()}).then(function(body){
      var data=body&&body.data||body||{};var state=data.status;
      if(state==='pending'){show('已发送请求，请在电脑上确认…');}
      else if(state==='approved'){clearInterval(timer);token=data.phone_token||token;computer=data.computer_id||computer;show('已连接'+(data.computer_name?'：'+data.computer_name:'')+'\n可以在下方启动或关闭该电脑上的客户端。','ok');button.disabled=true;renderActions();}
      else if(state==='rejected'){clearInterval(timer);show('电脑拒绝了本次连接。','bad');button.disabled=false;}
      else if(state==='expired'){clearInterval(timer);show('配对码已过期，请在电脑端重新生成。','bad');button.disabled=false;}
    }).catch(function(){});
  }
  form.addEventListener('submit',function(event){
    event.preventDefault();
    code=normalize(input.value);
    if(code.length<4){show('请输入完整配对码。','bad');return;}
    button.disabled=true;show('正在发送请求…');
    fetch('/api/v1/remote/pair/claim',{method:'POST',headers:{'Content-Type':'application/json',Accept:'application/json'},body:JSON.stringify({code:code,phone_name:'手机'})}).then(function(r){return r.json().then(function(body){return {ok:r.ok,body:body}})}).then(function(result){
      var data=result.body&&result.body.data||result.body||{};
      if(!result.ok){show(data.message||'配对码不存在或已过期','bad');button.disabled=false;return;}
      show('已发送请求，请在电脑上确认…');
      if(timer)clearInterval(timer);timer=setInterval(poll,2000);poll();
    }).catch(function(){show('网络异常，请重试','bad');button.disabled=false;});
  });
  var initial=fromHash();if(initial){input.value=initial;form.dispatchEvent(new Event('submit'));}
})();`
	c.Data(http.StatusOK, "application/javascript; charset=utf-8", []byte(script))
}
