// Included once by the temporary copy of ios-hello/main.m.
// Exercise UIKit target/action dispatch on the main thread.
#import <UIKit/UIKit.h>
#import "libtailnative.h"

#define GET(kind, ident) ((__bridge kind *)(void *)(uintptr_t)TNProbeView("probe-" ident))
#define NODE(ident) TNProbeID("probe-" ident)
#define EXPECT(ok, name) do { if (!check((ok), @name)) { return; } } while (0)
static NSMutableString *logText;
static NSString *reportPath;
static NSUInteger passed;
static __weak UIWindow *testWindow;

static void note(NSString *line) {
    NSString *message = [@"TN_PROBE " stringByAppendingString:line];
    fprintf(stdout, "%s\n", message.UTF8String);
    fflush(stdout);
    [logText appendFormat:@"%@\n", message];
    NSError *error = nil;
    if (![logText writeToFile:reportPath atomically:YES encoding:NSUTF8StringEncoding error:&error]) {
        fprintf(stdout, "TN_PROBE FILE_ERROR %s\n", error.localizedDescription.UTF8String);
        fflush(stdout);
    }
}

static void status(UIWindow *w, NSString *text, BOOL ok) {
    [w endEditing:YES];
    CGFloat top = CGRectGetHeight(w.bounds) - w.safeAreaInsets.bottom - 68;
    CGRect r = CGRectMake(10, top, CGRectGetWidth(w.bounds) - 20, 58);
    UILabel *label = [[UILabel alloc] initWithFrame:r];
    label.text = text;
    label.font = [UIFont monospacedSystemFontOfSize:14 weight:UIFontWeightSemibold];
    label.numberOfLines = 2;
    label.backgroundColor = ok ? UIColor.systemGreenColor : UIColor.systemRedColor;
    label.textColor = UIColor.blackColor;
    label.textAlignment = NSTextAlignmentCenter;
    [w addSubview:label];
}

static BOOL check(BOOL result, NSString *name) {
    if (!result) {
        NSString *failure = [@"FAIL " stringByAppendingString:name];
        note(failure);
        status(testWindow, failure, NO);
        return NO;
    }
    ++passed;
    note([@"OK " stringByAppendingString:name]);
    return YES;
}

static BOOL labelEquals(UILabel *label, NSString *expected) {
    return [label isKindOfClass:UILabel.class] && [label.text isEqualToString:expected];
}

static BOOL caretAt(UITextField *field, NSInteger offset) {
    UITextRange *r = field.selectedTextRange;
    return field.isFirstResponder && r && r.empty &&
        [field offsetFromPosition:field.beginningOfDocument toPosition:r.start] == offset;
}

static void patch(NSString *source, BOOL secure) {
    TNProbePatch((char *)source.UTF8String, secure ? 1 : 0);
}

