import { Button, Checkbox, Grid, GridItem, TextInput } from "@patternfly/react-core"
import { MinusCircleIcon, PlusCircleIcon } from "@patternfly/react-icons"
import PropTypes from "prop-types"
import React from "react"
import { useTranslation } from "react-i18next"

// Usernames are typed. This form does not load or suggest accounts.
const DashboardSharesForm = ({ valuesList, onChange, rejectUsername, isDisabled }) => {
  const { t } = useTranslation()
  const items = Array.isArray(valuesList) ? valuesList : []
  const owner = (rejectUsername || "").trim()

  const update = (next) => {
    if (onChange) {
      onChange(next)
    }
  }

  const seen = {}
  items.forEach((item) => {
    const name = ((item && item.username) || "").trim()
    if (!name) {
      return
    }
    seen[name] = (seen[name] || 0) + 1
  })

  let filled = 0
  const rows = items.map((item, index) => {
    const username = (item && item.username) || ""
    const trimmed = username.trim()
    let overCap = false
    if (trimmed !== "") {
      filled += 1
      overCap = filled > 32
    }
    const duplicate = trimmed !== "" && seen[trimmed] > 1
    const ownName = owner !== "" && trimmed === owner
    const hasSpace = /\s/.test(trimmed)
    const invalid = duplicate || ownName || hasSpace || overCap

    return (
      <React.Fragment key={"share-" + index}>
        <GridItem span={7}>
          <TextInput
            id={"share-username-" + index}
            aria-label={t("username")}
            value={username}
            validated={invalid ? "error" : "default"}
            isDisabled={isDisabled}
            onChange={(value) => {
              const next = items.map((row, rowIndex) => {
                if (rowIndex !== index) {
                  return row
                }
                return { ...row, username: value }
              })
              update(next)
            }}
          />
        </GridItem>
        <GridItem span={3}>
          <Checkbox
            id={"share-write-" + index}
            label={t("share_write")}
            isChecked={!!(item && item.write)}
            isDisabled={isDisabled}
            onChange={(checked) => {
              const next = items.map((row, rowIndex) => {
                if (rowIndex !== index) {
                  return row
                }
                return { ...row, write: checked }
              })
              update(next)
            }}
          />
        </GridItem>
        <GridItem span={2}>
          <MinusCircleIcon
            className="btn-remove icon-btn"
            onClick={() => {
              if (isDisabled) {
                return
              }
              update(items.filter((_row, rowIndex) => rowIndex !== index))
            }}
          />
          {index === items.length - 1 ? (
            <PlusCircleIcon
              className="btn-add icon-btn"
              onClick={() => {
                if (isDisabled) {
                  return
                }
                update([...items, { username: "", write: false }])
              }}
            />
          ) : null}
        </GridItem>
      </React.Fragment>
    )
  })

  return (
    <Grid className="mc-key-value-map-items">
      {items.length === 0 ? (
        <GridItem span={12}>
          <Button
            variant="secondary"
            isDisabled={isDisabled}
            onClick={() => update([{ username: "", write: false }])}
          >
            {t("add_an_item")}
          </Button>
        </GridItem>
      ) : (
        rows
      )}
    </Grid>
  )
}

DashboardSharesForm.propTypes = {
  valuesList: PropTypes.array,
  onChange: PropTypes.func,
  rejectUsername: PropTypes.string,
  isDisabled: PropTypes.bool,
}

export default DashboardSharesForm
