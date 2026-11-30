import { Modal, ModalVariant } from "@patternfly/react-core"
import React from "react"
import { useTranslation } from "react-i18next"
import Editor from "../../Components/Editor/Editor"
import { DataType, FieldType } from "../../Constants/Form"

const EditSettings = ({ showEditSettings, dashboard, onCancel, /*onChange,*/ onSave, canManageShares, username, userId }) => {
  const { t } = useTranslation()

  const save = (data) => {
    // Saving settings on a dashboard that has no owner claims it for this user.
    // Widget saves do not come through here, so they do not claim it.
    if (canManageShares && username) {
      data.owner = username
      if (userId) {
        data.ownerId = userId
      }
    }
    onSave(data)
  }

  return (
    <Modal
      key="edit-settings"
      title={t("edit_dashboard_settings")}
      variant={ModalVariant.medium}
      position="top"
      isOpen={showEditSettings}
      onClose={onCancel}
      onEscapePress={onCancel}
    >
      <Editor
        key="editor"
        language="yaml"
        rootObject={dashboard}
        onChangeFunc={() => {}}
        onSaveFunc={save}
        minimapEnabled={false}
        onCancelFunc={onCancel}
        isWidthLimited={false}
        getFormItems={(rootObject) => getFormItems(rootObject, canManageShares, username)}
      />
    </Modal>
  )
}

export default EditSettings

// support functions

const getFormItems = (_rootObject, canManageShares, username) => {
  const items = [
    {
      label: "title",
      fieldId: "title",
      fieldType: FieldType.Text,
      dataType: DataType.String,
      value: "",
      isRequired: true,
      helperText: "",
      helperTextInvalid: "helper_text.invalid_title",
      validated: "default",
      validator: { isLength: { min: 2, max: 100 }, isNotEmpty: {} },
    },
    {
      label: "description",
      fieldId: "description",
      fieldType: FieldType.Text,
      dataType: DataType.String,
      value: "",
      isRequired: false,
    },
    {
      label: "favorite",
      fieldId: "favorite",
      fieldType: FieldType.Switch,
      dataType: DataType.Boolean,
      value: false,
    },
  ]

  if (canManageShares) {
    items.push({
      label: "share_with",
      fieldId: "shares",
      fieldType: FieldType.DashboardShares,
      dataType: DataType.ArrayObject,
      value: [],
      isRequired: false,
      rejectUsername: username || "",
      helperText: "share_with_help",
      helperTextInvalid: "share_with_invalid",
    })
  }

  return items
}
