package AccountService

import "fmt"

type Permission struct {
	Resource  string
	AccountID string
	Action    string
}

type PermissionDA struct {
	Resource  string
	Resource2 string
	Action    string
}

type PermissionBW struct {
	Resource  string
	AccountID string
	Resource2 string
	Action    string
}

func NewPermission(resource string, accountID string, action string) Permission {
	return Permission{
		Resource:  resource,
		AccountID: accountID,
		Action:    action,
	}
}

func NewPermissionBW(resource string, accountID string, Resource2 string, action string) PermissionBW {
	return PermissionBW{
		Resource:  resource,
		AccountID: accountID,
		Resource2: Resource2,
		Action:    action,
	}
}

func NewPermissionDA(resource string, resource2 string, action string) PermissionDA {
	return PermissionDA{
		Resource:  resource,
		Resource2: resource2,
		Action:    action,
	}
}

func (p Permission) String() string {
	return fmt.Sprintf("%s:%s %s", p.Resource, p.AccountID, p.Action)
}
