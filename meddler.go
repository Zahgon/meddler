package meddler

// Meddler is the interface for a field meddler. Implementations can be
// registered to convert struct fields being loaded and saved in the database.
type Meddler interface {
	// PreRead is called before a Scan operation. It is given a pointer to
	// the raw struct field, and returns the value that will be given to
	// the database driver.
	PreRead(fieldAddr interface{}) (scanTarget interface{}, err error)

	// PostRead is called after a Scan operation. It is given the value returned
	// by PreRead and a pointer to the raw struct field. It is expected to fill
	// in the struct field if the two are different.
	PostRead(fieldAddr interface{}, scanTarget interface{}) error

	// PreWrite is called before an Insert or Update operation. It is given
	// a pointer to the raw struct field, and returns the value that will be
	// given to the database driver.
	PreWrite(field interface{}) (saveValue interface{}, err error)
}

// Register sets up a meddler type. Meddlers get a chance to meddle with the
// data being loaded or saved when a field is annotated with the name of the meddler.
// The registry is global.
func Register(name string, m Meddler) { _ = "STUB: not implemented"; return }

var registry = make(map[string]Meddler)

func init() {
	Register("identity", IdentityMeddler(false))
	Register("localtime", TimeMeddler{ZeroIsNull: false, Local: true})
	Register("localtimez", TimeMeddler{ZeroIsNull: true, Local: true})
	Register("utctime", TimeMeddler{ZeroIsNull: false, Local: false})
	Register("utctimez", TimeMeddler{ZeroIsNull: true, Local: false})
	Register("zeroisnull", ZeroIsNullMeddler(false))
	Register("json", JSONMeddler(false))
	Register("jsongzip", JSONMeddler(true))
	Register("gob", GobMeddler(false))
	Register("gobgzip", GobMeddler(true))
}

// IdentityMeddler is the default meddler, and it passes the original value through with
// no changes.
type IdentityMeddler bool

// PreRead is called before a Scan operation for fields that have the IdentityMeddler
func (elt IdentityMeddler) PreRead(fieldAddr interface{}) (scanTarget interface{}, err error) {
	_ = "STUB: not implemented"
	return nil,

		// PostRead is called after a Scan operation for fields that have the IdentityMeddler
		nil
}

func (elt IdentityMeddler) PostRead(fieldAddr, scanTarget interface{}) error {
	_ = "STUB: not implemented"

	// PreWrite is called before an Insert or Update operation for fields that have the IdentityMeddler
	return nil
}

func (elt IdentityMeddler) PreWrite(field interface{}) (saveValue interface{}, err error) {
	_ = "STUB: not implemented"

	// TimeMeddler provides useful operations on time.Time fields. It can convert the zero time
	// to and from a null column, and it can convert the time zone to UTC on save and to Local on load.
	return nil, nil
}

type TimeMeddler struct {
	ZeroIsNull bool
	Local      bool
}

// PreRead is called before a Scan operation for fields that have a TimeMeddler
func (elt TimeMeddler) PreRead(fieldAddr interface{}) (scanTarget interface{}, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// PostRead is called after a Scan operation for fields that have a TimeMeddler
func (elt TimeMeddler) PostRead(fieldAddr, scanTarget interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// PreWrite is called before an Insert or Update operation for fields that have a TimeMeddler
func (elt TimeMeddler) PreWrite(field interface{}) (saveValue interface{}, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ZeroIsNullMeddler converts zero value fields (integers both signed and unsigned, floats, complex numbers,
// and strings) to and from null database columns.
type ZeroIsNullMeddler bool

// PreRead is called before a Scan operation for fields that have the ZeroIsNullMeddler
func (elt ZeroIsNullMeddler) PreRead(fieldAddr interface{}) (scanTarget interface{}, err error) {
	_ = "STUB: not implemented"
	// create a pointer to this element
	// the database driver will set it to nil if the column value is null
	return nil, nil
}

// PostRead is called after a Scan operation for fields that have the ZeroIsNullMeddler
func (elt ZeroIsNullMeddler) PostRead(fieldAddr, scanTarget interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// null column, so set target to be zero value

// copy the value that scan found

// PreWrite is called before an Insert or Update operation for fields that have the ZeroIsNullMeddler
func (elt ZeroIsNullMeddler) PreWrite(field interface{}) (saveValue interface{}, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// JSONMeddler encodes or decodes the field value to or from JSON
type JSONMeddler bool

// PreRead is called before a Scan operation for fields that have the JSONMeddler
func (zip JSONMeddler) PreRead(fieldAddr interface{}) (scanTarget interface{}, err error) {
	_ = "STUB: not implemented"
	// give a pointer to a byte buffer to grab the raw data
	return nil, nil
}

// PostRead is called after a Scan operation for fields that have the JSONMeddler
func (zip JSONMeddler) PostRead(fieldAddr, scanTarget interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// un-gzip and decode json

// decode json

// PreWrite is called before an Insert or Update operation for fields that have the JSONMeddler
func (zip JSONMeddler) PreWrite(field interface{}) (saveValue interface{}, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// json encode and gzip

// json encode

// GobMeddler encodes or decodes the field value to or from gob
type GobMeddler bool

// PreRead is called before a Scan operation for fields that have the GobMeddler
func (zip GobMeddler) PreRead(fieldAddr interface{}) (scanTarget interface{}, err error) {
	_ = "STUB: not implemented"
	// give a pointer to a byte buffer to grab the raw data
	return nil, nil
}

// PostRead is called after a Scan operation for fields that have the GobMeddler
func (zip GobMeddler) PostRead(fieldAddr, scanTarget interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// un-gzip and decode gob

// decode gob

// PreWrite is called before an Insert or Update operation for fields that have the GobMeddler
func (zip GobMeddler) PreWrite(field interface{}) (saveValue interface{}, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// gob encode and gzip

// gob encode
