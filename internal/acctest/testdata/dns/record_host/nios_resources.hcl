# Auto-generated resource acceptance-test cases for RecordHost.
case "basic" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
      view      = infoblox_zone_auth.test.nios.view
    }
    check = {
      "nios.name"                 = "{{random}}.{{random2}}.com"
      "nios.view"                 = "default"
      "nios.ipv4addrs.0.ipv4addr" = "192.168.1.10"
      "nios.configure_for_dns"    = "true"
      "nios.ddns_protected"       = "false"
      "nios.disable"              = "false"
      "nios.disable_discovery"    = "false"
      "nios.network_view"         = "default"
      "nios.rrset_order"          = "cyclic"
    }
  }

}

case "disappears" {
  backend               = "nios"
  disappears            = true
  expect_non_empty_plan = true
  parallel              = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.11" }]
      view      = infoblox_zone_auth.test.nios.view
    }
  }

}

case "aliases" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random4}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      aliases   = ["{{random2}}.$${infoblox_zone_auth.test.nios.fqdn}"]
      ipv4addrs = [{ ipv4addr = "192.168.1.12" }]
    }
    check = {
      "nios.aliases.#" = "1"
      "nios.aliases.0" = "{{random2}}.{{random4}}.com"
    }
  }

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      aliases   = ["{{random3}}.$${infoblox_zone_auth.test.nios.fqdn}"]
      ipv4addrs = [{ ipv4addr = "192.168.1.12" }]
    }
    check = {
      "nios.aliases.#" = "1"
      "nios.aliases.0" = "{{random3}}.{{random4}}.com"
    }
  }

}

case "cli_credentials" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
    }
    check = {
      "nios.cli_credentials.#" = "0"
    }
  }

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
      cli_credentials = [
        {
          user             = "user1"
          credential_type  = "SSH"
          comment          = "cli credential comment"
          password         = "password1"
          credential_group = "default"
        }
      ]
    }
    check = {
      "nios.cli_credentials.#"                 = "1"
      "nios.cli_credentials.0.user"            = "user1"
      "nios.cli_credentials.0.credential_type" = "SSH"
      "nios.cli_credentials.0.comment"         = "cli credential comment"
    }
  }

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
      cli_credentials = [
        {
          user             = "user1"
          credential_type  = "SSH"
          comment          = "cli credential comment"
          password         = "password12"
          credential_group = "default"
        }
      ]
    }
    check = {
      "nios.cli_credentials.#"                 = "1"
      "nios.cli_credentials.0.user"            = "user1"
      "nios.cli_credentials.0.credential_type" = "SSH"
      "nios.cli_credentials.0.comment"         = "cli credential comment"
    }
  }

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
      cli_credentials = [
        {
          user             = "user2"
          credential_type  = "SSH"
          comment          = "cli credential comment update"
          password         = "password12"
          credential_group = "default"
        }
      ]
    }
    check = {
      "nios.cli_credentials.#"                 = "1"
      "nios.cli_credentials.0.user"            = "user2"
      "nios.cli_credentials.0.credential_type" = "SSH"
      "nios.cli_credentials.0.comment"         = "cli credential comment update"
    }
  }

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
      cli_credentials = [
        {
          user             = "user1"
          credential_type  = "SSH"
          comment          = "cli credential comment"
          password         = "password12"
          credential_group = "default"
        }
      ]
    }
    check = {
      "nios.cli_credentials.#"                 = "1"
      "nios.cli_credentials.0.user"            = "user1"
      "nios.cli_credentials.0.credential_type" = "SSH"
      "nios.cli_credentials.0.comment"         = "cli credential comment"
    }
  }

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
    }
    check = {
      "nios.cli_credentials.#" = "0"
    }
  }

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
      cli_credentials = [
        {
          user             = "user2"
          credential_type  = "SSH"
          comment          = "cli credential comment update"
          password         = "password12"
          credential_group = "default"
        }
      ]
    }
    check = {
      "nios.cli_credentials.#"                 = "1"
      "nios.cli_credentials.0.user"            = "user2"
      "nios.cli_credentials.0.credential_type" = "SSH"
      "nios.cli_credentials.0.comment"         = "cli credential comment update"
    }
  }

}

