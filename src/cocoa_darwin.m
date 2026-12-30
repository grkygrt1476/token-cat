#import <Cocoa/Cocoa.h>
#import <CoreText/CoreText.h>
#import <QuartzCore/QuartzCore.h>
#import <IOKit/IOKitLib.h>
#include <mach/mach.h>
#include <sys/sysctl.h>
#include "cocoa_darwin.h"
#include "_cgo_export.h"

// The thin layer between the program and the Mac: windows that only show a picture, the item in the menu bar, menus, questions, letters
// and the computer's own readings. What is shown and what a press means is decided in Go.

static const double S = 2; // steps in a point

static double tall(void) { return NSScreen.screens.firstObject.frame.size.height; }
static tcBox boxOf(NSRect f) {
	return (tcBox){(int)lround(f.origin.x * S), (int)lround((tall() - NSMaxY(f)) * S), (int)lround(NSMaxX(f) * S), (int)lround((tall() - f.origin.y) * S)};
}
static NSString *str(const char *s) { return [NSString stringWithUTF8String:s ? s : ""] ?: @""; }

/* ---------- windows ---------- */

@interface TCView : NSView
@end
@implementation TCView
- (BOOL)isFlipped { return YES; }
- (BOOL)acceptsFirstMouse:(NSEvent *)e { return YES; }
- (BOOL)acceptsFirstResponder { return YES; }
- (void)updateTrackingAreas {
	[super updateTrackingAreas];
	for (NSTrackingArea *a in self.trackingAreas.copy) [self removeTrackingArea:a];
	[self addTrackingArea:[[NSTrackingArea alloc] initWithRect:NSZeroRect options:NSTrackingMouseMoved | NSTrackingMouseEnteredAndExited | NSTrackingActiveAlways | NSTrackingInVisibleRect owner:self userInfo:nil]];
}
- (void)tell:(int)what with:(NSEvent *)e {
	NSPoint p = [self convertPoint:e.locationInWindow fromView:nil];
	goMouse((uintptr_t)(__bridge void *)self.window, what, p.x * S, p.y * S);
}
- (void)mouseDown:(NSEvent *)e { [self tell:0 with:e]; }
- (void)mouseMoved:(NSEvent *)e { [self tell:1 with:e]; }
- (void)mouseDragged:(NSEvent *)e { [self tell:1 with:e]; }
- (void)mouseUp:(NSEvent *)e { [self tell:2 with:e]; }
- (void)rightMouseDown:(NSEvent *)e { [self tell:3 with:e]; }
- (void)mouseExited:(NSEvent *)e { [self tell:4 with:e]; }
- (void)keyDown:(NSEvent *)e { if (e.keyCode == 53) goMouse((uintptr_t)(__bridge void *)self.window, 5, 0, 0); }
@end

@interface TCPanel : NSPanel
@property BOOL keys;
@end
@implementation TCPanel
- (BOOL)canBecomeKeyWindow { return self.keys; }
- (BOOL)canBecomeMainWindow { return NO; }
- (NSRect)constrainFrameRect:(NSRect)f toScreen:(NSScreen *)s { return f; }
@end

static NSMutableArray *windows;
static NSStatusItem *item;
static TCPanel *win(uintptr_t h) {
	for (TCPanel *p in windows) if ((uintptr_t)(__bridge void *)p == h) return p;
	return nil;
}

