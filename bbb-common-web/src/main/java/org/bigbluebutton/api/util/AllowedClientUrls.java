package org.bigbluebutton.api.util;

import java.util.ArrayList;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.regex.Pattern;

/**
 * The clients a join may send its user to, by name: the allowedClientUrls setting, a comma-separated
 * list of name=url pairs. A join names one of them with its client parameter. Only listed names are
 * accepted, never a URL, so join cannot be turned into an open redirect. "html5" names
 * defaultHTML5ClientUrl unless the list gives it another URL.
 */
public final class AllowedClientUrls {

  /** The name of the default client, defaultHTML5ClientUrl. */
  public static final String DEFAULT_CLIENT = "html5";

  private static final Pattern NAME = Pattern.compile("[A-Za-z0-9_-]+");
  private static final Pattern URL = Pattern.compile("(?i)(https?://|/)\\S*");

  private final Map<String, String> urls;
  private final List<String> rejected;

  private AllowedClientUrls(Map<String, String> urls, List<String> rejected) {
    this.urls = Collections.unmodifiableMap(urls);
    this.rejected = Collections.unmodifiableList(rejected);
  }

  /**
   * Reads the setting. An entry that is not name=url, with a name of letters, digits, _ and -, and
   * an http(s) or absolute-path URL, is left out and listed in rejectedEntries().
   */
  public static AllowedClientUrls parse(String setting) {
    Map<String, String> urls = new LinkedHashMap<>();
    List<String> rejected = new ArrayList<>();
    if (setting != null) {
      for (String entry : setting.split(",")) {
        String trimmed = entry.trim();
        if (trimmed.isEmpty()) {
          continue;
        }
        int equals = trimmed.indexOf('=');
        String name = equals > 0 ? trimmed.substring(0, equals).trim() : "";
        String url = equals > 0 ? trimmed.substring(equals + 1).trim() : "";
        if (NAME.matcher(name).matches() && URL.matcher(url).matches()) {
          urls.put(name, url);
        } else {
          rejected.add(trimmed);
        }
      }
    }
    return new AllowedClientUrls(urls, rejected);
  }

  /**
   * The URL of the client a join names: defaultUrl when it names none (or "html5", unless listed),
   * the listed URL otherwise, or null when the name is not allowed.
   */
  public String urlFor(String name, String defaultUrl) {
    if (name == null || name.isEmpty()) {
      return defaultUrl;
    }
    String url = urls.get(name);
    if (url != null) {
      return url;
    }
    return DEFAULT_CLIENT.equals(name) ? defaultUrl : null;
  }

  /** The allowed clients, by name, in the order the setting lists them. */
  public Map<String, String> asMap() {
    return urls;
  }

  /** The entries of the setting that were left out. */
  public List<String> rejectedEntries() {
    return rejected;
  }
}