static void verify(UIView *root, UITextField *field) {
    @try {
        UIButton *greet = GET(UIButton, "greet");
        UIButton *reset = GET(UIButton, "reset");
        UISwitch *toggle = GET(UISwitch, "switch");
        UIProgressView *progress = GET(UIProgressView, "progress");
        UILabel *count = GET(UILabel, "count");
        UILabel *greeting = GET(UILabel, "greeting");
        UILabel *statusLabel = GET(UILabel, "status");
        UIImageView *image = GET(UIImageView, "image");
        uint32_t nameID = NODE("name"), imageID = NODE("image");
        EXPECT(root.window == testWindow && field.isFirstResponder && field == GET(UITextField, "name"),
               "focus.ready");
        EXPECT([greet isKindOfClass:UIButton.class] && [reset isKindOfClass:UIButton.class] &&
               [toggle isKindOfClass:UISwitch.class] && [progress isKindOfClass:UIProgressView.class],
               "controls.mounted");
        EXPECT([image isKindOfClass:UIImageView.class] && image.image.isSymbolImage && imageID &&
               image.window == testWindow,
               "image.symbol");
        UIColor *symbolTint = image.tintColor;
        EXPECT(symbolTint && ![symbolTint isEqual:image.superview.tintColor], "image.symbol-tint");
        EXPECT(labelEquals(count, @"0 calls") && toggle.on && labelEquals(statusLabel, @"Status: ON"),
               "state.initial");

        NSString *sample = @"海图 A7";
        field.text = sample;
        [field sendActionsForControlEvents:UIControlEventEditingChanged];
        UITextPosition *position = [field positionFromPosition:field.beginningOfDocument offset:2];
        EXPECT(position != nil, "focus.position");
        field.selectedTextRange = [field textRangeFromPosition:position toPosition:position];
        EXPECT(caretAt(field, 2), "focus.caret");
        UIViewController *controller = testWindow.rootViewController;
        UIView *tree = GET(UIView, "root");
        CGRect original = root.bounds;
        UIEdgeInsets before = root.safeAreaInsets;
        EXPECT(tree.superview == root && CGRectEqualToRect(tree.frame, UIEdgeInsetsInsetRect(original, before)),
               "viewport.initial");
        controller.additionalSafeAreaInsets = UIEdgeInsetsMake(5, 13, 7, 19);
        [root layoutIfNeeded];
        EXPECT(root.safeAreaInsets.left == before.left + 13 && root.safeAreaInsets.right == before.right + 19 &&
               CGRectEqualToRect(tree.frame, UIEdgeInsetsInsetRect(original, root.safeAreaInsets)),
               "viewport.insets");
        // Exercise a landscape-sized controller without rotating the device.
        CGRect swapped = CGRectMake(0, 0, original.size.height, original.size.width);
        root.bounds = swapped;
        [root layoutIfNeeded];
        EXPECT(CGRectEqualToRect(tree.frame, UIEdgeInsetsInsetRect(swapped, root.safeAreaInsets)),
               "viewport.resize");
        root.bounds = original;
        controller.additionalSafeAreaInsets = UIEdgeInsetsZero;
        [root layoutIfNeeded];
        EXPECT(tree == GET(UIView, "root") && CGRectEqualToRect(tree.frame, UIEdgeInsetsInsetRect(original, before)) &&
               field == GET(UITextField, "name") && caretAt(field, 2), "viewport.restore");
        if (@available(iOS 17.0, *)) {
            // Override only this view's category, preserving device preferences.
            root.traitOverrides.preferredContentSizeCategory = UIContentSizeCategoryLarge;
            [root updateTraitsIfNeeded];
            UITextView *editor = GET(UITextView, "editor");
            CGFloat textSize = greeting.font.pointSize, buttonSize = greet.titleLabel.font.pointSize;
            CGFloat inputSize = field.font.pointSize, editorSize = editor.font.pointSize;
            CGFloat textHeight = greeting.frame.size.height;
            root.traitOverrides.preferredContentSizeCategory = UIContentSizeCategoryAccessibilityMedium;
            [root updateTraitsIfNeeded];
            CGFloat ratio = [UIFontMetrics.defaultMetrics scaledValueForValue:17 compatibleWithTraitCollection:root.traitCollection] / 17;
            EXPECT(ratio > 1 && greeting == GET(UILabel, "greeting") && greeting.frame.size.height > textHeight &&
                   fabs(greeting.font.pointSize - textSize * ratio) < 0.01 &&
                   greet == GET(UIButton, "greet") && fabs(greet.titleLabel.font.pointSize - buttonSize * ratio) < 0.01,
                   "dynamic-type.label-button");
            EXPECT(editor && editor == GET(UITextView, "editor") && fabs(editor.font.pointSize - editorSize * ratio) < 0.01 &&
                   field == GET(UITextField, "name") && fabs(field.font.pointSize - inputSize * ratio) < 0.01 &&
                   caretAt(field, 2) && [field.text isEqualToString:sample], "dynamic-type.editors");
            root.traitOverrides.preferredContentSizeCategory = UIContentSizeCategoryLarge;
            [root updateTraitsIfNeeded];
            EXPECT(greeting.font.pointSize == textSize && greeting.frame.size.height == textHeight &&
                   greet.titleLabel.font.pointSize == buttonSize && field.font.pointSize == inputSize &&
                   editor.font.pointSize == editorSize && caretAt(field, 2), "dynamic-type.restore");
            [root.traitOverrides removeTrait:UITraitPreferredContentSizeCategory.class];
            [root updateTraitsIfNeeded];
        }
        [greet sendActionsForControlEvents:UIControlEventTouchUpInside];
        EXPECT(labelEquals(greeting, @"Hello, 海图 A7!") && labelEquals(count, @"1 calls") &&
               fabsf(progress.progress - 0.2f) < 0.001f,
               "state.change-greet-progress");
        EXPECT(NODE("name") == nameID && GET(UITextField, "name") == field && caretAt(field, 2),
               "focus.after-greet");
        [toggle setOn:NO animated:NO];
        [toggle sendActionsForControlEvents:UIControlEventValueChanged];
        EXPECT(!toggle.on && labelEquals(statusLabel, @"Status: OFF") && caretAt(field, 2),
               "state.switch-and-focus");

        NSString *png = [NSBundle.mainBundle pathForResource:@"probe" ofType:@"png"];
        EXPECT(png.length > 0, "fixture.png");
        UIImage *symbol = image.image;
        patch(png, NO);
        EXPECT(image == GET(UIImageView, "image") && imageID == NODE("image") && image.image &&
               !image.image.isSymbolImage && image.image != symbol && image.image.size.width == 1 &&
               image.image.size.height == 1,
               "image.reused-local-png");
        EXPECT(![image.tintColor isEqual:symbolTint] &&
               [image.tintColor isEqual:image.superview.tintColor],
               "image.inherited-tint");
        patch(@"", NO);
        EXPECT(!image.image && GET(UIImageView, "image") == image && NODE("image") == imageID,
               "image.empty-cleared");
        patch(@"sf:heart.fill", NO);
        EXPECT(image.image.isSymbolImage && [image.tintColor isEqual:symbolTint] &&
               image == GET(UIImageView, "image"),
               "image.symbol-restored");
        NSString *missing = [png stringByAppendingString:@".absent"];
        BOOL exists = [NSFileManager.defaultManager fileExistsAtPath:missing];
        patch(missing, NO);
        BOOL resolves = [UIImage imageWithContentsOfFile:missing] != nil;
        BOOL sameImageView = image == GET(UIImageView, "image") && NODE("image") == imageID;
        BOOL inherited = [image.tintColor isEqual:image.superview.tintColor];
        fprintf(stdout, "Image check: exists=%d resolves=%d cleared=%d reused=%d inherited=%d\n",
                exists, resolves, image.image == nil, sameImageView, inherited);
        EXPECT(!exists && !image.image && sameImageView && inherited, "image.missing-cleared");
        patch(png, NO);
        EXPECT(image.image && image == GET(UIImageView, "image") && NODE("image") == imageID &&
               GET(UITextField, "name") == field && caretAt(field, 2) &&
               [field.text isEqualToString:sample],
               "focus.after-image-patches");

        // An intentional type change replaces the field. Keep the old native
        // object alive so an address reused by UIKit cannot hide stale events.
        patch(png, YES);
        UITextField *secure = GET(UITextField, "name");
        uint32_t secureID = NODE("name");
        EXPECT(secure && secure != field && secureID && secureID != nameID && secure.secureTextEntry &&
               secure.window == testWindow && field.superview == nil,
               "input.plain-to-secure");
        EXPECT([secure.text isEqualToString:sample], "input.secure-model");
        field.text = @"stale";
        [field sendActionsForControlEvents:UIControlEventEditingChanged];
        [greet sendActionsForControlEvents:UIControlEventTouchUpInside];
        EXPECT(labelEquals(greeting, @"Hello, 海图 A7!") && labelEquals(count, @"2 calls"),
               "input.detached-event-ignored");
        EXPECT([secure becomeFirstResponder] && secure.isFirstResponder, "input.secure-focus");
        secure.text = @"sample-42";
        [secure sendActionsForControlEvents:UIControlEventEditingChanged];
        [secure sendActionsForControlEvents:UIControlEventEditingDidEndOnExit];
        EXPECT(labelEquals(greeting, @"Hello, sample-42!") && labelEquals(count, @"3 calls") &&
               GET(UITextField, "name") == secure && secure.secureTextEntry,
               "input.secure-submit");
        patch(png, NO);
        UITextField *plain = GET(UITextField, "name");
        EXPECT(plain && plain != secure && NODE("name") != secureID && !plain.secureTextEntry &&
               [plain.text isEqualToString:@"sample-42"] && secure.superview == nil,
               "input.secure-to-plain");
        [reset sendActionsForControlEvents:UIControlEventTouchUpInside];
        EXPECT(labelEquals(greeting, @"Reset done.") && labelEquals(count, @"0 calls") &&
               plain.text.length == 0 && fabsf(progress.progress) < 0.001f && !toggle.on &&
               labelEquals(statusLabel, @"Status: OFF"),
               "state.reset");
        EXPECT(GET(UIImageView, "image") == image && NODE("image") == imageID && image.image &&
               GET(UIButton, "greet") == greet && GET(UISwitch, "switch") == toggle,
               "reuse.siblings");
        TNProbeList(0);
        UIScrollView *list = GET(UIScrollView, "list");
        UIButton *first = GET(UIButton, "row-0");
        EXPECT(list && first && list.contentSize.height == 4000 && !GET(UIButton, "row-50"), "list.window");
        list.contentOffset = CGPointMake(0, 2007);
        EXPECT(!GET(UIButton, "row-0") && first.superview == list &&
               ![first.currentTitle isEqualToString:@"0"] && GET(UIButton, "row-50"), "list.recycle");
        UIButton *anchor = GET(UIButton, "row-50");
        TNProbeList(-3);
        EXPECT(GET(UIButton, "row-50") == anchor && list.contentOffset.y == 2127 &&
               list.contentSize.height == 4120, "list.anchor");
        NSString *done = [NSString stringWithFormat:@"PASS checks=%lu", (unsigned long)passed];
        status(testWindow, done, YES);
        note(done);
    } @catch (NSException *e) {
        check(NO, [@"exception." stringByAppendingString:e.name]);
    }
}

