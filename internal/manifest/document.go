package manifest

import (
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/kallsyms/ad-astra/internal/wire"
)

const (
	BasePackageNamespace   uint32 = 0xd00000bb
	UpdatePackageNamespace uint32 = 0xa0000001
	signedEnvelopeSize            = 264
	maxManifestSize               = 2 << 20
)

// Document contains semantic content metadata. The optional signature authenticates
// its canonical protobuf serialization; it cannot be reused after editing metadata.
type Document struct {
	Signature *Signature `json:"signature,omitempty"`
	Content   Content    `json:"content"`
}

// Signature is the wrapper consumed by native 00c05174. Unknown04 is checked
// against zero but its intended future meaning is unestablished. The signature
// is RSA-2048 PSS over SHA256(content), MGF1-SHA256, salt length 16.
type Signature struct {
	Version      uint32 `json:"version"`
	Unknown04    uint32 `json:"unknown_04"`
	RSAPSSSHA256 string `json:"rsa_pss_sha256"`
}

// Native descriptor 013c9df0: namespace 64, entitlement 64, package 1325, file 800.
// Ordered slices preserve the registered patch sequence and signature input.
type Content struct {
	Namespaces   []Namespace   `json:"namespaces,omitempty"`
	Entitlements []Entitlement `json:"entitlements,omitempty"`
	Packages     []Package     `json:"packages"`
	Files        []ContentFile `json:"files,omitempty"`
	GUID         string        `json:"guid"`
}

type Namespace struct {
	ID            uint32  `json:"id"`
	Path          string  `json:"path"`
	UnknownField3 uint32  `json:"unknown_field_3"`
	UnknownField4 *string `json:"unknown_field_4,omitempty"`
}

// Entitlement has native stride e4. Unknown04/AC/B0 are scalar members whose
// policy meaning is not established. B0 is also tested by 00366b88 when deciding
// whether to register packages from a locally unavailable entitlement.
type Entitlement struct {
	ID             uint32              `json:"id"`
	Unknown04      uint32              `json:"unknown_04"`
	License        *LicenseRequirement `json:"license,omitempty"`
	UnknownAC      uint32              `json:"unknown_ac"`
	UnknownB0      bool                `json:"unknown_b0"`
	StoreProductID *string             `json:"store_product_id,omitempty"`
}

type LicenseRequirement struct {
	PSN *PSNLicense `json:"psn,omitempty"`
	// Other platform branches in 013c9c28 are not decoded by this PS3 server.
}

type PSNLicense struct {
	ContentID string `json:"content_id"`
}

type ContentFile struct {
	Name          string  `json:"name"`
	UnknownField2 *uint32 `json:"unknown_field_2,omitempty"`
}

// The key is public verification material from native 012b8160. This is not a
// signing key, and the server cannot issue modified Bungie-signed manifests.
//
//go:embed content/manifest-signing-public.pem
var manifestPublicKeyPEM []byte

//go:embed content/ps3-51273.json
var defaultDocumentJSON []byte

var (
	manifestPublicKeyOnce sync.Once
	manifestPublicKey     *rsa.PublicKey
	manifestPublicKeyErr  error

	defaultResponseOnce sync.Once
	defaultResponseBody []byte
	defaultResponsePkgs int
	defaultResponseErr  error
)

func loadManifestPublicKey() (*rsa.PublicKey, error) {
	manifestPublicKeyOnce.Do(func() {
		block, _ := pem.Decode(manifestPublicKeyPEM)
		if block == nil {
			manifestPublicKeyErr = fmt.Errorf("missing manifest verification key")
			return
		}
		parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			manifestPublicKeyErr = err
			return
		}
		key, ok := parsed.(*rsa.PublicKey)
		if !ok {
			manifestPublicKeyErr = fmt.Errorf("manifest key is not RSA")
			return
		}
		manifestPublicKey = key
	})
	return manifestPublicKey, manifestPublicKeyErr
}