@interface TCApp : NSObject <NSApplicationDelegate, NSWindowDelegate>
@end
@implementation TCApp
- (void)applicationDidFinishLaunching:(NSNotification *)n {
	item = [NSStatusBar.systemStatusBar statusItemWithLength:NSVariableStatusItemLength];
	item.button.target = self;
	item.button.action = @selector(tray:);
	item.button.imagePosition = NSImageOnly;
	[item.button sendActionOn:NSEventMaskLeftMouseDown | NSEventMaskRightMouseDown];
	goReady();
}
- (BOOL)applicationShouldHandleReopen:(NSApplication *)a hasVisibleWindows:(BOOL)v { goWake(0, 0); return NO; }
- (void)tray:(id)sender {
	NSEvent *e = NSApp.currentEvent;
	NSPoint p = [item.button convertPoint:e.locationInWindow fromView:nil];
	double left = (item.button.bounds.size.width - item.button.image.size.width) / 2;
	BOOL right = e.type == NSEventTypeRightMouseDown || (e.modifierFlags & NSEventModifierFlagControl);
	goTray(right ? 1 : 0, (p.x - left) * S);
}
- (void)windowDidResignKey:(NSNotification *)n { goMouse((uintptr_t)(__bridge void *)n.object, 6, 0, 0); }
- (void)picked:(NSMenuItem *)i { extern int tcPicked; tcPicked = (int)i.tag; }
- (void)tick:(NSTimer *)t { goTick([t.userInfo intValue]); }
@end

static TCApp *app;
static NSTimer *timers[16];

void tcRun(void) {
	@autoreleasepool {
		windows = [NSMutableArray array];
		app = [TCApp new];
		[NSApplication sharedApplication];
		NSApp.activationPolicy = NSApplicationActivationPolicyAccessory;
		NSApp.delegate = app;
		[NSApp run];
	}
}
void tcQuit(void) { [NSApp terminate:nil]; }
void tcPost(int msg, int arg) { dispatch_async(dispatch_get_main_queue(), ^{ goWake(msg, arg); }); }
void tcTimer(int id, int ms) {
	[timers[id] invalidate];
	timers[id] = nil;
	if (ms <= 0) return;
	NSTimer *t = [NSTimer timerWithTimeInterval:ms / 1000.0 target:app selector:@selector(tick:) userInfo:@(id) repeats:YES];
	t.tolerance = ms / 10000.0;
	[NSRunLoop.mainRunLoop addTimer:t forMode:NSRunLoopCommonModes];
	timers[id] = t;
}

uintptr_t tcWindow(int kind) { // 0 a message, 1 the open card, 2 the window that stays
	TCPanel *p = [[TCPanel alloc] initWithContentRect:NSMakeRect(0, 0, 10, 10) styleMask:NSWindowStyleMaskBorderless | NSWindowStyleMaskNonactivatingPanel backing:NSBackingStoreBuffered defer:NO];
	p.keys = kind == 1;
	p.opaque = NO;
	p.backgroundColor = NSColor.clearColor;
	p.hasShadow = NO;
	p.hidesOnDeactivate = NO;
	p.releasedWhenClosed = NO;
	p.acceptsMouseMovedEvents = YES;
	p.level = kind == 2 ? NSFloatingWindowLevel : NSPopUpMenuWindowLevel;
	p.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces | (kind == 2 ? NSWindowCollectionBehaviorStationary : NSWindowCollectionBehaviorFullScreenAuxiliary);
	p.contentView = [TCView new];
	p.contentView.wantsLayer = YES;
	p.contentView.layer.contentsGravity = kCAGravityResize;
	if (kind == 1) p.delegate = app;
	[windows addObject:p];
	return (uintptr_t)(__bridge void *)p;
}

static CGImageRef picture(const void *bgra, int w, int h) {
	CFDataRef d = CFDataCreate(NULL, bgra, (CFIndex)w * h * 4);
	CGDataProviderRef from = CGDataProviderCreateWithCFData(d);
	CGColorSpaceRef space = CGColorSpaceCreateWithName(kCGColorSpaceSRGB);
	CGImageRef i = CGImageCreate(w, h, 8, 32, (size_t)w * 4, space, (CGBitmapInfo)kCGImageAlphaPremultipliedFirst | kCGBitmapByteOrder32Little, from, NULL, YES, kCGRenderingIntentDefault);
	CGColorSpaceRelease(space);
	CGDataProviderRelease(from);
	CFRelease(d);
	return i;
}