case "comment" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv4addrs = [{ ipv4addr = "192.168.1.15" }]
      comment   = "new host record"
    }
    check = {
      "nios.comment" = "new host record"
    }
  }

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv4addrs = [{ ipv4addr = "192.168.1.15" }]
      comment   = "updated host record"
    }
    check = {
      "nios.comment" = "updated host record"
    }
  }

}

case "configure_for_dns" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }

  resource "infoblox_network" "test" {
    nios = {
      network      = "17.0.0.0/24"
      network_view = "default"
    }
  }
  PREREQ

  step {
    nios {
      name              = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view              = infoblox_zone_auth.test.nios.view
      ipv4addrs         = [{ ipv4addr = "17.0.0.249" }]
      configure_for_dns = true
    }
    check = {
      "nios.configure_for_dns" = "true"
    }
  }

  step {
    nios {
      name              = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view              = infoblox_zone_auth.test.nios.view
      ipv4addrs         = [{ ipv4addr = "17.0.0.249" }]
      configure_for_dns = false
    }
    check = {
      "nios.configure_for_dns" = "false"
    }
  }

}

case "ddns_protected" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name           = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view           = infoblox_zone_auth.test.nios.view
      ipv4addrs      = [{ ipv4addr = "192.168.1.17" }]
      ddns_protected = false
    }
    check = {
      "nios.ddns_protected" = "false"
    }
  }

  step {
    nios {
      name           = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view           = infoblox_zone_auth.test.nios.view
      ipv4addrs      = [{ ipv4addr = "192.168.1.17" }]
      ddns_protected = true
    }
    check = {
      "nios.ddns_protected" = "true"
    }
  }

}

case "device_description" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name               = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view               = infoblox_zone_auth.test.nios.view
      ipv4addrs          = [{ ipv4addr = "192.168.1.18" }]
      device_description = "device description"
    }
    check = {
      "nios.device_description" = "device description"
    }
  }

  step {
    nios {
      name               = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view               = infoblox_zone_auth.test.nios.view
      ipv4addrs          = [{ ipv4addr = "192.168.1.18" }]
      device_description = "updated device description"
    }
    check = {
      "nios.device_description" = "updated device description"
    }
  }

}

case "device_location" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name            = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view            = infoblox_zone_auth.test.nios.view
      ipv4addrs       = [{ ipv4addr = "192.168.1.19" }]
      device_location = "device location"
    }
    check = {
      "nios.device_location" = "device location"
    }
  }

  step {
    nios {
      name            = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view            = infoblox_zone_auth.test.nios.view
      ipv4addrs       = [{ ipv4addr = "192.168.1.19" }]
      device_location = "updated device location"
    }
    check = {
      "nios.device_location" = "updated device location"
    }
  }

}

case "device_type" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name        = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view        = infoblox_zone_auth.test.nios.view
      ipv4addrs   = [{ ipv4addr = "192.168.1.20" }]
      device_type = "device type"
    }
    check = {
      "nios.device_type" = "device type"
    }
  }

  step {
    nios {
      name        = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view        = infoblox_zone_auth.test.nios.view
      ipv4addrs   = [{ ipv4addr = "192.168.1.20" }]
      device_type = "updated device type"
    }
    check = {
      "nios.device_type" = "updated device type"
    }
  }

}

case "device_vendor" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name          = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view          = infoblox_zone_auth.test.nios.view
      ipv4addrs     = [{ ipv4addr = "192.168.1.21" }]
      device_vendor = "device vendor"
    }
    check = {
      "nios.device_vendor" = "device vendor"
    }
  }

  step {
    nios {
      name          = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view          = infoblox_zone_auth.test.nios.view
      ipv4addrs     = [{ ipv4addr = "192.168.1.21" }]
      device_vendor = "updated device vendor"
    }
    check = {
      "nios.device_vendor" = "updated device vendor"
    }
  }

}

case "disable" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv4addrs = [{ ipv4addr = "192.168.1.22" }]
      disable   = false
    }
    check = {
      "nios.disable" = "false"
    }
  }

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv4addrs = [{ ipv4addr = "192.168.1.22" }]
      disable   = true
    }
    check = {
      "nios.disable" = "true"
    }
  }

}