func cachedDefaultResponse() ([]byte, int, error) {
	defaultResponseOnce.Do(func() {
		doc, body, err := parseJSONWithBody(defaultDocumentJSON)
		if err != nil {
			defaultResponseErr = err
			return
		}
		defaultResponseBody = body
		defaultResponsePkgs = len(doc.Content.Packages)
	})
	if defaultResponseErr != nil {
		return nil, 0, defaultResponseErr
	}
	return bytes.Clone(defaultResponseBody), defaultResponsePkgs, nil
}

func Default() (Document, error) { return ParseJSON(defaultDocumentJSON) }

func ParseJSON(data []byte) (Document, error) {
	d, _, err := parseJSONWithBody(data)
	return d, err
}

func parseJSONWithBody(data []byte) (Document, []byte, error) {
	var d Document
	if len(data) > maxManifestSize {
		return d, nil, fmt.Errorf("manifest exceeds size limit")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&d); err != nil {
		return d, nil, err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return d, nil, fmt.Errorf("trailing manifest JSON")
	}
	body, err := d.Marshal()
	if err != nil {
		return d, nil, err
	}
	return d, body, nil
}

func (d Document) Marshal() ([]byte, error) {
	if err := d.Content.Validate(); err != nil {
		return nil, err
	}
	body := d.Content.marshal()
	if d.Signature == nil {
		return body, nil
	}
	s := d.Signature
	if s.Version != 1 || s.Unknown04 != 0 {
		return nil, fmt.Errorf("unsupported manifest signature header")
	}
	signature, err := hex.DecodeString(s.RSAPSSSHA256)
	if err != nil || len(signature) != 256 {
		return nil, fmt.Errorf("manifest signature must be 256 bytes")
	}
	key, err := loadManifestPublicKey()
	if err != nil {
		return nil, err
	}
	digest := sha256.Sum256(body)
	if err := rsa.VerifyPSS(key, crypto.SHA256, digest[:], signature, &rsa.PSSOptions{SaltLength: 16, Hash: crypto.SHA256}); err != nil {
		return nil, fmt.Errorf("manifest signature does not authenticate serialized content: %w", err)
	}
	out := binary.LittleEndian.AppendUint32(nil, s.Version)
	out = binary.LittleEndian.AppendUint32(out, s.Unknown04)
	out = append(out, signature...)
	return append(out, body...), nil
}

func validString(s string, max int) bool {
	return len(s) <= max && utf8.ValidString(s) && !strings.ContainsRune(s, 0)
}

