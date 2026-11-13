//go:build darwin && cgo

package cocoa

import (
	"unsafe"
)

// The types below are the Foundation classes that the package uses. Each one
// holds its object and embeds its superclass, so it has the methods of the
// superclass. A method sends the message of the same name.

// nsObject is NSObject.
type nsObject struct {
	id id
}

// isNil reports whether the object is nil.
func (o nsObject) isNil() bool {
	return o.id == 0
}

func (o nsObject) retain() {
	sendO(o.id, selector("retain"))
}

func (o nsObject) release() {
	sendV(o.id, selector("release"))
}

func (o nsObject) autorelease() {
	sendO(o.id, selector("autorelease"))
}

func (o nsObject) isKindOfClass(class id) bool {
	return sendBO(o.id, selector("isKindOfClass:"), uintptr(class))
}

func (o nsObject) respondsToSelector(selector sel) bool {
	return sendBO(o.id, selectorRespondsToSelector, uintptr(selector))
}

func (o nsObject) isEqual(other nsObject) bool {
	return sendBO(o.id, selector("isEqual:"), uintptr(other.id))
}

var selectorRespondsToSelector = selector("respondsToSelector:")

// newObject sends alloc and init to a class. The caller owns the object.
func newObject(class id) id {
	return id(sendO(id(sendO(class, selector("alloc"))), selector("init")))
}

// ---- Strings ----

// nsString is NSString.
type nsString struct {
	nsObject
}

// newString returns an autoreleased string with the text.
func newString(text string) nsString {
	const nsUTF8StringEncoding = 4
	object := id(sendO(classNamed("NSString"), selector("alloc")))
	object = id(sendOUOO(object, selector("initWithBytes:length:encoding:"), unsafe.Pointer(unsafe.StringData(text)),
		uintptr(len(text)), nsUTF8StringEncoding))
	sendO(object, selector("autorelease"))
	return nsString{nsObject{object}}
}

// goString returns the text of the string. A nil string is empty.
func (s nsString) goString() string {
	if s.id == 0 {
		return ""
	}
	return goStringOf(sendU(s.id, selector("UTF8String")))
}

func (s nsString) length() int {
	return int(sendO(s.id, selector("length")))
}

func (s nsString) hasPrefix(prefix string) bool {
	return sendBO(s.id, selector("hasPrefix:"), uintptr(newString(prefix).id))
}

func (s nsString) isEqualToString(other nsString) bool {
	return sendBO(s.id, selector("isEqualToString:"), uintptr(other.id))
}

// constantString returns the string constant of a framework, such as
// NSPasteboardTypeString.
func constantString(name string) nsString {
	return nsString{nsObject{symbolObject(name)}}
}

// ---- Collections ----

// nsArray is NSArray.
type nsArray struct {
	nsObject
}

// newArray returns an autoreleased array with the objects.
func newArray(objects ...id) nsArray {
	if len(objects) == 0 {
		return nsArray{nsObject{id(sendO(classNamed("NSArray"), selector("array")))}}
	}
	array := id(sendOUO(classNamed("NSArray"), selector("arrayWithObjects:count:"), unsafe.Pointer(&objects[0]),
		uintptr(len(objects))))
	return nsArray{nsObject{array}}
}

// newStringArray returns an autoreleased array of strings.
func newStringArray(texts []string) nsArray {
	objects := make([]id, len(texts))
	for i, text := range texts {
		objects[i] = newString(text).id
	}
	return newArray(objects...)
}

func (a nsArray) count() int {
	if a.id == 0 {
		return 0
	}
	return int(sendO(a.id, selector("count")))
}

func (a nsArray) objectAtIndex(index int) id {
	return id(sendOO(a.id, selector("objectAtIndex:"), uintptr(index)))
}

func (a nsArray) firstObject() id {
	return id(sendO(a.id, selector("firstObject")))
}

func (a nsArray) containsObject(object id) bool {
	return sendBO(a.id, selector("containsObject:"), uintptr(object))
}