case "disable_discovery" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name              = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view              = infoblox_zone_auth.test.nios.view
      ipv4addrs         = [{ ipv4addr = "192.168.1.23" }]
      disable_discovery = true
    }
    check = {
      "nios.disable_discovery" = "true"
    }
  }

  step {
    nios {
      name              = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view              = infoblox_zone_auth.test.nios.view
      ipv4addrs         = [{ ipv4addr = "192.168.1.23" }]
      disable_discovery = false
    }
    check = {
      "nios.disable_discovery" = "false"
    }
  }

}

case "ext_attrs" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random4}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv4addrs = [{ ipv4addr = "192.168.1.26" }]
      ext_attrs = { Site = "{{random2}}" }
    }
    check = {
      "nios.ext_attrs.Site" = "{{random2}}"
    }
  }

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv4addrs = [{ ipv4addr = "192.168.1.26" }]
      ext_attrs = { Site = "{{random3}}" }
    }
    check = {
      "nios.ext_attrs.Site" = "{{random3}}"
    }
  }

}

case "ipv4addrs" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv4addrs = [{ ipv4addr = "192.168.1.27" }]
    }
    check = {
      "nios.ipv4addrs.#"          = "1"
      "nios.ipv4addrs.0.ipv4addr" = "192.168.1.27"
    }
  }

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv4addrs = [{ ipv4addr = "192.168.1.28" }]
    }
    check = {
      "nios.ipv4addrs.#"          = "1"
      "nios.ipv4addrs.0.ipv4addr" = "192.168.1.28"
    }
  }

}

case "ipv6addrs" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv6addrs = [{ ipv6addr = "fd00:1234:5678::1" }]
    }
    check = {
      "nios.ipv6addrs.#"          = "1"
      "nios.ipv6addrs.0.ipv6addr" = "fd00:1234:5678::1"
    }
  }

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv6addrs = [{ ipv6addr = "fd00:1234:5678::12" }]
    }
    check = {
      "nios.ipv6addrs.#"          = "1"
      "nios.ipv6addrs.0.ipv6addr" = "fd00:1234:5678::12"
    }
  }

}

case "name" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random3}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv4addrs = [{ ipv4addr = "192.168.2.10" }]
    }
    check = {
      "nios.name" = "{{random}}.{{random3}}.com"
    }
  }

  step {
    nios {
      name      = "{{random2}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv4addrs = [{ ipv4addr = "192.168.2.10" }]
    }
    check = {
      "nios.name" = "{{random2}}.{{random3}}.com"
    }
  }

}

case "network_view" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv4addrs = [{ ipv4addr = "192.168.2.11" }]
    }
    check = {
      "nios.network_view" = "default"
    }
  }

}

case "rrset_order" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name        = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view        = infoblox_zone_auth.test.nios.view
      ipv4addrs   = [{ ipv4addr = "192.168.2.12" }]
      rrset_order = "cyclic"
    }
    check = {
      "nios.rrset_order" = "cyclic"
    }
  }

  step {
    nios {
      name        = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view        = infoblox_zone_auth.test.nios.view
      ipv4addrs   = [{ ipv4addr = "192.168.2.12" }]
      rrset_order = "random"
    }
    check = {
      "nios.rrset_order" = "random"
    }
  }

}

