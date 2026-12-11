package org.bigbluebutton

import com.typesafe.config.{ Config, ConfigFactory }
import org.bigbluebutton.common2.util.YamlUtil

import scala.jdk.CollectionConverters._
import scala.util.Try

/**
 * Client settings the server owns (application.conf, serverOwnedClientSettings): limits akka-apps
 * enforces and its behaviours, at the paths the client settings use (e.g. public.chat.max_message_length). They are
 * written over the values of the client's settings files (settings.yml, bbb-html5.yml), so those
 * files no longer decide them, and a client learns them from its meeting's client settings. A
 * create call's clientSettingsOverride, when bbb-web allows one, still applies per meeting, after.
 */
object ServerOwnedClientSettings {

  /** The serverOwnedClientSettings block of config as a client settings map; empty without one. */
  def fromConfig(config: Config): Map[String, Object] =
    Try(config.getConfig("serverOwnedClientSettings")).toOption
      .map(c => toScala(c.root().unwrapped()))
      .getOrElse(Map.empty)

  /** clientSettings with the server-owned values written over them. */
  def applyTo(clientSettings: Map[String, Object], serverOwned: Map[String, Object]): Map[String, Object] =
    YamlUtil.mergeImmutableMaps(clientSettings, serverOwned)

  /**
   * The server-owned paths that settings (the client's settings files) set to another value, with
   * the files' value and the server's: those file values are not used.
   */
  def overridden(settings: Map[String, Object], serverOwned: Map[String, Object]): List[(String, Any, Any)] =
    paths(serverOwned).flatMap { path =>
      (valueAt(settings, path), valueAt(serverOwned, path)) match {
        case (Some(fileValue), Some(serverValue)) if fileValue != serverValue => List((path, fileValue, serverValue))
        case _ => Nil
      }
    }

  /** The value at a path of a client settings map, if there is one. */
  def valueAt(settings: Map[String, Object], path: String): Option[Any] =
    path.split('.').foldLeft(Option(settings: Any)) {
      case (Some(m: Map[_, _]), key) => m.asInstanceOf[Map[String, Any]].get(key)
      case _                         => None
    }

  /** The paths of a client settings map's leaves, e.g. public.chat.max_message_length. */
  def paths(settings: Map[String, Object], prefix: String = ""): List[String] =
    settings.toList.flatMap {
      case (key, inner: Map[_, _]) => paths(inner.asInstanceOf[Map[String, Object]], s"$prefix$key.")
      case (key, _)                => List(s"$prefix$key")
    }.sorted

  /** This server's, from application.conf. */
  lazy val server: Map[String, Object] = fromConfig(ConfigFactory.load())

  private def toScala(map: java.util.Map[String, AnyRef]): Map[String, Object] =
    map.asScala.toMap.map {
      case (key, inner: java.util.Map[_, _]) => key -> toScala(inner.asInstanceOf[java.util.Map[String, AnyRef]])
      case (key, list: java.util.List[_])    => key -> list.asScala.toList
      case (key, value)                      => key -> value
    }
}
