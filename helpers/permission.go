package helpers

import "commerce/models"

func GetPermissionMap(roles []models.Role) map[string]bool {
	permissionMap := make(map[string]bool)

	for _, role := range roles {
		for _, permission := range role.Permissions {
			permissionMap[permission.Name] = true
		}
	}

	return permissionMap
}
