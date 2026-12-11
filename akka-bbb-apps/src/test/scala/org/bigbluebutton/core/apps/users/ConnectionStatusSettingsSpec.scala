package org.bigbluebutton.core.apps.users

import com.typesafe.config.ConfigFactory
import org.scalatest.flatspec.AnyFlatSpec
import org.scalatest.matchers.should.Matchers

class ConnectionStatusSettingsSpec extends AnyFlatSpec with Matchers {

  "ConnectionStatusSettings" should "default to the values the html5 client's settings had" in {
    val settings = ConnectionStatusSettings.fromConfig(ConfigFactory.parseString(""))
    settings shouldBe ConnectionStatusSettings(10000, 500, 1000, 2000, 20)
    settings.notRespondingAfterMs shouldBe 12000
  }

  it should "read connectionStatus, and keep the default for a missing or non-positive value" in {
    val settings = ConnectionStatusSettings.fromConfig(ConfigFactory.parseString(
      "connectionStatus { heartbeatIntervalMs = 5000, rttCriticalMs = 3000, rttDangerMs = 0, historyCap = -1 }"
    ))
    settings shouldBe ConnectionStatusSettings(5000, 500, 1000, 3000, 20)
    settings.notRespondingAfterMs shouldBe 8000
  }

  it should "give a heartbeat's round-trip time its level" in {
    val settings = ConnectionStatusSettings.Defaults
    settings.levelFromRtt(0) shouldBe "normal"
    settings.levelFromRtt(500) shouldBe "normal"
    settings.levelFromRtt(501) shouldBe "warning"
    settings.levelFromRtt(1001) shouldBe "danger"
    settings.levelFromRtt(2001) shouldBe "critical"
  }

  it should "write its values into the client settings, over those already there, and keep the rest" in {
    val clientSettings = Map[String, Object](
      "public" -> Map[String, Object](
        "stats" -> Map[String, Object](
          "enabled" -> java.lang.Boolean.TRUE,
          "interval" -> Int.box(1),
          "rtt" -> Map[String, Object]("warning" -> Int.box(1), "critical" -> Int.box(1))
        ),
        "app" -> Map[String, Object]("appName" -> "BigBlueButton")
      )
    )
    val merged = ConnectionStatusSettings(7000, 600, 1200, 2500, 30).withClientSettings(clientSettings)
    // Reads a path of the merged map (not ClientSettings, which loads the client's settings file).
    def int(path: String): Any = path.split('.').foldLeft(merged: Any) {
      case (m: Map[_, _], key) => m.asInstanceOf[Map[String, Any]].getOrElse(key, None)
      case (_, _)              => None
    }
    int("public.stats.interval") shouldBe 7000
    int("public.stats.lastEntriesCap") shouldBe 30
    int("public.stats.rtt.warning") shouldBe 600
    int("public.stats.rtt.danger") shouldBe 1200
    int("public.stats.rtt.critical") shouldBe 2500
    merged("public").asInstanceOf[Map[String, Object]]("app") shouldBe Map[String, Object]("appName" -> "BigBlueButton")
    merged("public").asInstanceOf[Map[String, Object]]("stats").asInstanceOf[Map[String, Object]]("enabled") shouldBe java.lang.Boolean.TRUE
  }
}
