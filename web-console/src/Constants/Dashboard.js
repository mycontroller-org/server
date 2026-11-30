// Phone screens use Mobile. The web console lists every other type, including
// older dashboards that omit type.
export const DashboardType = {
  Desktop: "desktop",
  Mobile: "mobile",
}

// Who the signed-in user is on one dashboard. Legacy is a dashboard saved
// before ownership, still visible to anyone whose policy allows it.
export const DashboardAccess = {
  None: "none",
  Legacy: "legacy",
  Owner: "owner",
  Write: "write",
  Read: "read",
}

// Both ids win over the username. A dashboard saved before ids existed still
// matches the username, until a save or a rename stores the id.
const sameDashboardPerson = (id, name, userId, username) => {
  const storedId = (id || "").trim()
  const callerId = (userId || "").trim()
  if (storedId !== "" && callerId !== "") {
    return storedId === callerId
  }
  const storedName = (name || "").trim()
  const callerName = (username || "").trim()
  return storedName !== "" && storedName === callerName
}

export const dashboardRole = (dashboard, username, userId) => {
  if (!dashboard || !dashboard.id) {
    return DashboardAccess.None
  }
  const owner = (dashboard.owner || "").trim()
  const ownerId = (dashboard.ownerId || "").trim()
  if (!owner && !ownerId) {
    return DashboardAccess.Legacy
  }
  if (sameDashboardPerson(ownerId, owner, userId, username)) {
    return DashboardAccess.Owner
  }
  const shares = dashboard.shares || []
  for (let index = 0; index < shares.length; index++) {
    const share = shares[index]
    if (share && sameDashboardPerson(share.userId, share.username, userId, username)) {
      return share.write ? DashboardAccess.Write : DashboardAccess.Read
    }
  }
  return DashboardAccess.None
}

export const canWriteDashboard = (dashboard, username, userId) => {
  const role = dashboardRole(dashboard, username, userId)
  return role === DashboardAccess.Legacy || role === DashboardAccess.Owner || role === DashboardAccess.Write
}

export const canDeleteDashboard = (dashboard, username, userId) => {
  const role = dashboardRole(dashboard, username, userId)
  return role === DashboardAccess.Legacy || role === DashboardAccess.Owner
}

export const GridBreakPoints = { lg: 1200, md: 996, sm: 768, xs: 480, xxs: 0 }
export const GridColumns = { lg: 100, md: 80, sm: 50, xs: 25, xxs: 10 }

export const WidgetTitleHeight = 34 // 34px

export const getWidgetWidth = (windowWidth, gridColumns) => {
  if (windowWidth > 1200) {
    return (windowWidth * (gridColumns / 100)).toFixed(0)
  } else if (windowWidth > 996) {
    return (windowWidth * (gridColumns / 80)).toFixed(0)
  } else if (windowWidth > 768) {
    return (windowWidth * (gridColumns / 50)).toFixed(0)
  } else if (windowWidth > 480) {
    return (windowWidth * (gridColumns / 25)).toFixed(0)
  } else {
    return (windowWidth * (gridColumns / 10)).toFixed(0)
  }
  // return windowWidth
}

export const getWidgetHeight = (windowHeight, gridHeight, showTitle = true) => {
  if (showTitle) {
    return (windowHeight * (gridHeight / 100)).toFixed(0) - WidgetTitleHeight
  }
  return (windowHeight * (gridHeight / 100)).toFixed(0)
}
