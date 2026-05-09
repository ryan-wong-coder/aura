package access

// DefaultSchema is the first Aura authorization schema for tenant-scoped office modules.
const DefaultSchema = `
definition user {}

definition tenant {
  relation owner: user
  relation admin: user
  relation member: user

  permission manage = owner + admin
  permission view = owner + admin + member
}

definition organization {
  relation tenant: tenant
  relation manager: user
  relation member: user

  permission manage = tenant->manage + manager
  permission view = manage + tenant->view + member
}

definition user_profile {
  relation tenant: tenant
  relation self: user
  relation manager: user

  permission manage = tenant->manage + manager
  permission view = manage + self
}

definition conversation {
  relation tenant: tenant
  relation owner: user
  relation participant: user

  permission manage = tenant->manage + owner
  permission post = manage + participant
  permission view = post + tenant->view
}

definition document {
  relation tenant: tenant
  relation owner: user
  relation editor: user
  relation viewer: user

  permission manage = tenant->manage + owner
  permission edit = manage + editor
  permission view = edit + viewer + tenant->view
}

definition workflow {
  relation tenant: tenant
  relation owner: user
  relation operator: user
  relation viewer: user

  permission manage = tenant->manage + owner
  permission run = manage + operator
  permission view = run + viewer + tenant->view
}

definition meeting {
  relation tenant: tenant
  relation organizer: user
  relation participant: user

  permission manage = tenant->manage + organizer
  permission join = manage + participant
  permission view = join + tenant->view
}
`
