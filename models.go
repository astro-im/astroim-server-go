package astroim

import "encoding/json"

type apiEnvelope struct {
	Code      *int            `json:"code"`
	ErrorCode string          `json:"errorCode"`
	Message   string          `json:"message"`
	RequestID string          `json:"requestId"`
	Data      json.RawMessage `json:"data"`
}

// --- Boolean operation views ---

type UpdatedResult struct {
	Updated bool `json:"updated"`
}

type ResetResult struct {
	Reset bool `json:"reset"`
}

type LoggedOutResult struct {
	LoggedOut bool `json:"loggedOut"`
}

type KickedResult struct {
	Kicked bool `json:"kicked"`
}

type RevokedResult struct {
	Revoked bool `json:"revoked"`
}

type UnmutedResult struct {
	Unmuted bool `json:"unmuted"`
}

type DissolvedResult struct {
	Dissolved bool `json:"dissolved"`
}

type RemovedResult struct {
	Removed bool `json:"removed"`
}

type MutedResult struct {
	Muted bool `json:"muted"`
}

type TransferredResult struct {
	Transferred bool `json:"transferred"`
}

type RoleResult struct {
	Admin bool `json:"admin"`
}

type RecalledResult struct {
	Recalled bool `json:"recalled"`
}

// --- Users, Tokens & Devices ---

type CreateUserReq struct {
	AccountID string `json:"accountId"`
	Password  string `json:"password"`
	Nickname  string `json:"nickname,omitempty"`
	Avatar    string `json:"avatar,omitempty"`
	Phone     string `json:"phone,omitempty"`
	Email     string `json:"email,omitempty"`
	Signature string `json:"signature,omitempty"`
}

type ListUsersQuery struct {
	Keyword string
	Page    int
	Size    int
}

type UpdateProfileReq struct {
	Nickname  string `json:"nickname,omitempty"`
	Avatar    string `json:"avatar,omitempty"`
	Signature string `json:"signature,omitempty"`
	Phone     string `json:"phone,omitempty"`
	Email     string `json:"email,omitempty"`
}

type ResetPasswordReq struct {
	NewPassword string `json:"newPassword"`
	OperatorID  string `json:"operatorId,omitempty"`
}

type IssueTokenReq struct {
	DeviceID   string `json:"deviceId,omitempty"`
	TTLSeconds *int   `json:"ttlSeconds,omitempty"`
	ClientIP   string `json:"clientIp,omitempty"`
}

type UserView struct {
	UserID       string `json:"userId"`
	AccountID    string `json:"accountId"`
	Nickname     string `json:"nickname"`
	Avatar       string `json:"avatar"`
	Phone        string `json:"phone"`
	Email        string `json:"email"`
	Signature    string `json:"signature"`
	Status       string `json:"status"`
	OnlineStatus string `json:"onlineStatus"`
	FriendCount  int    `json:"friendCount"`
	GroupCount   int    `json:"groupCount"`
}

type PagedUsersView struct {
	Items      []UserView `json:"items"`
	Page       int        `json:"page"`
	Size       int        `json:"size"`
	TotalCount int        `json:"totalCount"`
	TotalPages int        `json:"totalPages"`
}

type TokenView struct {
	UserID           string `json:"userId"`
	Nickname         string `json:"nickname"`
	AccessToken      string `json:"accessToken"`
	RefreshToken     string `json:"refreshToken"`
	AccessExpiresAt  int64  `json:"accessExpiresAt"`
	RefreshExpiresAt int64  `json:"refreshExpiresAt"`
}

type DeviceView struct {
	DeviceID       string `json:"deviceId"`
	DeviceName     string `json:"deviceName"`
	DeviceType     string `json:"deviceType"`
	Status         string `json:"status"`
	AppVersion     string `json:"appVersion"`
	ClientIP       string `json:"clientIp"`
	ClientLocation string `json:"clientLocation"`
	LastActiveTime int64  `json:"lastActiveTime"`
}

// --- Moderation (Bans & Mutes) ---

type CreateBanReq struct {
	UserID          string `json:"userId,omitempty"`
	IPAddress       string `json:"ipAddress,omitempty"`
	DeviceID        string `json:"deviceId,omitempty"`
	Permanent       bool   `json:"permanent"`
	DurationSeconds int64  `json:"durationSeconds"`
	Reason          string `json:"reason,omitempty"`
}

type ListBansQuery struct {
	UserID string
	Page   int
	Size   int
}

type MuteUserReq struct {
	DurationSeconds int64  `json:"durationSeconds"`
	Reason          string `json:"reason,omitempty"`
	OperatorID      string `json:"operatorId,omitempty"`
}

type UnmuteUserQuery struct {
	Reason     string
	OperatorID string
}

type BanRecordView struct {
	BanID        int64  `json:"banId"`
	UserID       string `json:"userId"`
	IPAddress    string `json:"ipAddress"`
	DeviceID     string `json:"deviceId"`
	BanType      string `json:"banType"`
	Status       string `json:"status"`
	Description  string `json:"description"`
	StartTimeSec int64  `json:"startTimeSec"`
	EndTimeSec   int64  `json:"endTimeSec"`
}

