package group

type CreateGroupDTO struct {
	Name    string `json:"name"`
	OwnerID string `json:"owner_id"`
}

type AddUserToGroupDTO struct {
	GroupID string `json:"group_id"`
	UserID  string `json:"user_id"`
}

type RemoveUserFromGroupDTO struct {
	GroupID string `json:"group_id"`
	UserID  string `json:"user_id"`
}

type PromoteUserToAdminDTO struct {
	GroupID string `json:"group_id"`
	UserID  string `json:"user_id"`
}

type DemoteAdminToUserDTO struct {
	GroupID string `json:"group_id"`
	UserID  string `json:"user_id"`
}

type BanUserFromGroupDTO struct {
	GroupID string `json:"group_id"`
	UserID  string `json:"user_id"`
}

type UnbanUserFromGroupDTO struct {
	GroupID string `json:"group_id"`
	UserID  string `json:"user_id"`
}
