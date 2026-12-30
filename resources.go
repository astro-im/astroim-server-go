package astroim

import (
	"context"
	"net/http"
	"strconv"
	"strings"
)

// UsersService provides User, Auth Token, and Active Device Server OpenAPI operations.
type UsersService struct {
	c *Client
}

func (s *UsersService) Create(ctx context.Context, req CreateUserReq) (*UserView, error) {
	accountID, err := ValidateSafeID(req.AccountID, "accountId")
	if err != nil {
		return nil, err
	}
	req.AccountID = accountID
	var out UserView
	if err := s.c.request(ctx, http.MethodPost, "/v1/users", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *UsersService) List(ctx context.Context, q ListUsersQuery) (*PagedUsersView, error) {
	page := q.Page
	if page <= 0 {
		page = 1
	}
	size := q.Size
	if size <= 0 {
		size = 20
	}
	pairs := []queryPair{
		{key: "keyword", val: q.Keyword},
		{key: "page", val: strconv.Itoa(page)},
		{key: "size", val: strconv.Itoa(size)},
	}
	var out PagedUsersView
	if err := s.c.request(ctx, http.MethodGet, "/v1/users", pairs, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *UsersService) Get(ctx context.Context, userID string) (*UserView, error) {
	uid, err := ValidateSafeID(userID, "userId")
	if err != nil {
		return nil, err
	}
	var out UserView
	if err := s.c.request(ctx, http.MethodGet, "/v1/users/"+encodeSegment(uid), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *UsersService) UpdateProfile(ctx context.Context, userID string, req UpdateProfileReq) (*UpdatedResult, error) {
	uid, err := ValidateSafeID(userID, "userId")
	if err != nil {
		return nil, err
	}
	var out UpdatedResult
	if err := s.c.request(ctx, http.MethodPatch, "/v1/users/"+encodeSegment(uid), nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *UsersService) ResetPassword(ctx context.Context, userID string, req ResetPasswordReq) (*ResetResult, error) {
	uid, err := ValidateSafeID(userID, "userId")
	if err != nil {
		return nil, err
	}
	var out ResetResult
	if err := s.c.request(ctx, http.MethodPost, "/v1/users/"+encodeSegment(uid)+"/password-reset", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *UsersService) IssueToken(ctx context.Context, userID string, req *IssueTokenReq) (*TokenView, error) {
	uid, err := ValidateSafeID(userID, "userId")
	if err != nil {
		return nil, err
	}
	var body any = map[string]any{}
	if req != nil {
		body = req
	}
	var out TokenView
	if err := s.c.request(ctx, http.MethodPost, "/v1/users/"+encodeSegment(uid)+"/token", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *UsersService) RefreshToken(ctx context.Context, refreshToken string) (*TokenView, error) {
	var out TokenView
	body := map[string]string{"refreshToken": strings.TrimSpace(refreshToken)}
	if err := s.c.request(ctx, http.MethodPost, "/v1/users/token/refresh", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *UsersService) Logout(ctx context.Context, accessToken string) (*LoggedOutResult, error) {
	var out LoggedOutResult
	body := map[string]string{"accessToken": strings.TrimSpace(accessToken)}
	if err := s.c.request(ctx, http.MethodPost, "/v1/users/logout", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *UsersService) ListDevices(ctx context.Context, userID string) ([]DeviceView, error) {
	uid, err := ValidateSafeID(userID, "userId")
	if err != nil {
		return nil, err
	}
	var out []DeviceView
	if err := s.c.request(ctx, http.MethodGet, "/v1/users/"+encodeSegment(uid)+"/devices", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *UsersService) KickDevice(ctx context.Context, userID, deviceID string) (*KickedResult, error) {
	uid, err := ValidateSafeID(userID, "userId")
	if err != nil {
		return nil, err
	}
	did, err := ValidateSafeID(deviceID, "deviceId")
	if err != nil {
		return nil, err
	}
	var out KickedResult
	path := "/v1/users/" + encodeSegment(uid) + "/devices/" + encodeSegment(did)
	if err := s.c.request(ctx, http.MethodDelete, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BansService provides Moderation (Bans & Global User Mutes) Server OpenAPI operations.
type BansService struct {
	c *Client
}

func (s *BansService) Create(ctx context.Context, req CreateBanReq) (*BanRecordView, error) {
	var out BanRecordView
	if err := s.c.request(ctx, http.MethodPost, "/v1/bans", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *BansService) List(ctx context.Context, q ListBansQuery) (*PagedBansView, error) {
	page := q.Page
	if page <= 0 {
		page = 1
	}
	size := q.Size
	if size <= 0 {
		size = 20
	}
	pairs := []queryPair{
		{key: "userId", val: q.UserID},
		{key: "page", val: strconv.Itoa(page)},
		{key: "size", val: strconv.Itoa(size)},
	}
	var out PagedBansView
	if err := s.c.request(ctx, http.MethodGet, "/v1/bans", pairs, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *BansService) Revoke(ctx context.Context, banID int64, reason string) (*RevokedResult, error) {
	bid, err := ValidateSafeID(strconv.FormatInt(banID, 10), "banId")
	if err != nil {
		return nil, err
	}
	pairs := []queryPair{{key: "reason", val: reason}}
	var out RevokedResult
	if err := s.c.request(ctx, http.MethodDelete, "/v1/bans/"+encodeSegment(bid), pairs, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *BansService) MuteUser(ctx context.Context, userID string, req MuteUserReq) (*UserMuteView, error) {
	uid, err := ValidateSafeID(userID, "userId")
	if err != nil {
		return nil, err
	}
	var out UserMuteView
	if err := s.c.request(ctx, http.MethodPost, "/v1/users/"+encodeSegment(uid)+"/mute", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *BansService) UnmuteUser(ctx context.Context, userID string, q UnmuteUserQuery) (*UnmutedResult, error) {
	uid, err := ValidateSafeID(userID, "userId")
	if err != nil {
		return nil, err
	}
	pairs := []queryPair{
		{key: "reason", val: q.Reason},
		{key: "operatorId", val: q.OperatorID},
	}
	var out UnmutedResult
	if err := s.c.request(ctx, http.MethodDelete, "/v1/users/"+encodeSegment(uid)+"/mute", pairs, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GroupsService provides Standard Group Management Server OpenAPI operations (non-E2EE only).
type GroupsService struct {
	c *Client
}

func (s *GroupsService) Create(ctx context.Context, req CreateGroupReq) (*GroupView, error) {
	ownerID, err := ValidateSafeID(req.OwnerUserID, "ownerUserId")
	if err != nil {
		return nil, err
	}
	req.OwnerUserID = ownerID
	if strings.TrimSpace(req.CustomGroupID) != "" {
		gid, err := ValidateNonEncryptedGroupID(req.CustomGroupID, "customGroupId")
		if err != nil {
			return nil, err
		}
		req.CustomGroupID = gid
	}
	var out GroupView
	if err := s.c.request(ctx, http.MethodPost, "/v1/groups", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *GroupsService) List(ctx context.Context, q ListGroupsQuery) (*PagedGroupsView, error) {
	page := q.Page
	if page <= 0 {
		page = 1
	}
	size := q.Size
	if size <= 0 {
		size = 20
	}
	pairs := []queryPair{
		{key: "keyword", val: q.Keyword},
		{key: "page", val: strconv.Itoa(page)},
		{key: "size", val: strconv.Itoa(size)},
	}
	var out PagedGroupsView
	if err := s.c.request(ctx, http.MethodGet, "/v1/groups", pairs, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *GroupsService) Get(ctx context.Context, groupID string) (*GroupView, error) {
	gid, err := ValidateNonEncryptedGroupID(groupID, "groupId")
	if err != nil {
		return nil, err
	}
	var out GroupView
	if err := s.c.request(ctx, http.MethodGet, "/v1/groups/"+encodeSegment(gid), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *GroupsService) Update(ctx context.Context, groupID string, req UpdateGroupReq) (*UpdatedResult, error) {
	gid, err := ValidateNonEncryptedGroupID(groupID, "groupId")
	if err != nil {
		return nil, err
	}
	var out UpdatedResult
	if err := s.c.request(ctx, http.MethodPatch, "/v1/groups/"+encodeSegment(gid), nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *GroupsService) Dissolve(ctx context.Context, groupID, reason string) (*DissolvedResult, error) {
	gid, err := ValidateNonEncryptedGroupID(groupID, "groupId")
	if err != nil {
		return nil, err
	}
	pairs := []queryPair{{key: "reason", val: reason}}
	var out DissolvedResult
	if err := s.c.request(ctx, http.MethodDelete, "/v1/groups/"+encodeSegment(gid), pairs, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *GroupsService) ListMembers(ctx context.Context, groupID string, q ListMembersQuery) (*PagedGroupMembersView, error) {
	gid, err := ValidateNonEncryptedGroupID(groupID, "groupId")
	if err != nil {
		return nil, err
	}
	page := q.Page
	if page <= 0 {
		page = 1
	}
	size := q.Size
	if size <= 0 {
		size = 20
	}
	pairs := []queryPair{
		{key: "page", val: strconv.Itoa(page)},
		{key: "size", val: strconv.Itoa(size)},
	}
	var out PagedGroupMembersView
	if err := s.c.request(ctx, http.MethodGet, "/v1/groups/"+encodeSegment(gid)+"/members", pairs, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *GroupsService) AddMembers(ctx context.Context, groupID string, req AddMembersReq) (*AddMembersView, error) {
	gid, err := ValidateNonEncryptedGroupID(groupID, "groupId")
	if err != nil {
		return nil, err
	}
	var out AddMembersView
	if err := s.c.request(ctx, http.MethodPost, "/v1/groups/"+encodeSegment(gid)+"/members", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *GroupsService) RemoveMember(ctx context.Context, groupID, userID, reason string) (*RemovedResult, error) {
	gid, err := ValidateNonEncryptedGroupID(groupID, "groupId")
	if err != nil {
		return nil, err
	}
	uid, err := ValidateSafeID(userID, "userId")
	if err != nil {
		return nil, err
	}
	pairs := []queryPair{{key: "reason", val: reason}}
	var out RemovedResult
	path := "/v1/groups/" + encodeSegment(gid) + "/members/" + encodeSegment(uid)
	if err := s.c.request(ctx, http.MethodDelete, path, pairs, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *GroupsService) MuteAll(ctx context.Context, groupID string, req MuteAllReq) (*MutedResult, error) {
	gid, err := ValidateNonEncryptedGroupID(groupID, "groupId")
	if err != nil {
		return nil, err
	}
	var out MutedResult
	if err := s.c.request(ctx, http.MethodPost, "/v1/groups/"+encodeSegment(gid)+"/mute-all", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *GroupsService) MuteMember(ctx context.Context, groupID, userID string, req MuteMemberReq) (*UpdatedResult, error) {
	gid, err := ValidateNonEncryptedGroupID(groupID, "groupId")
	if err != nil {
		return nil, err
	}
	uid, err := ValidateSafeID(userID, "userId")
	if err != nil {
		return nil, err
	}
	var out UpdatedResult
	path := "/v1/groups/" + encodeSegment(gid) + "/members/" + encodeSegment(uid) + "/mute"
	if err := s.c.request(ctx, http.MethodPost, path, nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *GroupsService) TransferOwner(ctx context.Context, groupID string, req TransferOwnerReq) (*TransferredResult, error) {
	gid, err := ValidateNonEncryptedGroupID(groupID, "groupId")
	if err != nil {
		return nil, err
	}
	newOwner, err := ValidateSafeID(req.NewOwnerUserID, "newOwnerUserId")
	if err != nil {
		return nil, err
	}
	req.NewOwnerUserID = newOwner
	var out TransferredResult
	if err := s.c.request(ctx, http.MethodPost, "/v1/groups/"+encodeSegment(gid)+"/transfer-owner", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *GroupsService) SetMemberRole(ctx context.Context, groupID, userID string, req SetMemberRoleReq) (*RoleResult, error) {
	gid, err := ValidateNonEncryptedGroupID(groupID, "groupId")
	if err != nil {
		return nil, err
	}
	uid, err := ValidateSafeID(userID, "userId")
	if err != nil {
		return nil, err
	}
	var out RoleResult
	path := "/v1/groups/" + encodeSegment(gid) + "/members/" + encodeSegment(uid) + "/role"
	if err := s.c.request(ctx, http.MethodPut, path, nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MessagesService provides Server-side Message Send & Recall OpenAPI operations (non-E2EE only).
type MessagesService struct {
	c *Client
}

func (s *MessagesService) Send(ctx context.Context, req SendMessageReq) (*SendMessageView, error) {
	senderID, err := ValidateSafeID(req.SenderUserID, "senderUserId")
	if err != nil {
		return nil, err
	}
	req.SenderUserID = senderID
	isGroup := strings.EqualFold(strings.TrimSpace(req.ConversationType), "GROUP")
	var targetID string
	if isGroup {
		targetID, err = ValidateNonEncryptedGroupID(req.TargetID, "targetId")
	} else {
		targetID, err = ValidateSafeID(req.TargetID, "targetId")
	}
	if err != nil {
		return nil, err
	}
	req.TargetID = targetID
	var out SendMessageView
	if err := s.c.request(ctx, http.MethodPost, "/v1/messages/send", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *MessagesService) Recall(ctx context.Context, messageID string, req RecallMessageReq) (*RecalledResult, error) {
	mid, err := ValidateNonEncryptedMessageID(messageID, "messageId")
	if err != nil {
		return nil, err
	}
	isGroup := strings.EqualFold(strings.TrimSpace(req.ConversationType), "GROUP")
	var targetID string
	if isGroup {
		targetID, err = ValidateNonEncryptedGroupID(req.TargetID, "targetId")
	} else {
		targetID, err = ValidateSafeID(req.TargetID, "targetId")
	}
	if err != nil {
		return nil, err
	}
	req.TargetID = targetID
	var out RecalledResult
	if err := s.c.request(ctx, http.MethodPost, "/v1/messages/"+encodeSegment(mid)+"/recall", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
