#ifndef GAMEKIT_COCOA_OBJC_H
#define GAMEKIT_COCOA_OBJC_H

// The Objective-C runtime for Go. Objective-C has no functions to call, only
// messages, and objc_msgSend must be called through a cast to the exact type
// of the receiving method; objc_shims.h has one such cast for each shape of
// message. This file has the rest: the runtime functions, the symbols of the
// frameworks, and blocks. Every object, class and selector crosses as a
// uintptr_t, which cgo cannot mistake for Go memory.

#import <Cocoa/Cocoa.h>
#import <CoreMedia/CoreMedia.h>
#include <Block.h>
#include <dlfcn.h>
#include <objc/message.h>
#include <objc/runtime.h>
#include <stdint.h>

// The runtime exports these without declaring them in a public header.
void *objc_autoreleasePoolPush(void);
void objc_autoreleasePoolPop(void *pool);

typedef uintptr_t gk_obj;
typedef uintptr_t gk_sel;

static inline gk_obj gk_get_class(const char *name) {
    return (gk_obj)objc_getClass(name);
}

static inline gk_sel gk_register_selector(const char *name) {
    return (gk_sel)(const void *)sel_registerName(name);
}

static inline gk_obj gk_object_class(gk_obj object) {
    return (gk_obj)object_getClass((id)object);
}

static inline void gk_set_object_class(gk_obj object, gk_obj class) {
    object_setClass((id)object, (Class)class);
}

// gk_send_o_catching sends a message that returns an object, and returns 0
// when the method raises an exception, which must not unwind through Go.
static inline gk_obj gk_send_o_catching(gk_obj object, gk_sel selector) {
    @try {
        return (gk_obj)((id(*)(id, SEL))objc_msgSend)((id)object, (SEL)selector);
    } @catch (NSException *exception) {
        (void)exception;
        return 0;
    }
}

static inline gk_obj gk_superclass(gk_obj class) {
    return (gk_obj)class_getSuperclass((Class)class);
}

static inline gk_obj gk_allocate_class(gk_obj superclass, const char *name) {
    return (gk_obj)objc_allocateClassPair((Class)superclass, name, 0);
}

static inline void gk_register_class(gk_obj class) {
    objc_registerClassPair((Class)class);
}

static inline int gk_add_method(gk_obj class, gk_sel selector, uintptr_t implementation, const char *types) {
    return class_addMethod((Class)class, (SEL)selector, (IMP)implementation, types);
}

static inline int gk_add_protocol(gk_obj class, const char *name) {
    Protocol *protocol = objc_getProtocol(name);
    return protocol ? class_addProtocol((Class)class, protocol) : 0;
}

static inline void *gk_autorelease_pool_push(void) {
    return objc_autoreleasePoolPush();
}

static inline void gk_autorelease_pool_pop(void *pool) {
    objc_autoreleasePoolPop(pool);
}

// gk_symbol_object returns the object that a constant of the loaded
// frameworks names, such as a constant string, or 0.
static inline gk_obj gk_symbol_object(const char *name) {
    gk_obj *symbol = dlsym(RTLD_DEFAULT, name);
    return symbol ? *symbol : 0;
}

// gk_symbol_double returns the value of a CGFloat constant of the loaded
// frameworks, such as NSFontWeightBold, or 0.
static inline double gk_symbol_double(const char *name) {
    CGFloat *symbol = dlsym(RTLD_DEFAULT, name);
    return symbol ? *symbol : 0;
}

// AppKit functions.

static inline void gk_accessibility_post_notification(gk_obj element, gk_obj name, gk_obj info) {
    if (info) {
        NSAccessibilityPostNotificationWithUserInfo((id)element, (NSAccessibilityNotificationName)name,
                                                    (NSDictionary *)info);
    } else {
        NSAccessibilityPostNotification((id)element, (NSAccessibilityNotificationName)name);
    }
}

// CoreGraphics functions. Images, color spaces and contexts cross as
// uintptr_t.

static inline size_t gk_cg_image_width(uintptr_t image) {
    return CGImageGetWidth((CGImageRef)image);
}

static inline size_t gk_cg_image_height(uintptr_t image) {
    return CGImageGetHeight((CGImageRef)image);
}

static inline uintptr_t gk_cg_color_space_create_with_name(uintptr_t name) {
    return (uintptr_t)CGColorSpaceCreateWithName((CFStringRef)name);
}

static inline void gk_cg_color_space_release(uintptr_t space) {
    CGColorSpaceRelease((CGColorSpaceRef)space);
}