void tcShow(uintptr_t h, const void *bgra, int w, int high, int x, int y) {
	TCPanel *p = win(h);
	if (!p) return;
	CGImageRef i = picture(bgra, w, high);
	[CATransaction begin];
	CATransaction.disableActions = YES;
	NSRect f = NSMakeRect(x / S, tall() - (y + high) / S, w / S, high / S);
	if (!NSEqualRects(f, p.frame)) [p setFrame:f display:NO];
	p.contentView.layer.contentsScale = S;
	p.contentView.layer.contents = (__bridge id)i;
	[CATransaction commit];
	CGImageRelease(i);
}
void tcHide(uintptr_t h) { [win(h) orderOut:nil]; }
void tcReveal(uintptr_t h) { TCPanel *p = win(h); if (p && !p.visible) [p orderFrontRegardless]; }
void tcFront(uintptr_t h) { [win(h) makeKeyAndOrderFront:nil]; }
void tcMove(uintptr_t h, int x, int y) { [win(h) setFrameTopLeftPoint:NSMakePoint(x / S, tall() - y / S)]; }
tcBox tcFrame(uintptr_t h) {
	TCPanel *p = win(h);
	if (p) return boxOf(p.frame);
	NSRect f = item.button.window.frame; // the menu bar's item: only the picture's part of it
	double w = item.button.image.size.width, high = item.button.image.size.height;
	return boxOf(NSMakeRect(NSMidX(f) - w / 2, NSMidY(f) - high / 2, w, high));
}
void tcScreenOf(uintptr_t h, int byPoint, int x, int y, tcBox *all, tcBox *work) {
	NSScreen *s = nil;
	if (byPoint) {
		NSPoint p = NSMakePoint(x / S, tall() - y / S);
		for (NSScreen *q in NSScreen.screens) if (NSPointInRect(p, NSInsetRect(q.frame, -1, -1))) { s = q; break; }
	} else {
		s = h > 1 ? win(h).screen : item.button.window.screen;
	}
	if (!s) s = NSScreen.screens.firstObject;
	*all = boxOf(s.frame);
	*work = boxOf(s.visibleFrame);
}
void tcCursor(int *x, int *y) {
	NSPoint p = NSEvent.mouseLocation;
	*x = (int)lround(p.x * S);
	*y = (int)lround((tall() - p.y) * S);
}
void tcSizeCursor(int on) { [(on ? NSCursor.resizeLeftRightCursor : NSCursor.arrowCursor) set]; }

/* ---------- the menu bar ---------- */

void tcStatus(const void *bgra, int w, int h, const char *tip) {
	CGImageRef i = picture(bgra, w, h);
	item.button.image = [[NSImage alloc] initWithCGImage:i size:NSMakeSize(w / S, h / S)];
	NSString *t = str(tip);
	if (![item.button.toolTip isEqualToString:t]) item.button.toolTip = t;
	CGImageRelease(i);
}
int tcDark(int bar) {
	NSAppearance *a = bar ? item.button.effectiveAppearance : NSApp.effectiveAppearance;
	return [[a bestMatchFromAppearancesWithNames:@[NSAppearanceNameAqua, NSAppearanceNameDarkAqua]] isEqualToString:NSAppearanceNameDarkAqua];
}

/* ---------- menus ---------- */

int tcPicked;
static NSMutableArray *menus;
static NSMenu *menu(uintptr_t h) { return (__bridge NSMenu *)(void *)h; }
uintptr_t tcMenu(void) {
	if (!menus) menus = [NSMutableArray array];
	NSMenu *m = [NSMenu new];
	m.autoenablesItems = NO;
	[menus addObject:m];
	return (uintptr_t)(__bridge void *)m;
}
void tcMenuItem(uintptr_t h, int id, const char *text, int on) {
	NSMenuItem *i = [[NSMenuItem alloc] initWithTitle:str(text) action:@selector(picked:) keyEquivalent:@""];
	i.target = app;
	i.tag = id;
	i.state = on ? NSControlStateValueOn : NSControlStateValueOff;
	[menu(h) addItem:i];
}
void tcMenuLine(uintptr_t h) { [menu(h) addItem:NSMenuItem.separatorItem]; }
uintptr_t tcMenuUnder(uintptr_t h, const char *text) {
	uintptr_t n = tcMenu();
	NSMenuItem *i = [[NSMenuItem alloc] initWithTitle:str(text) action:nil keyEquivalent:@""];
	i.submenu = menu(n);
	[menu(h) addItem:i];
	return n;
}
int tcMenuPick(uintptr_t h) {
	NSMenu *m = menu(h);
	tcPicked = 0;
	[m popUpMenuPositioningItem:nil atLocation:NSEvent.mouseLocation inView:nil];
	[menus removeAllObjects];
	return tcPicked;
}