// objects returns the objects of the array.
func (a nsArray) objects() []id {
	count := a.count()
	objects := make([]id, count)
	for i := range count {
		objects[i] = a.objectAtIndex(i)
	}
	return objects
}

// strings returns the strings of an array of strings.
func (a nsArray) strings() []string {
	count := a.count()
	texts := make([]string, count)
	for i := range count {
		texts[i] = nsString{nsObject{a.objectAtIndex(i)}}.goString()
	}
	return texts
}

// nsDictionary is NSDictionary.
type nsDictionary struct {
	nsObject
}

// newDictionary returns an autoreleased dictionary with the keys and the
// values at the same indexes.
func newDictionary(keys, values []id) nsDictionary {
	if len(keys) == 0 {
		return nsDictionary{nsObject{id(sendO(classNamed("NSDictionary"), selector("dictionary")))}}
	}
	dictionary := id(sendOUUO(classNamed("NSDictionary"), selector("dictionaryWithObjects:forKeys:count:"),
		unsafe.Pointer(&values[0]), unsafe.Pointer(&keys[0]), uintptr(len(keys))))
	return nsDictionary{nsObject{dictionary}}
}

func (d nsDictionary) objectForKey(key id) id {
	return id(sendOO(d.id, selector("objectForKey:"), uintptr(key)))
}

// nsNumber is NSNumber.
type nsNumber struct {
	nsObject
}

func numberWithBool(value bool) nsNumber {
	return nsNumber{nsObject{id(sendOO(classNamed("NSNumber"), selector("numberWithBool:"), boolArgument(value)))}}
}

func numberWithInteger(value int) nsNumber {
	return nsNumber{nsObject{id(sendOO(classNamed("NSNumber"), selector("numberWithInteger:"), uintptr(value)))}}
}

func numberWithDouble(value float64) nsNumber {
	return nsNumber{nsObject{id(sendOD(classNamed("NSNumber"), selector("numberWithDouble:"), value))}}
}

func (n nsNumber) integerValue() int {
	return int(sendO(n.id, selector("integerValue")))
}

func (n nsNumber) boolValue() bool {
	return sendB(n.id, selector("boolValue"))
}

// boolArgument returns a BOOL argument of a message.
func boolArgument(value bool) uintptr {
	if value {
		return 1
	}
	return 0
}

// ---- Data and URLs ----

// nsData is NSData.
type nsData struct {
	nsObject
}

// newData returns autoreleased data with a copy of the bytes.
func newData(bytes []byte) nsData {
	if len(bytes) == 0 {
		return nsData{nsObject{id(sendO(classNamed("NSData"), selector("data")))}}
	}
	return nsData{nsObject{id(sendOUO(classNamed("NSData"), selector("dataWithBytes:length:"),
		unsafe.Pointer(&bytes[0]), uintptr(len(bytes))))}}
}

// goBytes returns a copy of the bytes of the data.
func (d nsData) goBytes() []byte {
	if d.id == 0 {
		return nil
	}
	return goBytesOf(sendU(d.id, selector("bytes")), int(sendO(d.id, selector("length"))))
}

// nsURL is NSURL.
type nsURL struct {
	nsObject
}

func fileURLWithPath(path string) nsURL {
	return nsURL{nsObject{id(sendOO(classNamed("NSURL"), selector("fileURLWithPath:"), uintptr(newString(path).id)))}}
}

func urlWithString(text string) nsURL {
	return nsURL{nsObject{id(sendOO(classNamed("NSURL"), selector("URLWithString:"), uintptr(newString(text).id)))}}
}

func (u nsURL) path() string {
	return nsString{nsObject{id(sendO(u.id, selector("path")))}}.goString()
}

func (u nsURL) absoluteString() nsString {
	return nsString{nsObject{id(sendO(u.id, selector("absoluteString")))}}
}

func (u nsURL) urlByDeletingLastPathComponent() nsURL {
	return nsURL{nsObject{id(sendO(u.id, selector("URLByDeletingLastPathComponent")))}}
}

func (u nsURL) urlByStandardizingPath() nsURL {
	return nsURL{nsObject{id(sendO(u.id, selector("URLByStandardizingPath")))}}
}
