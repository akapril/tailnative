#import <UIKit/UIKit.h>

// Inspect public UIKit views from the ordinary 01-hello app without Go hooks.
static id findView(UIView *view, Class kind, NSString *text) {
    if ([view isKindOfClass:kind] &&
        (!text || [((UILabel *)view).text isEqualToString:text])) {
        return view;
    }
    for (UIView *child in view.subviews) {
        id found = findView(child, kind, text);
        if (found) return found;
    }
    return nil;
}

static NSString *checkHello(UIWindow *window) {
    UIView *root = window.rootViewController.view;
    UITextField *field = findView(root, UITextField.class, nil);
    UIButton *button = findView(root, UIButton.class, nil);
    if (!field || ![button.currentTitle isEqualToString:@"Greet"] ||
        !findView(root, UILabel.class, @"0 calls")) return @"FAIL initial controls";
    field.text = @"海图";
    [field sendActionsForControlEvents:UIControlEventEditingChanged];
    [button sendActionsForControlEvents:UIControlEventTouchUpInside];
    if (!findView(root, UILabel.class, @"Hello, 海图!") ||
        !findView(root, UILabel.class, @"1 calls")) return @"FAIL input and click";
    [field sendActionsForControlEvents:UIControlEventEditingDidEndOnExit];
    if (!findView(root, UILabel.class, @"2 calls")) return @"FAIL submit";
    return @"PASS";
}

static NSString *checkDispatch(UIWindow *window) {
    UILabel *label = findView(window.rootViewController.view, UILabel.class, nil);
    return [label.text isEqualToString:@"dispatched"] ? @"PASS" :
        [NSString stringWithFormat:@"FAIL dispatch label: %@", label.text];
}

static void runProbe(UIWindow *window, NSString *(*check)(UIWindow *)) {
    dispatch_after(dispatch_time(DISPATCH_TIME_NOW, 500 * NSEC_PER_MSEC), dispatch_get_main_queue(), ^{
        NSString *file = [NSHomeDirectory() stringByAppendingPathComponent:@"Documents/result.txt"];
        [check(window) writeToFile:file atomically:YES encoding:NSUTF8StringEncoding error:nil];
    });
}
