package models

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"password,omitempty"`
	RoleID   int    `json:"roleId"`
	RoleName string `json:"roleName"`
	Status   string `json:"status"`
}

type CreateUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=3,max=50"`
	RoleID   int    `json:"roleId" binding:"required,min=1"`
}

type UpdateUserStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=enabled disabled"`
}

type ResetPasswordRequest struct {
	Password string `json:"password" binding:"required,min=3,max=50"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=3,max=50"`
}

type Engine struct {
	ID            int    `json:"id"`
	Mode          string `json:"mode"`
	EngineName    string `json:"engineName"`
	IP            string `json:"ip"`
	Port          int    `json:"port"`
	T3            int    `json:"t3"`
	T5            int    `json:"t5"`
	T6            int    `json:"t6"`
	T7            int    `json:"t7"`
	T8            int    `json:"t8"`
	DeviceID      int    `json:"deviceId"`
	Description   string `json:"description"`
	ChecklistID   *int   `json:"checklistId"`
	ChecklistName string `json:"checklistName"`
	UserID        int    `json:"userId"`
	Username      string `json:"username"`
	CreateTime    string `json:"createTime"`
	Status        string `json:"status"` // running, stopped, starting, error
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
	ChecklistID *int   `json:"checklistId"`
}

type EngineQuery struct {
	Page        int    `form:"page"`
	PageSize    int    `form:"pageSize"`
	Mode        string `form:"mode"`
	EngineName  string `form:"engineName"`
	IP          string `form:"ip"`
	DeviceID    *int   `form:"deviceId"`
	Status      string `form:"status"`
	ChecklistID *int   `form:"checklistId"`
	UserID      *int   `form:"userId"`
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
	ID          int       `json:"id"`
	Type        string    `json:"type"`
	Name        string    `json:"name"`
	ParentID    *int      `json:"parentId"`
	Content     string    `json:"content"`
	NodeType    string    `json:"nodeType"`
	Template    bool      `json:"template"`
	IsProtected bool      `json:"isProtected"`
	UserID      int       `json:"userId"`
	Username    string    `json:"username"`
	CreateTime  string    `json:"createTime"`
	UpdateTime  string    `json:"updateTime"`
	Children    []SMLNode `json:"children,omitempty"`
}

type SMLNodeRequest struct {
	Type     string `json:"type" binding:"required,oneof=folder sml"`
	Name     string `json:"name" binding:"required,max=100"`
	ParentID *int   `json:"parentId"`
	Content  string `json:"content"`
	NodeType string `json:"nodeType"`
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
	UserID   *int   `form:"userId"`
}

type Flow struct {
	ID                int        `json:"id"`
	Name              string     `json:"name"`
	Description       string     `json:"description"`
	StepInterval      int        `json:"stepInterval"`
	CommMode          string     `json:"commMode"`
	Published         bool       `json:"published"`
	Edges             string     `json:"edges"`
	ConstantVariables string     `json:"constantVariables"`
	UserID            int        `json:"userId"`
	Username          string     `json:"username"`
	CreateTime        string     `json:"createTime"`
	UpdateTime        string     `json:"updateTime"`
	Steps             []FlowStep `json:"steps,omitempty"`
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
	Name              string            `json:"name" binding:"required,max=100"`
	Description       string            `json:"description"`
	StepInterval      int               `json:"stepInterval"`
	CommMode          string            `json:"commMode" binding:"required,oneof=active passive"`
	Edges             string            `json:"edges"`
	ConstantVariables string            `json:"constantVariables"`
	Steps             []FlowStepRequest `json:"steps" binding:"required,min=1"`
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
	UserID    *int   `form:"userId"`
}

type FlowRunRequest struct {
	EngineID         int               `json:"engineId" binding:"required"`
	StartStepID      string            `json:"startStepId"`
	InitialVariables map[string]string `json:"initialVariables"`
}

type FlowRunStatus struct {
	FlowID       int    `json:"flowId"`
	EngineID     int    `json:"engineId"`
	Status       string `json:"status"`
	CurrentIdx   int    `json:"currentIdx"`
	StartStepIdx int    `json:"startStepIdx"`
	StepName     string `json:"stepName"`
	Message      string `json:"message"`
}

