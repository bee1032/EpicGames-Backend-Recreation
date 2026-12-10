package AccountService

import "fmt"

type Permission struct {
	Resource  string
	AccountID string
	Action    string
}

func NewPermission(resource string, accountID string, action string) Permission {
	return Permission{
		Resource:  resource,
		AccountID: accountID,
		Action:    action,
	}
}

func (p Permission) String() string {
	return fmt.Sprintf("%s:%s %s", p.Resource, p.AccountID, p.Action)
}
