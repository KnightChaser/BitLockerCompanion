import {
  FluentProvider,
  webLightTheme,
  Title2,
  Body1,
  Card,
  makeStyles,
  tokens,
} from '@fluentui/react-components'
import { ShieldLockRegular } from '@fluentui/react-icons'

const useStyles = makeStyles({
  root: {
    minHeight: '100vh',
    backgroundColor: tokens.colorNeutralBackground2,
    padding: tokens.spacingHorizontalXL,
    boxSizing: 'border-box',
    fontFamily: '"Segoe UI Variable", "Segoe UI", system-ui, sans-serif',
  },
  card: {
    maxWidth: '520px',
    borderRadius: '8px',
    padding: tokens.spacingHorizontalL,
  },
  header: {
    display: 'flex',
    alignItems: 'center',
    gap: tokens.spacingHorizontalM,
    marginBottom: tokens.spacingVerticalS,
  },
})

export default function App() {
  const styles = useStyles()

  return (
    <FluentProvider theme={webLightTheme} className={styles.root}>
      <Card className={styles.card}>
        <div className={styles.header}>
          <ShieldLockRegular fontSize={28} />
          <Title2>BitLocker Companion</Title2>
        </div>
        <Body1>Toolchain &amp; feasibility baseline (Task 01)</Body1>
      </Card>
    </FluentProvider>
  )
}
