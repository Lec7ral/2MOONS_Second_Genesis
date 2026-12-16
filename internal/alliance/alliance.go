// Package alliance contiene las reglas de validación y permisos de alianzas
// del port de 2Moons. Sin dependencias externas.
package alliance

import (
	"fmt"
	"regexp"
)

// Permission es un conjunto de permisos de un rango (bitmask).
type Permission int

// Permisos disponibles en un rango de alianza.
const (
	PermissionInvite Permission = 1 << iota
	PermissionKick
	PermissionManageRanks
	PermissionChat
	PermissionDiplomacy
)

// AllPermissions agrupa todos los permisos (rango de fundador).
const AllPermissions = PermissionInvite | PermissionKick | PermissionManageRanks |
	PermissionChat | PermissionDiplomacy

// Has comprueba si el conjunto incluye un permiso.
func (p Permission) Has(permission Permission) bool {
	return p&permission != 0
}

var tagPattern = regexp.MustCompile(`^[A-Za-z0-9]{2,8}$`)

// ValidateTag valida la etiqueta de la alianza (2-8 alfanuméricos).
func ValidateTag(tag string) error {
	if !tagPattern.MatchString(tag) {
		return fmt.Errorf("la etiqueta debe tener 2-8 caracteres alfanuméricos")
	}
	return nil
}

// ValidateName valida el nombre de la alianza (3-32 caracteres).
func ValidateName(name string) error {
	if len(name) < 3 || len(name) > 32 {
		return fmt.Errorf("el nombre debe tener entre 3 y 32 caracteres")
	}
	return nil
}

// CanKick indica si un miembro puede expulsar a otro.
func CanKick(actorIsOwner bool, actorPermission Permission, targetIsOwner bool) bool {
	if targetIsOwner {
		return false
	}
	if actorIsOwner {
		return true
	}
	return actorPermission.Has(PermissionKick)
}

// CanManageRanks indica si un miembro puede crear o asignar rangos.
func CanManageRanks(actorIsOwner bool, actorPermission Permission, targetIsOwner bool) bool {
	if targetIsOwner {
		return false
	}
	return actorIsOwner || actorPermission.Has(PermissionManageRanks)
}