void tcMenuEnd(void) { [(NSMenu *)menus.firstObject cancelTrackingWithoutAnimation]; }

/* ---------- questions and the clipboard ---------- */

int tcAsk(const char *title, const char *text, const char *yes, const char *no) {
	NSAlert *a = [NSAlert new];
	a.messageText = str(title);
	a.informativeText = str(text);
	[a addButtonWithTitle:str(yes)];
	if (no) [a addButtonWithTitle:str(no)];
	[NSApp activateIgnoringOtherApps:YES];
	return [a runModal] == NSAlertFirstButtonReturn;
}
char *tcForm(const char *title, const char *yes, const char *no, const char *label1, const char *label2, const char *start1, const char *start2) {
	NSAlert *a = [NSAlert new];
	a.messageText = str(title);
	[a addButtonWithTitle:str(yes)];
	[a addButtonWithTitle:str(no)];
	NSView *v = [[NSView alloc] initWithFrame:NSMakeRect(0, 0, 280, 100)];
	const char *labels[2] = {label1, label2}, *starts[2] = {start1, start2};
	NSTextField *fields[2];
	for (int i = 0; i < 2; i++) {
		NSTextField *l = [NSTextField labelWithString:str(labels[i])];
		l.frame = NSMakeRect(0, 78 - i * 50, 280, 18);
		fields[i] = [[NSTextField alloc] initWithFrame:NSMakeRect(0, 54 - i * 50, 280, 24)];
		fields[i].stringValue = str(starts[i]);
		[v addSubview:l];
		[v addSubview:fields[i]];
	}
	fields[0].nextKeyView = fields[1];
	a.accessoryView = v;
	a.window.initialFirstResponder = fields[0];
	[NSApp activateIgnoringOtherApps:YES];
	if ([a runModal] != NSAlertFirstButtonReturn) return NULL;
	return strdup([[NSString stringWithFormat:@"%@\n%@", [fields[0].stringValue stringByReplacingOccurrencesOfString:@"\n" withString:@" "], fields[1].stringValue] UTF8String]);
}
char *tcPaste(void) {
	NSString *s = [NSPasteboard.generalPasteboard stringForType:NSPasteboardTypeString];
	return s ? strdup(s.UTF8String) : NULL;
}
int tcCopy(const char *text) {
	[NSPasteboard.generalPasteboard clearContents];
	return [NSPasteboard.generalPasteboard setString:str(text) forType:NSPasteboardTypeString];
}
void tcOpen(const char *what, int text) {
	NSString *s = str(what);
	if (text) { // with the editor every Mac has, whatever else is set for such files
		[NSTask launchedTaskWithExecutableURL:[NSURL fileURLWithPath:@"/usr/bin/open"] arguments:@[@"-e", s] error:nil terminationHandler:nil];
		return;
	}
	NSURL *u = [s hasPrefix:@"https://"] ? [NSURL URLWithString:s] : [NSURL fileURLWithPath:s];
	if (u) [NSWorkspace.sharedWorkspace openURL:u];
}

/* ---------- letters, with the system's own fonts ---------- */