type FlowTemplate struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	CommMode     string `json:"commMode"`
	StepInterval int    `json:"stepInterval"`
	Edges        string `json:"edges"`
	Steps        string `json:"steps"`
	UserID       int    `json:"userId"`
	Username     string `json:"username"`
	CreateTime   string `json:"createTime"`
	UpdateTime   string `json:"updateTime"`
}

type FlowTemplateRequest struct {
	Name         string            `json:"name" binding:"required,max=100"`
	Description  string            `json:"description"`
	CommMode     string            `json:"commMode" binding:"required,oneof=active passive"`
	StepInterval int               `json:"stepInterval"`
	Edges        string            `json:"edges"`
	Steps        []FlowStepRequest `json:"steps" binding:"required,min=1"`
}

type FlowTemplateQuery struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Name     string `form:"name"`
}

type ChecklistGenerateFlowRequest struct {
	TemplateID   int    `json:"templateId" binding:"required"`
	FlowName     string `json:"flowName" binding:"required,max=100"`
	FolderName   string `json:"folderName"`
	SourceFolder string `json:"sourceFolder"`
	SMLMode      string `json:"smlMode"`
	Force        bool   `json:"force"`
	Publish      bool   `json:"publish"`
}

type ChecklistGenerateFlowResponse struct {
	FlowID      int64    `json:"flowId"`
	FolderID    int64    `json:"folderId"`
	BoundSteps  int      `json:"boundSteps"`
	TotalSteps  int      `json:"totalSteps"`
	Warnings    []string `json:"warnings"`
	Published   bool     `json:"published"`
	FlowName    string   `json:"flowName"`
	FolderName  string   `json:"folderName"`
	SMLMode     string   `json:"smlMode"`
	TemplateID  int      `json:"templateId"`
	ChecklistID int      `json:"checklistId"`
}

type FlowFunction struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Params      string `json:"params"`
	Script      string `json:"script"`
	ScriptJs    string `json:"scriptJs"`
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
	ScriptJs    string `json:"scriptJs"`
	Scope       string `json:"scope" binding:"required,oneof=global flow"`
	FlowID      *int   `json:"flowId"`
}

type FlowFunctionTestRequest struct {
	Script    string            `json:"script" binding:"required"`
	Params    map[string]string `json:"params"`
	SampleSML string            `json:"sampleSml"`
	Vars      map[string]string `json:"vars"`
}

type FlowFunctionTestResponse struct {
	Result string   `json:"result"`
	Logs   []string `json:"logs"`
	Error  string   `json:"error,omitempty"`
}

// Checklist models

type Checklist struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	VendorID    *int   `json:"vendorId,omitempty"`
	Vendor      string `json:"vendor"`
	Model       string `json:"model"`
	Description string `json:"description"`
	ModelDesc   string `json:"modelDesc"` // from equipment_models.description
	DATAIDType  string `json:"dataIdType"`
	VIDType     string `json:"vidType"`
	RPTIDType   string `json:"rptidType"`
	CEIDType    string `json:"ceidType"`
	ECIDType    string `json:"ecidType"`
	ALIDType    string `json:"alidType"`
	RSDCType    string `json:"rsdcType"`
	UserID      int    `json:"userId"`
	Username    string `json:"username"`
	CreateTime  string `json:"createTime"`
	UpdateTime  string `json:"updateTime"`
	// Computed fields (not in DB)
	VIDCount  int      `json:"vidCount"`
	CEIDCount int      `json:"ceidCount"`
	Engines   []string `json:"engines,omitempty"`
	EngineIDs []int    `json:"engineIds,omitempty"`
}

type ChecklistRequest struct {
	Name        string `json:"name" binding:"required"`
	VendorID    *int   `json:"vendorId"`
	Vendor      string `json:"vendor"`
	Model       string `json:"model"`
	Description string `json:"description"`
	EngineIDs   []int  `json:"engineIds"`
	DATAIDType  string `json:"dataIdType"`
	VIDType     string `json:"vidType"`
	RPTIDType   string `json:"rptidType"`
	CEIDType    string `json:"ceidType"`
	ECIDType    string `json:"ecidType"`
	ALIDType    string `json:"alidType"`
	RSDCType    string `json:"rsdcType"`
}

