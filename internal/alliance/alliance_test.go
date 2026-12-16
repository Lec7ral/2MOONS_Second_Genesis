package alliance

import "testing"

func TestValidateTag(t *testing.T) {
	valid := []string{"ABC", "RNGDS", "x1"}
	for _, tag := range valid {
		if err := ValidateTag(tag); err != nil {
			t.Fatalf("ValidateTag(%q) = %v, want nil", tag, err)
		}
	}

	invalid := []string{"", "a", "con espacio", "demasiadolargo", "ñandú"}
	for _, tag := range invalid {
		if err := ValidateTag(tag); err == nil {
			t.Fatalf("ValidateTag(%q) debería fallar", tag)
		}
	}
}

func TestValidateName(t *testing.T) {
	if err := ValidateName("Los Renegados"); err != nil {
		t.Fatalf("ValidateName válido = %v", err)
	}
	if err := ValidateName("ab"); err == nil {
		t.Fatal("nombre corto debería fallar")
	}
}

func TestPermissions(t *testing.T) {
	perms := PermissionInvite | PermissionChat
	if !perms.Has(PermissionInvite) || !perms.Has(PermissionChat) {
		t.Fatalf("permisos = %v", perms)
	}
	if perms.Has(PermissionKick) {
		t.Fatal("no debería tener permiso de expulsión")
	}
	if !AllPermissions.Has(PermissionDiplomacy) {
		t.Fatal("AllPermissions debería incluirlo todo")
	}
}

func TestCanKick(t *testing.T) {
	if !CanKick(true, 0, false) {
		t.Fatal("el fundador debería poder expulsar")
	}
	if CanKick(false, PermissionKick, true) {
		t.Fatal("no se puede expulsar al fundador")
	}
	if !CanKick(false, PermissionKick, false) {
		t.Fatal("con permiso debería poder expulsar")
	}
	if CanKick(false, PermissionChat, false) {
		t.Fatal("sin permiso no debería poder expulsar")
	}
}

func TestCanManageRanks(t *testing.T) {
	if !CanManageRanks(true, 0, false) {
		t.Fatal("el fundador debería gestionar rangos")
	}
	if CanManageRanks(false, PermissionManageRanks, true) {
		t.Fatal("no se puede gestionar el rango del fundador")
	}
	if !CanManageRanks(false, PermissionManageRanks, false) {
		t.Fatal("con permiso debería gestionar rangos")
	}
}
