package helper

import "sync"

type PermissionSet struct {
	mu          sync.RWMutex
	permissions map[string]map[string]bool // role -> set of permission names
}

func NewPermissionSet(rolePermissions map[string][]string) *PermissionSet {
	ps := &PermissionSet{
		permissions: make(map[string]map[string]bool),
	}

	for role, perms := range rolePermissions {
		set := make(map[string]bool)
		for _, p := range perms {
			set[p] = true
		}
		ps.permissions[role] = set
	}

	return ps
}

func (ps *PermissionSet) Has(role, permission string) bool {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	set, ok := ps.permissions[role]
	if !ok {
		return false // fail closed: role tidak dikenal
	}

	return set[permission]
}