type ChecklistQuery struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Name     string `form:"name"`
	Vendor   string `form:"vendor"`
	Model    string `form:"model"`
	EngineID *int   `form:"engineId"`
	UserID   *int   `form:"userId"`
}

type ChecklistListResponse struct {
	Data       []Checklist `json:"data"`
	Total      int         `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"pageSize"`
	TotalPages int         `json:"totalPages"`
}

type ChecklistVID struct {
	ID          int    `json:"id"`
	ChecklistID int    `json:"checklistId"`
	VID         int    `json:"vid"`
	Name        string `json:"name"`
	Value       string `json:"value"`
	Format      string `json:"format"`
	Require     bool   `json:"require"`
	Description string `json:"description"`
	SortOrder   int    `json:"sortOrder"`
}

type ChecklistVIDRequest struct {
	VID         int    `json:"vid" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Value       string `json:"value"`
	Format      string `json:"format"`
	Require     *bool  `json:"require"`
	Description string `json:"description"`
}

type ChecklistRPTID struct {
	ID          int    `json:"id"`
	ChecklistID int    `json:"checklistId"`
	RPTID       int    `json:"rptid"`
	Name        string `json:"name"`
	Links       string `json:"links"`
	Require     bool   `json:"require"`
	Description string `json:"description"`
	SortOrder   int    `json:"sortOrder"`
}

type ChecklistRPTIDRequest struct {
	RPTID       int    `json:"rptid" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Links       string `json:"links"`
	Require     *bool  `json:"require"`
	Description string `json:"description"`
}

type ChecklistCEID struct {
	ID          int    `json:"id"`
	ChecklistID int    `json:"checklistId"`
	CEID        int    `json:"ceid"`
	Name        string `json:"name"`
	Links       string `json:"links"`
	Handler     string `json:"handler"`
	Require     bool   `json:"require"`
	Description string `json:"description"`
	SortOrder   int    `json:"sortOrder"`
}

type ChecklistCEIDRequest struct {
	CEID        int    `json:"ceid" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Links       string `json:"links"`
	Handler     string `json:"handler"`
	Require     *bool  `json:"require"`
	Description string `json:"description"`
}

type ChecklistValueMap struct {
	ID          int    `json:"id"`
	ChecklistID int    `json:"checklistId"`
	VIDName     string `json:"vidName"`
	Key         string `json:"key"`
	Value       string `json:"value"`
	SortOrder   int    `json:"sortOrder"`
}

type ChecklistValueMapRequest struct {
	VIDName string `json:"vidName" binding:"required"`
	Key     string `json:"key" binding:"required"`
	Value   string `json:"value" binding:"required"`
}

// Vendor models

type Vendor struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	EnglishName string `json:"englishName"`
	FullName    string `json:"fullName"`
	Country     string `json:"country"`
	Website     string `json:"website"`
	Description string `json:"description"`
	UserID      int    `json:"userId"`
	Username    string `json:"username"`
	CreateTime  string `json:"createTime"`
	UpdateTime  string `json:"updateTime"`
	ModelCount  int    `json:"modelCount"`
}

type VendorRequest struct {
	Name        string `json:"name" binding:"required,max=100"`
	EnglishName string `json:"englishName" binding:"max=100"`
	FullName    string `json:"fullName" binding:"max=200"`
	Country     string `json:"country"`
	Website     string `json:"website"`
	Description string `json:"description"`
}

type VendorQuery struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Name     string `form:"name"`
	Country  string `form:"country"`
}

type VendorListResponse struct {
	Data       []Vendor `json:"data"`
	Total      int      `json:"total"`
	Page       int      `json:"page"`
	PageSize   int      `json:"pageSize"`
	TotalPages int      `json:"totalPages"`
}

type VendorMergeRequest struct {
	SourceVendorID int `json:"sourceVendorId" binding:"required"`
	TargetVendorID int `json:"targetVendorId" binding:"required"`
}

type VendorMergeResult struct {
	SourceVendorID int `json:"sourceVendorId"`
	TargetVendorID int `json:"targetVendorId"`
	MovedModels    int `json:"movedModels"`
	RenamedModels  int `json:"renamedModels"`
}

type VendorMergePreviewItem struct {
	ModelID int    `json:"modelId"`
	OldName string `json:"oldName"`
	NewName string `json:"newName"`
}

type VendorMergePreviewResult struct {
	SourceVendorID   int                      `json:"sourceVendorId"`
	TargetVendorID   int                      `json:"targetVendorId"`
	SourceVendorName string                   `json:"sourceVendorName"`
	TargetVendorName string                   `json:"targetVendorName"`
	MovedModels      int                      `json:"movedModels"`
	RenamedModels    int                      `json:"renamedModels"`
	RenamedItems     []VendorMergePreviewItem `json:"renamedItems"`
}

// EquipmentModel models

type EquipmentModel struct {
	ID          int    `json:"id"`
	VendorID    int    `json:"vendorId"`
	VendorName  string `json:"vendorName"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	UserID      int    `json:"userId"`
	Username    string `json:"username"`
	CreateTime  string `json:"createTime"`
	UpdateTime  string `json:"updateTime"`
}