case "snmp3_credential" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random7}}.com"
    }
  }
  PREREQ

  # Case 1 ({{random}}): create -> update both passwords -> revert both passwords.
  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
      snmp3_credential = {
        user                    = "user1"
        authentication_protocol = "SHA"
        authentication_password = "authPass"
        privacy_protocol        = "AES"
        privacy_password        = "privPass"
      }
    }
    check = {
      "nios.snmp3_credential.user"                    = "user1"
      "nios.snmp3_credential.authentication_protocol" = "SHA"
      "nios.snmp3_credential.privacy_protocol"        = "AES"
    }
  }

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
      snmp3_credential = {
        user                    = "user1"
        authentication_protocol = "SHA"
        authentication_password = "authPass123"
        privacy_protocol        = "AES"
        privacy_password        = "privPass123"
      }
    }
    check = {
      "nios.snmp3_credential.user"                    = "user1"
      "nios.snmp3_credential.authentication_protocol" = "SHA"
      "nios.snmp3_credential.privacy_protocol"        = "AES"
    }
  }

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
      snmp3_credential = {
        user                    = "user1"
        authentication_protocol = "SHA"
        authentication_password = "authPass"
        privacy_protocol        = "AES"
        privacy_password        = "privPass"
      }
    }
    check = {
      "nios.snmp3_credential.user"                    = "user1"
      "nios.snmp3_credential.authentication_protocol" = "SHA"
      "nios.snmp3_credential.privacy_protocol"        = "AES"
    }
  }

  # Case 2 ({{random2}}): create -> update only authentication_password.
  step {
    nios {
      name      = "{{random2}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
      snmp3_credential = {
        user                    = "user1"
        authentication_protocol = "SHA"
        authentication_password = "authPass"
        privacy_protocol        = "AES"
        privacy_password        = "privPass"
      }
    }
    check = {
      "nios.snmp3_credential.user"                    = "user1"
      "nios.snmp3_credential.authentication_protocol" = "SHA"
      "nios.snmp3_credential.privacy_protocol"        = "AES"
    }
  }

  step {
    nios {
      name      = "{{random2}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
      snmp3_credential = {
        user                    = "user1"
        authentication_protocol = "SHA"
        authentication_password = "authPass123"
        privacy_protocol        = "AES"
        privacy_password        = "privPass"
      }
    }
    check = {
      "nios.snmp3_credential.user"                    = "user1"
      "nios.snmp3_credential.authentication_protocol" = "SHA"
      "nios.snmp3_credential.privacy_protocol"        = "AES"
    }
  }

  # Case 3 ({{random3}}): create -> update only privacy_password.
  step {
    nios {
      name      = "{{random3}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
      snmp3_credential = {
        user                    = "user1"
        authentication_protocol = "SHA"
        authentication_password = "authPass"
        privacy_protocol        = "AES"
        privacy_password        = "privPass"
      }
    }
    check = {
      "nios.snmp3_credential.user"                    = "user1"
      "nios.snmp3_credential.authentication_protocol" = "SHA"
      "nios.snmp3_credential.privacy_protocol"        = "AES"
    }
  }

  step {
    nios {
      name      = "{{random3}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
      snmp3_credential = {
        user                    = "user1"
        authentication_protocol = "SHA"
        authentication_password = "authPass"
        privacy_protocol        = "AES"
        privacy_password        = "privPass123"
      }
    }
    check = {
      "nios.snmp3_credential.user"                    = "user1"
      "nios.snmp3_credential.authentication_protocol" = "SHA"
      "nios.snmp3_credential.privacy_protocol"        = "AES"
    }
  }

  # Case 4 ({{random4}}): create without snmp3_credential -> add it.
  step {
    nios {
      name      = "{{random4}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
    }
  }

  step {
    nios {
      name      = "{{random4}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
      snmp3_credential = {
        user                    = "user1"
        authentication_protocol = "SHA"
        authentication_password = "authPass123"
        privacy_protocol        = "AES"
        privacy_password        = "privPass123"
      }
    }
    check = {
      "nios.snmp3_credential.user"                    = "user1"
      "nios.snmp3_credential.authentication_protocol" = "SHA"
      "nios.snmp3_credential.privacy_protocol"        = "AES"
    }
  }

  # Case 5 ({{random5}}): create with snmp3_credential -> remove it.
  step {
    nios {
      name      = "{{random5}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
      snmp3_credential = {
        user                    = "user1"
        authentication_protocol = "SHA"
        authentication_password = "authPass123"
        privacy_protocol        = "AES"
        privacy_password        = "privPass123"
      }
    }
    check = {
      "nios.snmp3_credential.user"                    = "user1"
      "nios.snmp3_credential.authentication_protocol" = "SHA"
      "nios.snmp3_credential.privacy_protocol"        = "AES"
    }
  }

  step {
    nios {
      name      = "{{random5}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
    }
  }

  # Case 6 ({{random6}}): create -> update non-secret field (user).
  step {
    nios {
      name      = "{{random6}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
      snmp3_credential = {
        user                    = "user1"
        authentication_protocol = "SHA"
        authentication_password = "authPass"
        privacy_protocol        = "AES"
        privacy_password        = "privPass"
      }
    }
    check = {
      "nios.snmp3_credential.user"                    = "user1"
      "nios.snmp3_credential.authentication_protocol" = "SHA"
      "nios.snmp3_credential.privacy_protocol"        = "AES"
    }
  }

  step {
    nios {
      name      = "{{random6}}.$${infoblox_zone_auth.test.nios.fqdn}"
      ipv4addrs = [{ ipv4addr = "192.168.1.10" }]
      snmp3_credential = {
        user                    = "user2"
        authentication_protocol = "SHA"
        authentication_password = "authPass"
        privacy_protocol        = "AES"
        privacy_password        = "privPass"
      }
    }
    check = {
      "nios.snmp3_credential.user"                    = "user2"
      "nios.snmp3_credential.authentication_protocol" = "SHA"
      "nios.snmp3_credential.privacy_protocol"        = "AES"
    }
  }

}