static inline uintptr_t gk_cg_bitmap_context_create(size_t width, size_t height, size_t bitsPerComponent,
                                                    size_t bytesPerRow, uintptr_t space, uint32_t info) {
    return (uintptr_t)CGBitmapContextCreate(NULL, width, height, bitsPerComponent, bytesPerRow,
                                            (CGColorSpaceRef)space, info);
}

static inline void *gk_cg_bitmap_context_get_data(uintptr_t context) {
    return CGBitmapContextGetData((CGContextRef)context);
}

static inline void gk_cg_context_draw_image(uintptr_t context, CGRect rect, uintptr_t image) {
    CGContextDrawImage((CGContextRef)context, rect, (CGImageRef)image);
}

static inline void gk_cg_context_translate_ctm(uintptr_t context, double x, double y) {
    CGContextTranslateCTM((CGContextRef)context, x, y);
}

static inline void gk_cg_context_scale_ctm(uintptr_t context, double x, double y) {
    CGContextScaleCTM((CGContextRef)context, x, y);
}

static inline void gk_cg_context_release(uintptr_t context) {
    CGContextRelease((CGContextRef)context);
}

static inline uintptr_t gk_cg_color_space_copy_name(uintptr_t space) {
    return (uintptr_t)CGColorSpaceCopyName((CGColorSpaceRef)space);
}

static inline uint32_t gk_cg_main_display_id(void) {
    return CGMainDisplayID();
}

static inline int gk_cg_display_is_asleep(uint32_t display) {
    return CGDisplayIsAsleep(display);
}

static inline CGSize gk_cg_display_screen_size(uint32_t display) {
    return CGDisplayScreenSize(display);
}

static inline size_t gk_cg_display_pixels_wide(uint32_t display) {
    return CGDisplayPixelsWide(display);
}

static inline uintptr_t gk_cg_display_copy_display_mode(uint32_t display) {
    return (uintptr_t)CGDisplayCopyDisplayMode(display);
}

static inline double gk_cg_display_mode_get_refresh_rate(uintptr_t mode) {
    return CGDisplayModeGetRefreshRate((CGDisplayModeRef)mode);
}

static inline void gk_cg_display_mode_release(uintptr_t mode) {
    CGDisplayModeRelease((CGDisplayModeRef)mode);
}

static inline gk_obj gk_cg_session_copy_current_dictionary(void) {
    return (gk_obj)CGSessionCopyCurrentDictionary();
}

static inline uintptr_t gk_cg_event_create(void) {
    return (uintptr_t)CGEventCreate(NULL);
}

static inline CGPoint gk_cg_event_get_location(uintptr_t event) {
    return CGEventGetLocation((CGEventRef)event);
}

static inline void gk_cg_warp_mouse_cursor_position(CGPoint point) {
    CGWarpMouseCursorPosition(point);
}

static inline void gk_cg_associate_mouse_and_mouse_cursor_position(int connected) {
    CGAssociateMouseAndMouseCursorPosition(connected);
}

static inline void gk_cf_release(uintptr_t object) {
    CFRelease((CFTypeRef)object);
}

// A block calls Go with the handle of a Go function and its first three
// arguments, which are objects or integers. A block that takes fewer
// arguments leaves the others unset.
extern void gkCocoaBlockCall(uintptr_t handle, uintptr_t a, uintptr_t b, uintptr_t c);

// gk_new_block returns a block on the heap, which the caller releases.
static inline gk_obj gk_new_block(uintptr_t handle) {
    void (^block)(uintptr_t, uintptr_t, uintptr_t) = ^(uintptr_t a, uintptr_t b, uintptr_t c) {
      gkCocoaBlockCall(handle, a, b, c);
    };
    return (gk_obj)Block_copy(block);
}

// gk_invoke_block calls a block that takes one object or integer, or none,
// such as a completion handler that AppKit passes to Go.
static inline void gk_invoke_block(gk_obj block, uintptr_t a) {
    ((void (^)(uintptr_t))block)(a);
}

// gk_dispatch_main runs a block on the main queue, after the current event.
static inline void gk_dispatch_main(gk_obj block) {
    dispatch_async(dispatch_get_main_queue(), (dispatch_block_t)block);
}

// gk_dispatch_after runs a block on the main queue after a delay in
// nanoseconds.
static inline void gk_dispatch_after(int64_t delay, gk_obj block) {
    dispatch_after(dispatch_time(DISPATCH_TIME_NOW, delay), dispatch_get_main_queue(), (dispatch_block_t)block);
}

static inline void gk_release_block(gk_obj block) {
    Block_release((void *)block);
}

#endif
