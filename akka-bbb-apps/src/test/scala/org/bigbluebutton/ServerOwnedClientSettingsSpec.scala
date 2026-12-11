package org.bigbluebutton

import com.typesafe.config.ConfigFactory
import org.scalatest.flatspec.AnyFlatSpec
import org.scalatest.matchers.should.Matchers

class ServerOwnedClientSettingsSpec extends AnyFlatSpec with Matchers {

  // A path of a client settings map (not ClientSettings' getters, which load the client's files).
  private def at(settings: Map[String, Object], path: String): Any = path.split('.').foldLeft(settings: Any) {
    case (m: Map[_, _], key) => m.asInstanceOf[Map[String, Any]].getOrElse(key, None)
    case (_, _)              => None
  }

  private val config = ConfigFactory.parseString(
    """serverOwnedClientSettings {
      |  public.chat.max_message_length = 300
      |  public.chat.markdownImageAllowed = true
      |  public.poll.maxCustom = 3
      |}""".stripMargin
  )

  "ServerOwnedClientSettings" should "read the block as a client settings map, by path" in {
    val owned = ServerOwnedClientSettings.fromConfig(config)
    ServerOwnedClientSettings.paths(owned) shouldBe List(
      "public.chat.markdownImageAllowed", "public.chat.max_message_length", "public.poll.maxCustom"
    )
  }

  it should "be empty without the block" in {
    ServerOwnedClientSettings.fromConfig(ConfigFactory.parseString("")) shouldBe Map.empty
  }

  it should "win over the settings files and keep everything else, as the same types the files give" in {
    val fromFiles = Map[String, Object](
      "public" -> Map[String, Object](
        "chat" -> Map[String, Object](
          "max_message_length" -> Int.box(5000),
          "min_message_length" -> Int.box(1),
          "markdownImageAllowed" -> java.lang.Boolean.FALSE
        ),
        "app" -> Map[String, Object]("appName" -> "BigBlueButton")
      )
    )
    val merged = ServerOwnedClientSettings.applyTo(fromFiles, ServerOwnedClientSettings.fromConfig(config))
    at(merged, "public.chat.max_message_length") shouldBe 300
    at(merged, "public.chat.markdownImageAllowed") shouldBe true
    at(merged, "public.poll.maxCustom") shouldBe 3
    at(merged, "public.chat.min_message_length") shouldBe 1
    at(merged, "public.chat.max_message_length") shouldBe a[java.lang.Integer]
    at(merged, "public.chat.markdownImageAllowed") shouldBe a[java.lang.Boolean]
    merged("public").asInstanceOf[Map[String, Object]]("app") shouldBe Map[String, Object]("appName" -> "BigBlueButton")
  }
}