static CTLineRef lineOf(const char *text, double px, int bold) {
	static NSMutableDictionary *fonts;
	if (!fonts) fonts = [NSMutableDictionary dictionary];
	NSNumber *k = @(px * 2 + (bold ? 1e6 : 0));
	NSFont *f = fonts[k];
	if (!f) fonts[k] = f = [NSFont systemFontOfSize:px weight:bold ? NSFontWeightSemibold : NSFontWeightRegular];
	NSAttributedString *s = [[NSAttributedString alloc] initWithString:str(text) attributes:@{NSFontAttributeName: f, (id)kCTForegroundColorFromContextAttributeName: @YES}];
	return CTLineCreateWithAttributedString((__bridge CFAttributedStringRef)s);
}
double tcTextWidth(const char *text, double px, int bold, double *high) {
	@autoreleasepool {
		CTLineRef l = lineOf(text, px, bold);
		CGFloat up = 0, down = 0;
		double w = CTLineGetTypographicBounds(l, &up, &down, NULL);
		CFRelease(l);
		if (high) *high = up + down;
		return w;
	}
}
void tcTextDraw(const char *text, double px, int bold, void *gray, int w, int h) {
	@autoreleasepool {
		CTLineRef l = lineOf(text, px, bold);
		CGFloat up = 0, down = 0;
		CTLineGetTypographicBounds(l, &up, &down, NULL);
		CGColorSpaceRef space = CGColorSpaceCreateDeviceGray();
		CGContextRef c = CGBitmapContextCreate(gray, w, h, 8, w, space, (CGBitmapInfo)kCGImageAlphaNone);
		CGColorSpaceRelease(space);
		CGContextSetShouldSmoothFonts(c, false);
		CGContextSetGrayFillColor(c, 1, 1);
		CGContextSetTextPosition(c, 2, (h - (up + down)) / 2 + down);
		CTLineDraw(l, c);
		CGContextRelease(c);
		CFRelease(l);
	}
}

/* ---------- this computer ---------- */

void tcProcessor(uint64_t *idle, uint64_t *all) {
	host_cpu_load_info_data_t d;
	mach_msg_type_number_t n = HOST_CPU_LOAD_INFO_COUNT;
	*idle = *all = 0;
	if (host_statistics(mach_host_self(), HOST_CPU_LOAD_INFO, (host_info_t)&d, &n) != KERN_SUCCESS) return;
	for (int i = 0; i < CPU_STATE_MAX; i++) *all += d.cpu_ticks[i];
	*idle = d.cpu_ticks[CPU_STATE_IDLE];
}
void tcMemory(uint64_t *used, uint64_t *all) { // as Activity Monitor counts it: programs, the system's own, and what is compressed
	vm_statistics64_data_t d;
	mach_msg_type_number_t n = HOST_VM_INFO64_COUNT;
	size_t z = sizeof *all;
	*used = *all = 0;
	sysctlbyname("hw.memsize", all, &z, NULL, 0);
	if (host_statistics64(mach_host_self(), HOST_VM_INFO64, (host_info64_t)&d, &n) != KERN_SUCCESS) return;
	*used = ((uint64_t)d.internal_page_count - d.purgeable_count + d.wire_count + d.compressor_page_count) * vm_kernel_page_size;
}
double tcGraphics(void) {
	io_iterator_t list;
	double most = -1;
	if (IOServiceGetMatchingServices(kIOMainPortDefault, IOServiceMatching("IOAccelerator"), &list) != KERN_SUCCESS) return most;
	for (io_object_t o; (o = IOIteratorNext(list)); IOObjectRelease(o)) {
		CFTypeRef d = IORegistryEntryCreateCFProperty(o, CFSTR("PerformanceStatistics"), kCFAllocatorDefault, 0);
		if (d && CFGetTypeID(d) == CFDictionaryGetTypeID()) {
			NSNumber *v = ((__bridge NSDictionary *)d)[@"Device Utilization %"];
			if ([v isKindOfClass:NSNumber.class]) most = MAX(most, v.doubleValue);
		}
		if (d) CFRelease(d);
	}
	IOObjectRelease(list);
	return most;
}
