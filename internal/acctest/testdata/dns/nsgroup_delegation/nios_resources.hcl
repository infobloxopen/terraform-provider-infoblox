case "basic" {
  backend  = "nios"
  parallel = true

  step {
    nios {
      name = "{{random}}"
      delegate_to = [
        {
          address = "2.3.3.4"
          name    = "delegate_to_ns_group"
        }
      ]
    }
    check = {
      "nios.name"                  = "{{random}}"
      "nios.delegate_to.0.address" = "2.3.3.4"
      "nios.delegate_to.0.name"    = "delegate_to_ns_group"
    }
  }

}

case "disappears" {
  backend               = "nios"
  disappears            = true
  expect_non_empty_plan = true
  parallel              = true

  step {
    nios {
      name = "{{random}}"
      delegate_to = [
        {
          address = "2.3.3.4"
          name    = "delegate_to_ns_group"
        }
      ]
    }
  }

}

case "comment" {
  backend  = "nios"
  parallel = true

  step {
    nios {
      name = "{{random}}"
      delegate_to = [
        {
          address = "2.3.3.4"
          name    = "delegate_to_ns_group"
        }
      ]
      comment = "comment ns group"
    }
    check = {
      "nios.comment" = "comment ns group"
    }
  }

  step {
    nios {
      name = "{{random}}"
      delegate_to = [
        {
          address = "2.3.3.4"
          name    = "delegate_to_ns_group"
        }
      ]
      comment = "comment ns group updated"
    }
    check = {
      "nios.comment" = "comment ns group updated"
    }
  }

}

case "delegate_to" {
  backend  = "nios"
  parallel = true

  step {
    nios {
      name = "{{random}}"
      delegate_to = [
        {
          address = "2.3.3.4"
          name    = "delegate_to_ns_group"
        }
      ]
    }
    check = {
      "nios.delegate_to.0.address" = "2.3.3.4"
      "nios.delegate_to.0.name"    = "delegate_to_ns_group"
    }
  }

  step {
    nios {
      name = "{{random}}"
      delegate_to = [
        {
          address = "2.3.4.6"
          name    = "delegate_to_ns_group_update"
        }
      ]
    }
    check = {
      "nios.delegate_to.0.address" = "2.3.4.6"
      "nios.delegate_to.0.name"    = "delegate_to_ns_group_update"
    }
  }

}

case "ext_attrs" {
  backend  = "nios"
  parallel = true

  step {
    nios {
      name = "{{random}}"
      delegate_to = [
        {
          address = "2.3.3.4"
          name    = "delegate_to_ns_group"
        }
      ]
      ext_attrs = { Site = "{{random2}}" }
    }
    check = {
      "nios.ext_attrs.Site" = "{{random2}}"
    }
  }

  step {
    nios {
      name = "{{random}}"
      delegate_to = [
        {
          address = "2.3.3.4"
          name    = "delegate_to_ns_group"
        }
      ]
      ext_attrs = { Site = "{{random3}}" }
    }
    check = {
      "nios.ext_attrs.Site" = "{{random3}}"
    }
  }

}

case "name" {
  backend  = "nios"
  parallel = true

  step {
    nios {
      name = "{{random}}"
      delegate_to = [
        {
          address = "2.3.3.4"
          name    = "delegate_to_ns_group"
        }
      ]
    }
    check = {
      "nios.name" = "{{random}}"
    }
  }

  step {
    nios {
      name = "{{random2}}"
      delegate_to = [
        {
          address = "2.3.3.4"
          name    = "delegate_to_ns_group"
        }
      ]
    }
    check = {
      "nios.name" = "{{random2}}"
    }
  }

}

# NIOS accepts the TSIG and stealth fields of delegate_to but never returns them (NPA-3325).
case "delegate_to_tsig" {
  backend  = "nios"
  parallel = true

  step {
    nios {
      name = "{{random}}"
      delegate_to = [{
        name              = "delegate_to_ns_group"
        address           = "2.3.3.4"
        stealth           = true
        tsig_key          = "YWJjMTIza2V5MTIzNDU2Nzg="
        tsig_key_alg      = "HMAC-MD5"
        tsig_key_name     = "tsig-key-1"
        use_tsig_key_name = true
      }]
    }
    check = {
      "nios.delegate_to.0.stealth"           = "true"
      "nios.delegate_to.0.tsig_key"          = "YWJjMTIza2V5MTIzNDU2Nzg="
      "nios.delegate_to.0.tsig_key_alg"      = "HMAC-MD5"
      "nios.delegate_to.0.tsig_key_name"     = "tsig-key-1"
      "nios.delegate_to.0.use_tsig_key_name" = "true"
    }
  }

  step {
    nios {
      name = "{{random}}"
      delegate_to = [{
        name              = "delegate_to_ns_group"
        address           = "2.3.3.4"
        tsig_key_alg      = "HMAC-SHA256"
        tsig_key_name     = "tsig-key-2"
        use_tsig_key_name = true
      }]
    }
    check = {
      "nios.delegate_to.0.tsig_key_alg"  = "HMAC-SHA256"
      "nios.delegate_to.0.tsig_key_name" = "tsig-key-2"
    }
  }

}

# NIOS keeps existing delegate_to servers first and appends new ones (NPA-3326).
case "delegate_to_order" {
  backend  = "nios"
  parallel = true

  step {
    nios {
      name        = "{{random}}"
      delegate_to = [{ name = "delegate_to_ns_group_v6", address = "2001:db8::1" }]
    }
    check = {
      "nios.delegate_to.0.name" = "delegate_to_ns_group_v6"
    }
  }

  step {
    nios {
      name = "{{random}}"
      delegate_to = [
        { name = "delegate_to_ns_group_v4", address = "2.3.3.4" },
        { name = "delegate_to_ns_group_v6", address = "2001:db8::1" },
      ]
    }
    check = {
      "nios.delegate_to.0.name" = "delegate_to_ns_group_v4"
      "nios.delegate_to.1.name" = "delegate_to_ns_group_v6"
    }
  }

}
