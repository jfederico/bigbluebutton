package org.bigbluebutton.api.util

import scala.jdk.CollectionConverters._

class AllowedClientUrlsTest extends UnitSpec {

  private val default = "https://bbb.example.com/html5client/"

  "AllowedClientUrls" should "send a join that names no client to the default client" in {
    val allowed = AllowedClientUrls.parse("kiosk=https://bbb.example.com/kiosk/")
    allowed.urlFor(null, default) shouldBe default
    allowed.urlFor("", default) shouldBe default
    allowed.urlFor("html5", default) shouldBe default
  }

  it should "send a join that names a listed client to its URL" in {
    val allowed = AllowedClientUrls.parse(" kiosk = https://bbb.example.com/kiosk/ ,native=/app/?mode=1")
    allowed.urlFor("kiosk", default) shouldBe "https://bbb.example.com/kiosk/"
    allowed.urlFor("native", default) shouldBe "/app/?mode=1"
    allowed.asMap().asScala.keys.toList shouldBe List("kiosk", "native")
  }

  it should "refuse a name that is not listed, and never take a URL as a name" in {
    val allowed = AllowedClientUrls.parse("kiosk=https://bbb.example.com/kiosk/")
    allowed.urlFor("other", default) shouldBe null
    allowed.urlFor("https://evil.example.com/", default) shouldBe null
    allowed.urlFor("Kiosk", default) shouldBe null
  }

  it should "let the list give html5 another URL" in {
    AllowedClientUrls.parse("html5=https://cdn.example.com/html5/").urlFor("html5", default) shouldBe
      "https://cdn.example.com/html5/"
  }

  it should "accept an empty or missing setting" in {
    AllowedClientUrls.parse("").asMap().isEmpty shouldBe true
    AllowedClientUrls.parse(null).asMap().isEmpty shouldBe true
    AllowedClientUrls.parse(" , ").rejectedEntries().isEmpty shouldBe true
  }

  it should "leave out entries that are not name=url, and say which" in {
    val allowed = AllowedClientUrls.parse(
      "ok=https://a.example.com/,noequals,=https://b.example.com/,bad name=https://c.example.com/," +
        "js=javascript:alert(1),rel=relative/path,empty="
    )
    allowed.asMap().asScala.toMap shouldBe Map("ok" -> "https://a.example.com/")
    allowed.rejectedEntries().asScala.toList shouldBe List("noequals", "=https://b.example.com/",
      "bad name=https://c.example.com/", "js=javascript:alert(1)", "rel=relative/path", "empty=")
  }
}