type EquipmentModelRequest struct {
	VendorID    int    `json:"vendorId" binding:"required"`
	Name        string `json:"name" binding:"required,max=100"`
	Category    string `json:"category" binding:"required"`
	Description string `json:"description"`
}

type EquipmentModelQuery struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Name     string `form:"name"`
	VendorID *int   `form:"vendorId"`
	Category string `form:"category"`
}

type EquipmentModelListResponse struct {
	Data       []EquipmentModel `json:"data"`
	Total      int              `json:"total"`
	Page       int              `json:"page"`
	PageSize   int              `json:"pageSize"`
	TotalPages int              `json:"totalPages"`
}

// Database admin models

type DatabaseTable struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	SQL      string `json:"sql"`
	RootPage int    `json:"rootPage"`
	RowCount int    `json:"rowCount"`
}

type DatabaseColumn struct {
	CID          int     `json:"cid"`
	Name         string  `json:"name"`
	Type         string  `json:"type"`
	NotNull      bool    `json:"notNull"`
	DefaultValue *string `json:"defaultValue,omitempty"`
	PrimaryKey   bool    `json:"primaryKey"`
}

type DatabaseForeignKey struct {
	ID       int    `json:"id"`
	Seq      int    `json:"seq"`
	Table    string `json:"table"`
	From     string `json:"from"`
	To       string `json:"to"`
	OnUpdate string `json:"onUpdate"`
	OnDelete string `json:"onDelete"`
	Match    string `json:"match"`
}

type DatabaseIndex struct {
	Seq     int      `json:"seq"`
	Name    string   `json:"name"`
	Unique  bool     `json:"unique"`
	Origin  string   `json:"origin"`
	Partial bool     `json:"partial"`
	Columns []string `json:"columns"`
}

type DatabaseTableDetail struct {
	Name        string                   `json:"name"`
	Type        string                   `json:"type"`
	SQL         string                   `json:"sql"`
	RowCount    int                      `json:"rowCount"`
	Columns     []DatabaseColumn         `json:"columns"`
	ForeignKeys []DatabaseForeignKey     `json:"foreignKeys"`
	Indexes     []DatabaseIndex          `json:"indexes"`
	SampleRows  []map[string]interface{} `json:"sampleRows"`
}

type DatabaseQueryRequest struct {
	SQL   string `json:"sql" binding:"required"`
	Limit int    `json:"limit"`
}

type DatabaseExecuteRequest struct {
	SQL string `json:"sql" binding:"required"`
}

type DatabaseQueryResult struct {
	Columns  []string                 `json:"columns"`
	Rows     []map[string]interface{} `json:"rows"`
	RowCount int                      `json:"rowCount"`
	HasMore  bool                     `json:"hasMore"`
}

type DatabaseExecuteResult struct {
	RowsAffected int64 `json:"rowsAffected"`
	LastInsertID int64 `json:"lastInsertId"`
}