static void runProbe(UIWindow *w) {
    testWindow = w;
    logText = [NSMutableString string];
    reportPath = [NSHomeDirectory() stringByAppendingPathComponent:@"Documents/tn-probe.txt"];
    NSBundle *bundle = NSBundle.mainBundle;
    note([NSString stringWithFormat:@"START %@ %@ iOS %@", bundle.bundleIdentifier,
          [bundle objectForInfoDictionaryKey:@"TNProbeBuild"], UIDevice.currentDevice.systemVersion]);
    @try {
        EXPECT(NSThread.isMainThread && w.isKeyWindow &&
               UIApplication.sharedApplication.applicationState == UIApplicationStateActive,
               "host.active-main");
        UITextField *field = GET(UITextField, "name");
        EXPECT([field isKindOfClass:UITextField.class] && field.window == w && NODE("name") &&
               !field.secureTextEntry,
               "input.plain");
        EXPECT([field becomeFirstResponder], "focus.accepted");
        dispatch_after(dispatch_time(DISPATCH_TIME_NOW, 400 * NSEC_PER_MSEC), dispatch_get_main_queue(), ^{
            verify(w.rootViewController.view, field);
        });
    } @catch (NSException *e) {
        check(NO, [@"initial." stringByAppendingString:e.name]);
    }
}