type PagedBansView struct {
	Items      []BanRecordView `json:"items"`
	Page       int             `json:"page"`
	Size       int             `json:"size"`
	TotalCount int             `json:"totalCount"`
}

type UserMuteView struct {
	UserID        string `json:"userId"`
	Muted         bool   `json:"muted"`
	MuteEndTimeMs int64  `json:"muteEndTimeMs"`
	Reason        string `json:"reason"`
}

// --- Groups ---

type CreateGroupReq struct {
	OwnerUserID      string   `json:"ownerUserId"`
	GroupName        string   `json:"groupName"`
	GroupAvatar      string   `json:"groupAvatar,omitempty"`
	GroupDescription string   `json:"groupDescription,omitempty"`
	MaxMemberCount   *int     `json:"maxMemberCount,omitempty"`
	InitialMemberIDs []string `json:"initialMemberIds,omitempty"`
	CustomGroupID    string   `json:"customGroupId,omitempty"`
}

type ListGroupsQuery struct {
	Keyword string
	Page    int
	Size    int
}

type UpdateGroupReq struct {
	GroupName         string `json:"groupName,omitempty"`
	GroupAvatar       string `json:"groupAvatar,omitempty"`
	GroupDescription  string `json:"groupDescription,omitempty"`
	GroupAnnouncement string `json:"groupAnnouncement,omitempty"`
	Reason            string `json:"reason,omitempty"`
}

type ListMembersQuery struct {
	Page int
	Size int
}

type AddMembersReq struct {
	MemberUserIDs  []string `json:"memberUserIds"`
	OperatorUserID string   `json:"operatorUserId,omitempty"`
}

type MuteAllReq struct {
	Muted  bool   `json:"muted"`
	Reason string `json:"reason,omitempty"`
}

type MuteMemberReq struct {
	MuteUntilMs int64  `json:"muteUntilMs"`
	Reason      string `json:"reason,omitempty"`
}

type TransferOwnerReq struct {
	NewOwnerUserID      string `json:"newOwnerUserId"`
	KeepOldOwnerAsAdmin bool   `json:"keepOldOwnerAsAdmin"`
	Reason              string `json:"reason,omitempty"`
}

type SetMemberRoleReq struct {
	Admin  bool   `json:"admin"`
	Reason string `json:"reason,omitempty"`
}

type GroupView struct {
	GroupID           string `json:"groupId"`
	GroupName         string `json:"groupName"`
	GroupAvatar       string `json:"groupAvatar"`
	GroupDescription  string `json:"groupDescription"`
	GroupAnnouncement string `json:"groupAnnouncement"`
	OwnerUserID       string `json:"ownerUserId"`
	MemberCount       int    `json:"memberCount"`
	MaxMemberCount    int    `json:"maxMemberCount"`
	MuteAll           bool   `json:"muteAll"`
	Banned            bool   `json:"banned"`
	Status            string `json:"status"`
	CreatedAtMs       int64  `json:"createdAtMs"`
	UpdatedAtMs       int64  `json:"updatedAtMs"`
}

type PagedGroupsView struct {
	Items      []GroupView `json:"items"`
	Page       int         `json:"page"`
	Size       int         `json:"size"`
	TotalCount int         `json:"totalCount"`
	TotalPages int         `json:"totalPages"`
}

type GroupMemberView struct {
	UserID       string `json:"userId"`
	Alias        string `json:"alias"`
	Admin        bool   `json:"admin"`
	Status       string `json:"status"`
	JoinTimeMs   int64  `json:"joinTimeMs"`
	MutedUntilMs int64  `json:"mutedUntilMs"`
}

type PagedGroupMembersView struct {
	Items      []GroupMemberView `json:"items"`
	Page       int               `json:"page"`
	Size       int               `json:"size"`
	TotalCount int               `json:"totalCount"`
}

type AddMembersView struct {
	GroupID    string `json:"groupId"`
	AddedCount int    `json:"addedCount"`
}

// --- Messages ---

type SendMessageReq struct {
	SenderUserID     string `json:"senderUserId"`
	TargetID         string `json:"targetId"`
	ConversationType string `json:"conversationType"`
	Content          string `json:"content"`
	SystemTip        bool   `json:"systemTip"`
	ExtJSON          string `json:"extJson,omitempty"`
	ClientMsgID      string `json:"clientMsgId,omitempty"`
}

type SendMessageView struct {
	ServerMsgID     string `json:"serverMsgId"`
	ConversationID  string `json:"conversationId"`
	ConversationSeq int64  `json:"conversationSeq"`
	SendTimeMs      int64  `json:"sendTimeMs"`
}

type RecallMessageReq struct {
	TargetID         string `json:"targetId"`
	ConversationType string `json:"conversationType"`
	OperatorUserID   string `json:"operatorUserId,omitempty"`
	Reason           string `json:"reason,omitempty"`
}