func validFileName(name string) bool {
	if name == "" || name == "." || name == ".." || !validString(name, 256) {
		return false
	}
	return !strings.ContainsAny(name, `/\`)
}

func (c Content) Validate() error {
	if len(c.Namespaces) > 64 || len(c.Entitlements) > 64 || len(c.Packages) > 1325 || len(c.Files) > 800 {
		return fmt.Errorf("manifest exceeds native collection capacity")
	}
	if !validString(c.GUID, 36) || c.GUID == "" {
		return fmt.Errorf("invalid manifest GUID/token")
	}
	namespaces := map[uint32]bool{BasePackageNamespace: true, UpdatePackageNamespace: true}
	declared := map[uint32]bool{}
	for _, n := range c.Namespaces {
		if n.ID == 0 || declared[n.ID] || !validString(n.Path, 128) || n.Path == "" {
			return fmt.Errorf("invalid or duplicate namespace %#x", n.ID)
		}
		if n.UnknownField4 != nil && !validString(*n.UnknownField4, 128) {
			return fmt.Errorf("namespace string exceeds native capacity")
		}
		declared[n.ID] = true
		namespaces[n.ID] = true
	}
	for _, e := range c.Entitlements {
		if e.ID == 0 || declared[e.ID] {
			return fmt.Errorf("invalid or duplicate entitlement %#x", e.ID)
		}
		declared[e.ID] = true
		namespaces[e.ID] = true
		if e.License != nil {
			if e.License.PSN == nil || !validString(e.License.PSN.ContentID, 48) || e.License.PSN.ContentID == "" {
				return fmt.Errorf("invalid PSN license requirement")
			}
		}
		if e.StoreProductID != nil && !validString(*e.StoreProductID, 47) {
			return fmt.Errorf("store product ID exceeds native capacity")
		}
	}
	names := map[string]bool{}
	for _, p := range c.Packages {
		key := fmt.Sprintf("%08x/%s", p.Namespace, p.Name)
		if !namespaces[p.Namespace] {
			return fmt.Errorf("package %s references undeclared namespace %#x", p.Name, p.Namespace)
		}
		if p.ID < 10 || p.ID >= 0xc00 || p.HeaderID64 == 0 || !validFileName(p.Name) || names[key] {
			return fmt.Errorf("invalid or duplicate package %s", p.Name)
		}
		names[key] = true
	}
	files := map[string]bool{}
	for _, f := range c.Files {
		if !validFileName(f.Name) || files[f.Name] {
			return fmt.Errorf("invalid or duplicate content file")
		}
		files[f.Name] = true
	}
	return nil
}

func (c Content) marshal() []byte {
	out := wire.NewEncoder()
	for _, n := range c.Namespaces {
		e := wire.NewEncoder()
		e.Varint(1, uint64(n.ID))
		e.Bytes(2, []byte(n.Path))
		e.Varint(3, uint64(n.UnknownField3))
		if n.UnknownField4 != nil {
			e.Bytes(4, []byte(*n.UnknownField4))
		}
		out.Bytes(1, e.BytesValue())
	}
	for _, ent := range c.Entitlements {
		e := wire.NewEncoder()
		e.Varint(1, uint64(ent.ID))
		e.Varint(2, uint64(ent.Unknown04))
		if ent.License != nil {
			license := wire.NewEncoder()
			psn := wire.NewEncoder()
			psn.Bytes(1, []byte(ent.License.PSN.ContentID))
			license.Bytes(1, psn.BytesValue())
			e.Bytes(3, license.BytesValue())
		}
		e.Varint(4, uint64(ent.UnknownAC))
		var flag uint64
		if ent.UnknownB0 {
			flag = 1
		}
		e.Varint(5, flag)
		if ent.StoreProductID != nil {
			e.Bytes(6, []byte(*ent.StoreProductID))
		}
		out.Bytes(2, e.BytesValue())
	}
	for _, p := range c.Packages {
		e := wire.NewEncoder()
		e.Varint(1, uint64(p.Namespace))
		e.Bytes(2, []byte(p.Name))
		e.Varint(3, uint64(p.ID))
		e.Varint(4, p.HeaderID64)
		out.Bytes(3, e.BytesValue())
	}
	for _, f := range c.Files {
		e := wire.NewEncoder()
		e.Bytes(1, []byte(f.Name))
		if f.UnknownField2 != nil {
			e.Varint(2, uint64(*f.UnknownField2))
		}
		out.Bytes(4, e.BytesValue())
	}
	out.Bytes(5, []byte(c.GUID))
	return out.BytesValue()
}

// decodeRecord rejects unmodeled data instead of preserving an opaque extension
// to replay. A capital letter marks a required field; lowercase is optional.
// U/u = uint32; V/v = uint64; S/s = string or nested protobuf bytes.
func decodeRecord(data []byte, types string) (map[int]wire.Field, error) {
	fields, err := wire.Parse(data)
	if err != nil {
		return nil, err
	}
	out := make(map[int]wire.Field, len(fields))
	for _, f := range fields {
		if f.Number < 1 || f.Number > len(types) {
			return nil, fmt.Errorf("unsupported manifest field %d", f.Number)
		}
		if _, ok := out[f.Number]; ok {
			return nil, fmt.Errorf("duplicate manifest field %d", f.Number)
		}
		kind := types[f.Number-1]
		want := wire.TypeVarint
		if kind == 'S' || kind == 's' {
			want = wire.TypeBytes
		}
		if f.Type != want || ((kind == 'U' || kind == 'u') && f.Value > math.MaxUint32) {
			return nil, fmt.Errorf("invalid manifest field %d", f.Number)
		}
		out[f.Number] = f
	}
	for i, k := range []byte(types) {
		if k >= 'A' && k <= 'Z' {
			if _, ok := out[i+1]; !ok {
				return nil, fmt.Errorf("missing manifest field %d", i+1)
			}
		}
	}
	return out, nil
}

func Parse(data []byte) (Document, error) {
	d, _, err := parseWithBody(data)
	return d, err
}

func parseWithBody(data []byte) (Document, []byte, error) {
	var d Document
	if len(data) > maxManifestSize {
		return d, nil, fmt.Errorf("manifest exceeds size limit")
	}
	body := data
	if len(data) > 0 && data[0] == 1 {
		if len(data) < signedEnvelopeSize {
			return d, nil, fmt.Errorf("truncated signed manifest")
		}
		d.Signature = &Signature{Version: binary.LittleEndian.Uint32(data), Unknown04: binary.LittleEndian.Uint32(data[4:]), RSAPSSSHA256: hex.EncodeToString(data[8:signedEnvelopeSize])}
		body = data[signedEnvelopeSize:]
	}
	fields, err := wire.Parse(body)
	if err != nil {
		return d, nil, err
	}
	guidSeen := false
	for _, f := range fields {
		if f.Type != wire.TypeBytes {
			return d, nil, fmt.Errorf("invalid manifest root field type")
		}
		switch f.Number {
		case 1:
			r, err := decodeRecord(f.Bytes, "USUs")
			if err != nil {
				return d, nil, err
			}
			n := Namespace{ID: uint32(r[1].Value), Path: string(r[2].Bytes), UnknownField3: uint32(r[3].Value)}
			if v, ok := r[4]; ok {
				s := string(v.Bytes)
				n.UnknownField4 = &s
			}
			d.Content.Namespaces = append(d.Content.Namespaces, n)
		case 2:
			r, err := decodeRecord(f.Bytes, "UUsUUs")
			if err != nil {
				return d, nil, err
			}
			if r[5].Value > 1 {
				return d, nil, fmt.Errorf("entitlement bool is not 0/1")
			}
			e := Entitlement{ID: uint32(r[1].Value), Unknown04: uint32(r[2].Value), UnknownAC: uint32(r[4].Value), UnknownB0: r[5].Value != 0}
			if v, ok := r[3]; ok {
				license, err := decodeRecord(v.Bytes, "S")
				if err != nil {
					return d, nil, err
				}
				psn, err := decodeRecord(license[1].Bytes, "S")
				if err != nil {
					return d, nil, err
				}
				e.License = &LicenseRequirement{PSN: &PSNLicense{ContentID: string(psn[1].Bytes)}}
			}
			if v, ok := r[6]; ok {
				s := string(v.Bytes)
				e.StoreProductID = &s
			}
			d.Content.Entitlements = append(d.Content.Entitlements, e)
		case 3:
			r, err := decodeRecord(f.Bytes, "USUV")
			if err != nil {
				return d, nil, err
			}
			d.Content.Packages = append(d.Content.Packages, Package{Namespace: uint32(r[1].Value), Name: string(r[2].Bytes), ID: uint32(r[3].Value), HeaderID64: r[4].Value})
		case 4:
			r, err := decodeRecord(f.Bytes, "Su")
			if err != nil {
				return d, nil, err
			}
			file := ContentFile{Name: string(r[1].Bytes)}
			if v, ok := r[2]; ok {
				x := uint32(v.Value)
				file.UnknownField2 = &x
			}
			d.Content.Files = append(d.Content.Files, file)
		case 5:
			if guidSeen {
				return d, nil, fmt.Errorf("duplicate manifest GUID")
			}
			guidSeen = true
			d.Content.GUID = string(f.Bytes)
		default:
			return d, nil, fmt.Errorf("unsupported manifest root field %d", f.Number)
		}
	}
	marshaled, err := d.Marshal()
	if err != nil {
		return d, nil, err
	}
	return d, marshaled, nil
}
