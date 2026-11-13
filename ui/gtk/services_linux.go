//go:build linux && cgo

package gtk

import "unsafe"

// OpenURL opens a URL with the default program. GTK has no way to open it
// behind the application, so background is not used.
func (platform) OpenURL(url string, background bool) bool {
	if url == "" {
		return false
	}
	var err *gError
	opened := gAppInfoLaunchDefaultForURI(stringPointer(url), nil, &err) != 0
	if err != nil {
		err.free()
	}
	return opened
}

// fileURI returns an owned native string. GFile handles filename encoding and
// URI escaping, including filenames that are not valid UTF-8.
func fileURI(path string) *cChar {
	file := newGFileForPath(path)
	defer objectUnref(file)
	return gFileGetURI(file)
}

// RevealFile shows path in the file manager. When selectFile is false, it
// opens the folder of a file.
func (platform) RevealFile(path string, selectFile bool) bool {
	file := newGFileForPath(path)
	defer objectUnref(file)
	target := file
	if !selectFile && file.queryFileType(gFileQueryInfoNone, nil) != gFileTypeDirectory {
		if parent := file.parent(); parent != nil {
			target = parent
			defer objectUnref(parent)
		}
	}
	uri := gFileGetURI(target)
	defer gFree(unsafe.Pointer(uri))
	var err *gError
	bus := gBusGetSync(gBusTypeSession, nil, &err)
	if bus != nil {
		defer objectUnref(bus)
		method := "ShowFolders"
		if selectFile {
			method = "ShowItems"
		}
		// FileManager1 takes (as, s): a list of URIs and a startup ID. These
		// constructors copy their inputs and adopt floating child variants.
		uriValue := gVariantNewString(uri)
		uris := newGVariantArray(nil, &uriValue, 1)
		arguments := []*gVariant{uris, newGVariantString("")}
		parameters := newGVariantTuple(unsafe.SliceData(arguments), len(arguments))
		reply := bus.callSync("org.freedesktop.FileManager1", "/org/freedesktop/FileManager1",
			"org.freedesktop.FileManager1", method, parameters, nil,
			gDBusCallFlagsNone, 5000, nil, &err)
		if reply != nil {
			reply.unref()
			return true
		}
	}
	if err != nil {
		err.free()
	}
	return platform{}.OpenURL(goString(uri), false)
}

// AddRecentDocument adds path to the recently-used file of the user.
func (platform) AddRecentDocument(path string) {
	uri := fileURI(path)
	defer gFree(unsafe.Pointer(uri))
	gtkRecentManagerAddItem(gtkRecentManagerGetDefault(), uri)
}

// RemoveRecentDocument removes path from the recently-used file of the user.
func (platform) RemoveRecentDocument(path string) {
	uri := fileURI(path)
	defer gFree(unsafe.Pointer(uri))
	gtkRecentManagerRemoveItem(gtkRecentManagerGetDefault(), uri, nil)
}

// ReadRecentDocuments returns the paths that the application added to the
// recently-used file of the user.
func (platform) ReadRecentDocuments() []string {
	items := gtkRecentManagerGetDefault().items()
	defer gListFree(items)
	application := gGetApplicationName()
	var paths []string
	for item := items; item != nil; item = item.next {
		info := (*gtkRecentInfo)(item.data)
		if application != nil && gtkRecentInfoHasApplication(info, application) != 0 {
			file := gFileNewForURI(gtkRecentInfoGetURI(info))
			if path := gFileGetPath(file); path != nil {
				paths = append(paths, takeString(path))
			}
			objectUnref(file)
		}
		info.unref()
	}
	return paths
}

// ClearRecentDocuments removes the paths of the application from the
// recently-used file of the user.
func (platform) ClearRecentDocuments() {
	manager := gtkRecentManagerGetDefault()
	items := manager.items()
	defer gListFree(items)
	application := gGetApplicationName()
	for item := items; item != nil; item = item.next {
		info := (*gtkRecentInfo)(item.data)
		if application != nil && gtkRecentInfoHasApplication(info, application) != 0 {
			gtkRecentManagerRemoveItem(manager, gtkRecentInfoGetURI(info), nil)
		}
		info.unref()
	}
}

func (platform) DefaultApplication(extension string) string {
	filename := "file"
	if extension[0] != '.' {
		filename += "."
	}
	filename += extension
	contentType := gContentTypeGuess(stringPointer(filename), nil, 0, nil)
	if contentType == nil {
		return ""
	}
	defer gFree(unsafe.Pointer(contentType))
	info := gAppInfoGetDefaultForType(contentType, 0)
	if info == nil {
		return ""
	}
	defer objectUnref(info)
	return info.displayName()
}
