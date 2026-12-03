//go:build darwin && cgo

package cocoa

import (
	"unsafe"

	"github.com/bluescreen10/gamekit/internal/objc"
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
	objc.SendO(o.id, selRetain)
}

func (o nsObject) release() {
	objc.SendV(o.id, selRelease)
}

func (o nsObject) autorelease() {
	objc.SendO(o.id, selAutorelease)
}

func (o nsObject) isKindOfClass(class id) bool {
	return objc.SendBO(o.id, selIsKindOfClass, uintptr(class))
}

func (o nsObject) respondsToSelector(selector sel) bool {
	return objc.SendBO(o.id, selectorRespondsToSelector, uintptr(selector))
}

func (o nsObject) isEqual(other nsObject) bool {
	return objc.SendBO(o.id, selIsEqual, uintptr(other.id))
}

var selectorRespondsToSelector = selRespondsToSelector

// newObject sends alloc and init to a class. The caller owns the object.
func newObject(class id) id {
	return id(objc.SendO(id(objc.SendO(class, selAlloc)), selInit))
}

// ---- Strings ----

// nsString is NSString.
type nsString struct {
	nsObject
}

// newString returns an autoreleased string with the text.
func newString(text string) nsString {
	const nsUTF8StringEncoding = 4
	object := id(objc.SendO(classNSString, selAlloc))
	object = id(objc.SendOUOO(object, selInitWithBytesLengthEncoding, unsafe.Pointer(unsafe.StringData(text)),
		uintptr(len(text)), nsUTF8StringEncoding))
	objc.SendO(object, selAutorelease)
	return nsString{nsObject{object}}
}

// goString returns the text of the string. A nil string is empty.
func (s nsString) goString() string {
	if s.id == 0 {
		return ""
	}
	return objc.GoString(objc.SendU(s.id, selUTF8String))
}

func (s nsString) length() int {
	return int(objc.SendO(s.id, selLength))
}

func (s nsString) hasPrefix(prefix string) bool {
	return objc.SendBO(s.id, selHasPrefix, uintptr(newString(prefix).id))
}

func (s nsString) isEqualToString(other nsString) bool {
	return objc.SendBO(s.id, selIsEqualToString, uintptr(other.id))
}

// constantString returns the string constant of a framework, such as
// NSPasteboardTypeString.
func constantString(name string) nsString {
	return nsString{nsObject{objc.SymbolObject(name)}}
}

// ---- Collections ----

// nsArray is NSArray.
type nsArray struct {
	nsObject
}

// newArray returns an autoreleased array with the objects.
func newArray(objects ...id) nsArray {
	if len(objects) == 0 {
		return nsArray{nsObject{id(objc.SendO(classNSArray, selArray))}}
	}
	array := id(objc.SendOUO(classNSArray, selArrayWithObjectsCount, unsafe.Pointer(&objects[0]),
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
	return int(objc.SendO(a.id, selCount))
}

func (a nsArray) objectAtIndex(index int) id {
	return id(objc.SendOO(a.id, selObjectAtIndex, uintptr(index)))
}

func (a nsArray) firstObject() id {
	return id(objc.SendO(a.id, selFirstObject))
}

func (a nsArray) containsObject(object id) bool {
	return objc.SendBO(a.id, selContainsObject, uintptr(object))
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

// nsDictionary is NSDictionary.
type nsDictionary struct {
	nsObject
}

// newDictionary returns an autoreleased dictionary with the keys and the
// values at the same indexes.
func newDictionary(keys, values []id) nsDictionary {
	if len(keys) == 0 {
		return nsDictionary{nsObject{id(objc.SendO(classNSDictionary, selDictionary))}}
	}
	dictionary := id(objc.SendOUUO(classNSDictionary, selDictionaryWithObjectsForKeysCount,
		unsafe.Pointer(&values[0]), unsafe.Pointer(&keys[0]), uintptr(len(keys))))
	return nsDictionary{nsObject{dictionary}}
}

func (d nsDictionary) objectForKey(key id) id {
	return id(objc.SendOO(d.id, selObjectForKey, uintptr(key)))
}

// nsNumber is NSNumber.
type nsNumber struct {
	nsObject
}

func numberWithBool(value bool) nsNumber {
	return nsNumber{nsObject{id(objc.SendOO(classNSNumber, selNumberWithBool, boolArgument(value)))}}
}

func numberWithInteger(value int) nsNumber {
	return nsNumber{nsObject{id(objc.SendOO(classNSNumber, selNumberWithInteger, uintptr(value)))}}
}

func numberWithDouble(value float64) nsNumber {
	return nsNumber{nsObject{id(objc.SendOD(classNSNumber, selNumberWithDouble, value))}}
}

func (n nsNumber) boolValue() bool {
	return objc.SendB(n.id, selBoolValue)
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
		return nsData{nsObject{id(objc.SendO(classNSData, selData))}}
	}
	return nsData{nsObject{id(objc.SendOUO(classNSData, selDataWithBytesLength,
		unsafe.Pointer(&bytes[0]), uintptr(len(bytes))))}}
}

// goBytes returns a copy of the bytes of the data.
func (d nsData) goBytes() []byte {
	if d.id == 0 {
		return nil
	}
	return objc.GoBytes(objc.SendU(d.id, selBytes), int(objc.SendO(d.id, selLength)))
}

// nsURL is NSURL.
type nsURL struct {
	nsObject
}

func fileURLWithPath(path string) nsURL {
	return nsURL{nsObject{id(objc.SendOO(classNSURL, selFileURLWithPath, uintptr(newString(path).id)))}}
}

func urlWithString(text string) nsURL {
	return nsURL{nsObject{id(objc.SendOO(classNSURL, selURLWithString, uintptr(newString(text).id)))}}
}

func (u nsURL) path() string {
	return nsString{nsObject{id(objc.SendO(u.id, selPath))}}.goString()
}

func (u nsURL) absoluteString() nsString {
	return nsString{nsObject{id(objc.SendO(u.id, selAbsoluteString))}}
}

func (u nsURL) urlByDeletingLastPathComponent() nsURL {
	return nsURL{nsObject{id(objc.SendO(u.id, selURLByDeletingLastPathComponent))}}
}

func (u nsURL) urlByStandardizingPath() nsURL {
	return nsURL{nsObject{id(objc.SendO(u.id, selURLByStandardizingPath))}}
}
