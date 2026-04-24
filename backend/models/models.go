package models

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
	RoleID   int    `json:"roleId"`
	RoleName string `json:"roleName"`
}

type Engine struct {
	ID          int    `json:"id"`
	Mode        string `json:"mode"`
	EngineName  string `json:"engineName"`
	IP          string `json:"ip"`
	Port        int    `json:"port"`
	T3          int    `json:"t3"`
	T5          int    `json:"t5"`
	T6          int    `json:"t6"`
	T7          int    `json:"t7"`
	T8          int    `json:"t8"`
	DeviceID    int    `json:"deviceId"`
	Description string `json:"description"`
	UserID      int    `json:"userId"`
	Username    string `json:"username"`
	CreateTime  string `json:"createTime"`
	Status      string `json:"status"` // running, stopped, starting, error
}

type EngineRequest struct {
	Mode        string `json:"mode" binding:"required"`
	EngineName  string `json:"engineName" binding:"required"`
	IP          string `json:"ip"`
	Port        int    `json:"port" binding:"required,min=1,max=65535"`
	T3          int    `json:"t3" binding:"min=0,max=9999"`
	T5          int    `json:"t5" binding:"min=0,max=9999"`
	T6          int    `json:"t6" binding:"min=0,max=9999"`
	T7          int    `json:"t7" binding:"min=0,max=9999"`
	T8          int    `json:"t8" binding:"min=0,max=9999"`
	DeviceID    int    `json:"deviceId" binding:"min=0,max=9999"`
	Description string `json:"description"`
}

type EngineQuery struct {
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
	Mode       string `form:"mode"`
	EngineName string `form:"engineName"`
	IP         string `form:"ip"`
	DeviceID   *int   `form:"deviceId"`
	Status     string `form:"status"`
}

type EngineListResponse struct {
	Data       []Engine `json:"data"`
	Total      int      `json:"total"`
	Page       int      `json:"page"`
	PageSize   int      `json:"pageSize"`
	TotalPages int      `json:"totalPages"`
}

type Role struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreateTime  string `json:"createTime"`
}

type RoleUser struct {
	ID     int `json:"id"`
	UserID int `json:"userId"`
	RoleID int `json:"roleId"`
}

type SMLNode struct {
	ID         int       `json:"id"`
	Type       string    `json:"type"`
	Name       string    `json:"name"`
	ParentID   *int      `json:"parentId"`
	Content    string    `json:"content"`
	UserID     int       `json:"userId"`
	Username   string    `json:"username"`
	CreateTime string    `json:"createTime"`
	UpdateTime string    `json:"updateTime"`
	Children   []SMLNode `json:"children,omitempty"`
}

type SMLNodeRequest struct {
	Type     string `json:"type" binding:"required,oneof=folder sml"`
	Name     string `json:"name" binding:"required,max=100"`
	ParentID *int   `json:"parentId"`
	Content  string `json:"content"`
}

type AutoReply struct {
	ID         int    `json:"id"`
	SxFy       string `json:"sxFy"`
	Match      string `json:"match"`
	EngineID   *int   `json:"engineId"`
	EngineName string `json:"engineName"`
	Variables  string `json:"variables"`
	SmlID      *int   `json:"smlId"`
	SmlName    string `json:"smlName"`
	Reply      string `json:"reply"`
	UserID     int    `json:"userId"`
	Username   string `json:"username"`
	CreateTime string `json:"createTime"`
	UpdateTime string `json:"updateTime"`
}

type AutoReplyRequest struct {
	SxFy      string `json:"sxFy" binding:"required"`
	Match     string `json:"match"`
	EngineID  *int   `json:"engineId"`
	Variables string `json:"variables"`
	SmlID     *int   `json:"smlId"`
	Reply     string `json:"reply"`
}

type AutoReplyQuery struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	SxFy     string `form:"sxFy"`
	EngineID *int   `form:"engineId"`
	Username string `form:"username"`
}

type Flow struct {
	ID           int        `json:"id"`
	Name         string     `json:"name"`
	Description  string     `json:"description"`
	StepInterval int        `json:"stepInterval"`
	CommMode     string     `json:"commMode"`
	Published    bool       `json:"published"`
	Edges        string     `json:"edges"`
	UserID       int        `json:"userId"`
	Username     string     `json:"username"`
	CreateTime   string     `json:"createTime"`
	UpdateTime   string     `json:"updateTime"`
	Steps        []FlowStep `json:"steps,omitempty"`
}

type FlowStep struct {
	ID     int    `json:"id"`
	FlowID int    `json:"flowId"`
	Order  int    `json:"order"`
	Type   string `json:"type"`
	Name   string `json:"name"`
	Config string `json:"config"`
}

type FlowRequest struct {
	Name         string            `json:"name" binding:"required,max=100"`
	Description  string            `json:"description"`
	StepInterval int               `json:"stepInterval"`
	CommMode     string            `json:"commMode" binding:"required,oneof=active passive"`
	Edges        string            `json:"edges"`
	Steps        []FlowStepRequest `json:"steps" binding:"required,min=1"`
}

type FlowStepRequest struct {
	Type   string `json:"type" binding:"required,oneof=send receive delay function"`
	Name   string `json:"name" binding:"max=100"`
	Config string `json:"config"`
}

type FlowQuery struct {
	Page      int    `form:"page"`
	PageSize  int    `form:"pageSize"`
	Name      string `form:"name"`
	Published *bool  `form:"published"`
}

type FlowRunRequest struct {
	EngineID int `json:"engineId" binding:"required"`
}

type FlowRunStatus struct {
	FlowID     int    `json:"flowId"`
	EngineID   int    `json:"engineId"`
	Status     string `json:"status"`
	CurrentIdx int    `json:"currentIdx"`
	StepName   string `json:"stepName"`
	Message    string `json:"message"`
}

type FlowFunction struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Params      string `json:"params"`
	Script      string `json:"script"`
	Scope       string `json:"scope"`
	FlowID      *int   `json:"flowId"`
	UserID      int    `json:"userId"`
	Username    string `json:"username"`
	CreateTime  string `json:"createTime"`
	UpdateTime  string `json:"updateTime"`
}

type FlowFunctionRequest struct {
	Name        string `json:"name" binding:"required,max=100"`
	Description string `json:"description"`
	Params      string `json:"params"`
	Script      string `json:"script"`
	Scope       string `json:"scope" binding:"required,oneof=global flow"`
	FlowID      *int   `json:"flowId"`
}
