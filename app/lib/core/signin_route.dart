import 'dart:io';

import 'android_core.dart';

/// How the sign-in reaches Mozilla: through WARP or not. The user's choice
/// (Accounts page) wins; with none, a TV uses WARP (typing is hard there,
/// and the networks TVs sit on often block Mozilla) and the rest do not.
abstract final class SignInRoute {
  /// The user's choice; null while they have not made one.
  static bool? preference;

  static bool get viaWarp =>
      preference ?? (Platform.isAndroid && AndroidCore.isTv);

  /// The email last used to sign in, offered again in the next sign-in:
  /// typing is hard on a TV. (The accounts themselves, with their stored
  /// sign-in, are kept by the core and survive restarts.)
  static String lastEmail = '';

  /// Saves an email into the app's settings; set by AppSettings.
  static void Function(String email)? onEmail;

  static void remember(String email) {
    email = email.trim();
    if (email.isEmpty || email == lastEmail) return;
    lastEmail = email;
    onEmail?.call(email);
  }
}
