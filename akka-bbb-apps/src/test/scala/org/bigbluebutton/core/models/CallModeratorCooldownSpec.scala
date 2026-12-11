package org.bigbluebutton.core.models

import org.scalatest.flatspec.AnyFlatSpec

// Extends AnyFlatSpec directly; see PresentationPodsAppSpec for why the shared UnitSpec is not used.
class CallModeratorCooldownSpec extends AnyFlatSpec {

  private val cooldownMs = 30000L

  behavior of "CallModeratorCooldown.allow"

  it should "admit a user's first call and refuse the next within the cooldown" in {
    val cooldown = new CallModeratorCooldown
    assert(cooldown.allow("u1", 0L, cooldownMs))
    assert(!cooldown.allow("u1", cooldownMs - 1, cooldownMs))
  }

  it should "admit again once the cooldown has passed" in {
    val cooldown = new CallModeratorCooldown
    assert(cooldown.allow("u1", 0L, cooldownMs))
    assert(cooldown.allow("u1", cooldownMs, cooldownMs))
  }

  it should "not restart the cooldown on a refused call" in {
    val cooldown = new CallModeratorCooldown
    assert(cooldown.allow("u1", 0L, cooldownMs))
    assert(!cooldown.allow("u1", 20000L, cooldownMs))
    assert(cooldown.allow("u1", cooldownMs, cooldownMs))
  }

  it should "keep each user's cooldown apart" in {
    val cooldown = new CallModeratorCooldown
    assert(cooldown.allow("u1", 0L, cooldownMs))
    assert(cooldown.allow("u2", 1L, cooldownMs))
    assert(!cooldown.allow("u1", 2L, cooldownMs))
  }

  it should "always admit when the cooldown is disabled" in {
    val cooldown = new CallModeratorCooldown
    (0 until 10).foreach(i => assert(cooldown.allow("u1", i.toLong, 0L)))
  }
}
