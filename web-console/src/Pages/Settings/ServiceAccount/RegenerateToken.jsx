import { Alert, Button, ClipboardCopy, Modal, ModalVariant } from "@patternfly/react-core"
import React, { useState } from "react"
import { useTranslation } from "react-i18next"
import TokenBarcode from "../../../Components/DataDisplay/TokenBarcode"
import { CommonDialog } from "../../../Components/Dialog/Dialog"
import { api } from "../../../Service/Api"

// Replaces the account token and shows the new secret once. The previous
// secret is destroyed on the server and is not kept in this component after
// the dialog closes.
const RegenerateToken = ({ id }) => {
  const { t } = useTranslation()
  const [confirm, setConfirm] = useState(false)
  const [busy, setBusy] = useState(false)
  const [showToken, setShowToken] = useState(false)
  const [token, setToken] = useState("")
  const [isTokenGenerated, setIsTokenGenerated] = useState(false)
  const [showBarcode, setShowBarcode] = useState(false)

  const closeToken = () => {
    setShowToken(false)
    setToken("")
    setIsTokenGenerated(false)
    setShowBarcode(false)
  }

  const regenerate = () => {
    if (!id || busy) {
      return
    }
    setConfirm(false)
    setBusy(true)
    api.serviceAccount
      .regenerate({ id })
      .then((res) => {
        const next = res && res.data ? res.data.token : ""
        if (next) {
          setToken(next)
          setIsTokenGenerated(true)
        } else {
          setToken(t("service_account_not_generated"))
          setIsTokenGenerated(false)
        }
        setShowBarcode(false)
        setShowToken(true)
      })
      .catch(() => {})
      .then(() => {
        setBusy(false)
      })
  }

  return (
    <>
      <Button variant="secondary" isSmall isDisabled={!id || busy} onClick={() => setConfirm(true)}>
        {t("regenerate_token")}
      </Button>
      <CommonDialog
        dialogTitle="dialog.regenerate_token_heading"
        dialogMsg="dialog.regenerate_token_msg"
        show={confirm}
        onCloseFn={() => setConfirm(false)}
        onOkFn={regenerate}
        confirmBtnText="regenerate_token"
        variant="danger"
      />
      <Modal
        position="top"
        variant={ModalVariant.large}
        isOpen={showToken}
        aria-label="no_header_footer"
        aria-describedby="modal-no-header-description"
        onClose={closeToken}
        title={t("service_account_copy_title")}
      >
        <ClipboardCopy isReadOnly hoverTip={t("copy")} clickTip={t("copied")}>
          {token}
        </ClipboardCopy>
        <Alert
          style={{ marginTop: "10px" }}
          variant="warning"
          isInline
          title={t("service_account_copy_warning_msg")}
        />
        {isTokenGenerated ? (
          <div style={{ marginTop: "10px" }}>
            <Button variant="secondary" onClick={() => setShowBarcode((open) => !open)}>
              {t(showBarcode ? "hide_barcode" : "show_barcode")}
            </Button>
          </div>
        ) : null}
        {isTokenGenerated && showBarcode ? (
          <>
            <TokenBarcode value={token} />
            <Alert variant="info" isInline title={t("service_account_barcode_help")} />
          </>
        ) : null}
      </Modal>
    </>
  )
}

export default RegenerateToken