case "snmp_credential" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name            = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view            = infoblox_zone_auth.test.nios.view
      ipv4addrs       = [{ ipv4addr = "192.168.2.30" }]
      snmp_credential = { community_string = "COMMUNITY_STRING", comment = "SNMP Credential Comment", credential_group = "default" }
    }
    check = {
      "nios.snmp_credential.community_string" = "COMMUNITY_STRING"
      "nios.snmp_credential.comment"          = "SNMP Credential Comment"
      "nios.snmp_credential.credential_group" = "default"
    }
  }

  step {
    nios {
      name            = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view            = infoblox_zone_auth.test.nios.view
      ipv4addrs       = [{ ipv4addr = "192.168.2.30" }]
      snmp_credential = { community_string = "COMMUNITY_STRING_UPDATED", comment = "SNMP Credential Comment Updated", credential_group = "default" }
    }
    check = {
      "nios.snmp_credential.community_string" = "COMMUNITY_STRING_UPDATED"
      "nios.snmp_credential.comment"          = "SNMP Credential Comment Updated"
      "nios.snmp_credential.credential_group" = "default"
    }
  }

}

case "ttl" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv4addrs = [{ ipv4addr = "192.168.2.13" }]
      ttl       = 10
    }
    check = {
      "nios.ttl" = "10"
    }
  }

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv4addrs = [{ ipv4addr = "192.168.2.13" }]
      ttl       = 0
    }
    check = {
      "nios.ttl" = "0"
    }
  }

  # Removing ttl restores the inherited value: plans null and sends use_ttl = false.
  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv4addrs = [{ ipv4addr = "192.168.2.13" }]
    }
    check_absent = ["nios.ttl"]
  }

}

case "use_dns_ea_inheritance" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name                   = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view                   = infoblox_zone_auth.test.nios.view
      ipv4addrs              = [{ ipv4addr = "192.168.2.14" }]
      use_dns_ea_inheritance = true
    }
    check = {
      "nios.use_dns_ea_inheritance" = "true"
    }
  }

  step {
    nios {
      name                   = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view                   = infoblox_zone_auth.test.nios.view
      ipv4addrs              = [{ ipv4addr = "192.168.2.14" }]
      use_dns_ea_inheritance = false
    }
    check = {
      "nios.use_dns_ea_inheritance" = "false"
    }
  }

}

case "view" {
  backend  = "nios"
  parallel = true

  prerequisites_hcl = <<-PREREQ
  resource "infoblox_zone_auth" "test" {
    nios = {
      fqdn = "{{random2}}.com"
    }
  }
  PREREQ

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv4addrs = [{ ipv4addr = "192.168.2.16" }]
    }
    check = {
      "nios.view" = "default"
    }
  }

  step {
    nios {
      name      = "{{random}}.$${infoblox_zone_auth.test.nios.fqdn}"
      view      = infoblox_zone_auth.test.nios.view
      ipv4addrs = [{ ipv4addr = "192.168.2.16" }]
    }
    check = {
      "nios.view" = "default"
    }
  }

}
