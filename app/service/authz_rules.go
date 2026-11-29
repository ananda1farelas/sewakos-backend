package service

import "github.com/ananda1farelas/sewakos-backend/helper"

func Can(ps *helper.PermissionSet, role, permission string) bool {
	if role == "" || permission == "" {
		return false // fail closed
	}
	return ps.Has(role, permission)
}
