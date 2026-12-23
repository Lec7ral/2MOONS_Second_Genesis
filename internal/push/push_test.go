package push

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"math/big"
	"testing"
)

func TestEncryptRoundTrip(t *testing.T) {
	ua, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, 16)
	if _, err := rand.Read(auth); err != nil {
		t.Fatal(err)
	}
	p256dh := elliptic.Marshal(elliptic.P256(), ua.X, ua.Y)
	payload := []byte(`{"title":"Ataque inminente","body":"Impacto en 15 min"}`)

	encrypted, err := Encrypt(payload, base64.RawURLEncoding.EncodeToString(p256dh),
		base64.RawURLEncoding.EncodeToString(auth))
	if err != nil {
		t.Fatal(err)
	}
	salt := encrypted[:16]
	rs := binary.BigEndian.Uint32(encrypted[16:20])
	idlen := int(encrypted[20])
	if rs != recordSize || idlen != 65 || len(encrypted) <= 21+idlen {
		t.Fatalf("cabecera aes128gcm inválida: rs=%d idlen=%d len=%d", rs, idlen, len(encrypted))
	}
	ephPub := encrypted[21 : 21+idlen]
	ex, ey := elliptic.Unmarshal(elliptic.P256(), ephPub)
	if ex == nil {
		t.Fatal("clave efímera inválida")
	}
	sharedX, _ := ua.Curve.ScalarMult(ex, ey, ua.D.Bytes())
	shared := sharedX.FillBytes(make([]byte, 32))
	prkKey := hkdfExtract(shared, auth)
	info := append([]byte("WebPush: info\x00"), p256dh...)
	info = append(info, ephPub...)
	ikm, err := hkdfExpand(prkKey, info, 32)
	if err != nil {
		t.Fatal(err)
	}
	prk := hkdfExtract(ikm, salt)
	cek, _ := hkdfExpand(prk, []byte("Content-Encoding: aes128gcm\x00"), 16)
	nonce, _ := hkdfExpand(prk, []byte("Content-Encoding: nonce\x00"), 12)
	block, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(block)
	plain, err := gcm.Open(nil, nonce, encrypted[21+idlen:], encrypted[:21+idlen])
	if err != nil {
		t.Fatalf("descifrado falló: %v", err)
	}
	want := append(append([]byte{}, payload...), 0x02)
	if !bytes.Equal(plain, want) {
		t.Fatalf("plaintext = %q, esperado %q", plain, want)
	}
}

func TestManagerVAPID(t *testing.T) {
	m, err := NewManager("", "mailto:test@local")
	if err != nil {
		t.Fatal(err)
	}
	pub, err := base64.RawURLEncoding.DecodeString(m.PublicKey())
	if err != nil || len(pub) != 65 || pub[0] != 0x04 {
		t.Fatalf("clave pública VAPID inválida: %x (%v)", pub, err)
	}
	d := base64.RawURLEncoding.EncodeToString(m.private.D.FillBytes(make([]byte, 32)))
	m2, err := NewManager(d, "mailto:test@local")
	if err != nil {
		t.Fatal(err)
	}
	if m2.PublicKey() != m.PublicKey() {
		t.Fatal("la clave importada no coincide")
	}
	token, err := m2.vapidToken("https://push.example")
	if err != nil {
		t.Fatal(err)
	}
	parts := bytes.Split([]byte(token), []byte("."))
	if len(parts) != 3 {
		t.Fatalf("JWT malformado: %s", token)
	}
	sig, err := base64.RawURLEncoding.DecodeString(string(parts[2]))
	if err != nil || len(sig) != 64 {
		t.Fatalf("firma ES256 inválida: %x", sig)
	}
	digest := sha256.Sum256(append(append(append([]byte{}, parts[0]...), '.'), parts[1]...))
	r := new(big.Int).SetBytes(sig[:32])
	s := new(big.Int).SetBytes(sig[32:])
	if !ecdsa.Verify(&m2.private.PublicKey, digest[:], r, s) {
		t.Fatal("firma VAPID no verificable")
	}
}
