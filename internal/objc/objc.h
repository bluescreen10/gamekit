#ifndef GAMEKIT_OBJC_H
#define GAMEKIT_OBJC_H

// The Objective-C runtime for Go. Objective-C has no functions to call, only
// messages, and objc_msgSend must be called through a cast to the exact type
// of the receiving method; objc_shims.h has one such cast for each shape of
// message, and one for each shape of C function that Go calls through a
// pointer. This file has the rest: the runtime functions, the symbols of the
// frameworks, and blocks. Every object, class, selector and function pointer
// crosses as a uintptr_t, which cgo cannot mistake for Go memory.

#import <Foundation/Foundation.h>
#import <CoreMedia/CMTime.h>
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

// The structures of Metal, with the layouts of MTLSize, MTLOrigin,
// MTLScissorRect, MTLClearColor and MTLViewport. A call needs only the
// layout, so the binding does not include the headers of Metal.
typedef struct {
    uintptr_t width, height, depth;
} gk_mtl_size;

typedef struct {
    uintptr_t x, y, z;
} gk_mtl_origin;

typedef struct {
    uintptr_t x, y, width, height;
} gk_mtl_scissor_rect;

typedef struct {
    double red, green, blue, alpha;
} gk_mtl_clear_color;

typedef struct {
    double originX, originY, width, height, znear, zfar;
} gk_mtl_viewport;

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

// gk_send_b_do_catching sends a message that takes a double and an object
// and returns a BOOL, and returns NO when the method raises an exception.
static inline int gk_send_b_do_catching(gk_obj object, gk_sel selector, double a, gk_obj b) {
    @try {
        return ((BOOL(*)(id, SEL, double, id))objc_msgSend)((id)object, (SEL)selector, a, (id)b);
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

// The result of a push is a token, not always an address: for an empty pool it
// can be 0x1. It crosses as a uintptr_t, because Go stops the program if it
// finds an invalid pointer on a stack that it moves.
static inline uintptr_t gk_autorelease_pool_push(void) {
    return (uintptr_t)objc_autoreleasePoolPush();
}

static inline void gk_autorelease_pool_pop(uintptr_t pool) {
    objc_autoreleasePoolPop((void *)pool);
}

// gk_symbol returns the address of a symbol of the loaded libraries, such as
// a C function, or 0.
static inline uintptr_t gk_symbol(const char *name) {
    return (uintptr_t)dlsym(RTLD_DEFAULT, name);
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

// A block calls Go with the handle of a Go function and its first three
// arguments, which are objects or integers. A block that takes fewer
// arguments leaves the others unset.
extern void gkObjCBlockCall(uintptr_t handle, uintptr_t a, uintptr_t b, uintptr_t c);

// gk_new_block returns a block on the heap, which the caller releases.
static inline gk_obj gk_new_block(uintptr_t handle) {
    void (^block)(uintptr_t, uintptr_t, uintptr_t) = ^(uintptr_t a, uintptr_t b, uintptr_t c) {
      gkObjCBlockCall(handle, a, b, c);
    };
    return (gk_obj)Block_copy(block);
}

// gk_invoke_block calls a block that takes one object or integer, or none,
// such as a completion handler that a framework passes to Go.
static inline void gk_invoke_block(gk_obj block, uintptr_t a) {
    ((void (^)(uintptr_t))block)(a);
}

static inline void gk_release_block(gk_obj block) {
    Block_release((void *)block);
}

#endif
