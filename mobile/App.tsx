import { Image as FaviconImage } from "expo-image";
import { locationMapImage, locationMapMarkers } from "./src/location-map";
import { locationMapWidth, locationMapHeight } from "./src/location-world";
import { StatusBar } from "expo-status-bar";
import * as SecureStore from "expo-secure-store";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  ActivityIndicator,
  AppState,
  AccessibilityInfo,
  BackHandler,
  findNodeHandle,
  Modal,
  type DimensionValue,
  type GestureResponderEvent,
  I18nManager,
  Image,
  Keyboard,
  Linking,
  Pressable,
  RefreshControl,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  type TextStyle,
  useWindowDimensions,
  View,
} from "react-native";
import { SafeAreaProvider, SafeAreaView } from "react-native-safe-area-context";
import { LoopAwareApiClient, LoopAwareApiError } from "./src/api";
import { useModalMenu } from "./src/modal-menu";
import { useAccountPhoto, useResourceImage } from "./src/avatar";
import { ThemeProvider, useTheme, palettes, type ThemeColors } from "./src/theme";
import { AuthController } from "./src/auth";
import { loadRuntimeConfig } from "./src/config";
import { compactText, formatCount, formatDate, formatDateTime, formatPercent, sentenceCase } from "./src/format";
import type {
  Account,
  DashboardTab,
  FeedbackMessage,
  LocationArea,
  LocationCounts,
  LocationDistribution,
  LocationEvidenceSource,
  LocationPoint,
  LocationRow,
  PortfolioTrafficDays,
  VisibleTrafficReport,
  SentryIssue,
  Site,
  SiteDashboard,
  Subscriber,
  TrafficInterval,
  VisitTrendPoint,
} from "./src/types";

const statisticsSyncIntervalMs = 30_000;
const statisticsMinWidthForColumns = 260;
const statisticsTotalGap = 8;
const statisticsTotalPadding = 8;
const statisticsTotalBorderWidth = 1;
const defaultStatisticsDays = 30;
const statisticsIntervals: Array<{ key: PortfolioTrafficDays; label: string; accessibilityLabel: string }> = [
  { key: defaultStatisticsDays, label: "30d", accessibilityLabel: "30 days" },
  { key: 7, label: "7d", accessibilityLabel: "7 days" },
  { key: 1, label: "1d", accessibilityLabel: "1 day" },
];
type StatisticsSort = { key: "visit_count" | "unique_visitor_count" | "site_name"; direction: "ascending" | "descending" };
type StatisticsPreferences = { days: PortfolioTrafficDays; sort: StatisticsSort };
const defaultStatisticsPreferences: StatisticsPreferences = {
  days: defaultStatisticsDays,
  sort: { key: "visit_count", direction: "descending" },
};
const reportSiteNameCollator = new Intl.Collator(undefined, { sensitivity: "base" });
const selectedSiteStorageKey = "loopaware.mobile.selectedSiteId";
const dashboardTabs: Array<{ key: DashboardTab; label: string }> = [
  { key: "overview", label: "Overview" },
  { key: "feedback", label: "Feedback" },
  { key: "traffic", label: "Traffic" },
  { key: "subscribers", label: "Subscribers" },
  { key: "health", label: "Health" },
  { key: "sentry", label: "LA Sentry" },
  { key: "reports", label: "Reports" },
];
const trafficIntervals: Array<{ key: TrafficInterval; label: string }> = [
  { key: "all", label: "All" },
  { key: "30days", label: "30d" },
  { key: "7days", label: "7d" },
  { key: "1day", label: "1d" },
];
const mobileFeedbackSourceKind: FeedbackMessage["source_kind"] = "mobile_app";
const siteSelectorLabelSize = 12;
const siteFilterTextSize = 14;
const siteFilterLineHeight = 20;
const siteFilterVerticalPadding = 8;
const siteFilterTouchSize = 44;
const siteCardWidth = 184;
const siteCardGap = 10;
const siteScrollEdgeTolerance = 0.5;
type HeadingFocus = { requested: boolean; onFocused: () => void };
type TrafficMeasure = "unique_visitors" | "requests";
type StatItem = { label: string; value: string; detail?: string };
type OverviewStatItem = StatItem & { destination: DashboardTab; actionLabel: string };
type SitePickerProps = { apiClient: LoopAwareApiClient; sites: Site[]; selectedSiteId: string | null; onSelectSite: (site: Site) => void };

export default function App() {
  return <ThemeProvider><AppContent /></ThemeProvider>;
}

function AppContent() {
  const { styles, colors } = useAppStyles();
  const theme = useTheme();
  const [screen, setScreen] = useState<"dashboard" | "settings" | "statistics">("dashboard");
  useEffect(() => {
    if (screen === "dashboard") return;
    const subscription = BackHandler.addEventListener("hardwareBackPress", () => { setScreen("dashboard"); return true; });
    return () => subscription.remove();
  }, [screen]);
  const runtimeConfig = useMemo(() => loadRuntimeConfig(), []);
  const apiClient = useMemo(() => new LoopAwareApiClient(runtimeConfig), [runtimeConfig]);
  const authController = useMemo(() => new AuthController(apiClient), [apiClient]);
  const [status, setStatus] = useState<"checking" | "signedOut" | "signedIn">("checking");
  const [account, setAccount] = useState<Account | null>(null);
  const [sites, setSites] = useState<Site[] | null>(null);
  const [selectedSiteId, setSelectedSiteId] = useState<string | null>(null);
  const [siteDashboard, setSiteDashboard] = useState<SiteDashboard | null>(null);
  const [activeTab, setActiveTab] = useState<DashboardTab>("overview");
  const [overviewDestination, setOverviewDestination] = useState<DashboardTab | null>(null);
  const dashboardScroll = useRef<ScrollView>(null);
  const tabBarTop = useRef(0);
  const openOverviewTab = (tab: DashboardTab) => {
    Keyboard.dismiss();
    setActiveTab(tab);
    setOverviewDestination(tab);
    dashboardScroll.current?.scrollTo({ y: tabBarTop.current, animated: false });
  };
  const [trafficInterval, setTrafficInterval] = useState<TrafficInterval>("30days");
  const [statisticsView, setStatisticsView] = useState<(StatisticsPreferences & { accountEmail: string }) | null>(null);
  const statisticsPreferences = statisticsView && statisticsView.accountEmail === account?.email ? statisticsView : defaultStatisticsPreferences;
  const updateStatisticsPreferences = (changes: (preferences: StatisticsPreferences) => Partial<StatisticsPreferences>) => {
    const accountEmail = account!.email;
    setStatisticsView(current => {
      const preferences = current?.accountEmail === accountEmail ? current : defaultStatisticsPreferences;
      return { ...preferences, ...changes(preferences), accountEmail };
    });
  };
  const selectStatisticsSort = (key: StatisticsSort["key"]) => {
    updateStatisticsPreferences(({ sort }) => {
      const ascending = sort.key === key ? sort.direction === "descending" : key === "site_name";
      return { sort: { key, direction: ascending ? "ascending" : "descending" } };
    });
  };
  const [busy, setBusy] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const dashboardLoadVersion = useRef(0);
  const authenticatedLoadVersion = useRef(0);
  const signInAttemptVersion = useRef(0);

  const loadSiteData = useCallback(
    async (site: Site, interval: TrafficInterval) => {
      const requestVersion = dashboardLoadVersion.current + 1;
      dashboardLoadVersion.current = requestVersion;
      setBusy(true);
      setErrorMessage(null);
      try {
        const dashboard = await apiClient.siteDashboard(site, interval);
        if (requestVersion !== dashboardLoadVersion.current) {
          return;
        }
        setSiteDashboard(dashboard);
      } catch (error) {
        if (requestVersion !== dashboardLoadVersion.current) {
          return;
        }
        setErrorMessage(errorToMessage(error));
      } finally {
        if (requestVersion === dashboardLoadVersion.current) {
          setBusy(false);
        }
      }
    },
    [apiClient],
  );

  const loadAuthenticatedState = useCallback(
    async (mode: "restore" | "current", preferredSiteId: string | null, interval: TrafficInterval) => {
      const requestVersion = dashboardLoadVersion.current + 1;
      dashboardLoadVersion.current = requestVersion;
      const accountRequestVersion = authenticatedLoadVersion.current + 1;
      authenticatedLoadVersion.current = accountRequestVersion;
      setBusy(true);
      setErrorMessage(null);
      try {
        const currentAccount = mode === "restore" ? await authController.restore() : await apiClient.me();
        if (accountRequestVersion !== authenticatedLoadVersion.current) {
          return;
        }
        if (!currentAccount) {
          setStatus("signedOut");
          setAccount(null);
          setStatisticsView(null);
          setSites(null);
          setSelectedSiteId(null);
          setSiteDashboard(null);
          return;
        }
        setAccount(currentAccount);
        setStatus("signedIn");

        async function loadSites() {
          try {
            const [sitesResponse, persistedSiteId] = await Promise.all([
              apiClient.sites(),
              SecureStore.getItemAsync(selectedSiteStorageKey).catch(() => null),
            ]);
            if (requestVersion !== dashboardLoadVersion.current) {
              return;
            }
            const nextSelectedSiteId = resolveSelectedSiteId(sitesResponse.sites, preferredSiteId, persistedSiteId);
            const selectedSite = sitesResponse.sites.find((site) => site.id === nextSelectedSiteId) || null;
            setSites(sitesResponse.sites);
            setSelectedSiteId(nextSelectedSiteId);
            setSiteDashboard(null);
            const nextSiteDashboard = selectedSite ? await apiClient.siteDashboard(selectedSite, interval) : null;
            if (requestVersion === dashboardLoadVersion.current) {
              setSiteDashboard(nextSiteDashboard);
            }
          } catch (error) {
            if (requestVersion === dashboardLoadVersion.current) {
              setErrorMessage(errorToMessage(error));
            }
          }
        }

        await loadSites();
      } catch (error) {
        if (accountRequestVersion === authenticatedLoadVersion.current) {
          setStatus((currentStatus) => (currentStatus === "checking" ? "signedOut" : currentStatus));
          setErrorMessage(errorToMessage(error));
        }
      } finally {
        if (requestVersion === dashboardLoadVersion.current) {
          setBusy(false);
        }
        if (accountRequestVersion === authenticatedLoadVersion.current) {
          setRefreshing(false);
        }
      }
    },
    [apiClient, authController],
  );

  useEffect(() => {
    void loadAuthenticatedState("restore", null, "30days");
  }, [loadAuthenticatedState]);

  const selectedSite = useMemo(() => sites?.find((site) => site.id === selectedSiteId) || null, [selectedSiteId, sites]);
  const selectedSiteDashboard = useMemo(() => {
    if (!siteDashboard || siteDashboard.stats.site_id !== selectedSiteId || siteDashboard.stats.interval !== trafficInterval) {
      return null;
    }
    return siteDashboard;
  }, [selectedSiteId, siteDashboard, trafficInterval]);

  const handleSignIn = useCallback(async () => {
    const attemptVersion = ++signInAttemptVersion.current;
    setBusy(true);
    setErrorMessage(null);
    try {
      const currentAccount = await authController.signIn();
      if (attemptVersion !== signInAttemptVersion.current) {
        return;
      }
      setAccount(currentAccount);
      setStatus("signedIn");
      await loadAuthenticatedState("current", null, trafficInterval);
    } catch (error) {
      if (attemptVersion === signInAttemptVersion.current) {
        setStatus("signedOut");
        setErrorMessage(errorToMessage(error));
      }
    } finally {
      if (attemptVersion === signInAttemptVersion.current) {
        setBusy(false);
      }
    }
  }, [authController, loadAuthenticatedState, trafficInterval]);

  const handleSignOut = useCallback(async () => {
    setBusy(true);
    setErrorMessage(null);
    dashboardLoadVersion.current += 1;
    authenticatedLoadVersion.current += 1;
    signInAttemptVersion.current += 1;
    try {
      await authController.signOut();
      setAccount(null);
      setStatisticsView(null);
      setSites(null);
      setSelectedSiteId(null);
      setSiteDashboard(null);
      setStatus("signedOut");
      setScreen("dashboard");
    } catch (error) {
      setErrorMessage(`Could not sign out. ${errorToMessage(error)}`);
    } finally {
      setBusy(false);
      setRefreshing(false);
    }
  }, [authController]);

  const handleSelectSite = useCallback(
    async (site: Site) => {
      setSelectedSiteId(site.id);
      await SecureStore.setItemAsync(selectedSiteStorageKey, site.id).catch(() => undefined);
      await loadSiteData(site, trafficInterval);
    },
    [loadSiteData, trafficInterval],
  );

  const handleSelectInterval = useCallback(
    async (interval: TrafficInterval) => {
      setTrafficInterval(interval);
      if (selectedSite) {
        await loadSiteData(selectedSite, interval);
      }
    },
    [loadSiteData, selectedSite],
  );

  const handleRefresh = useCallback(async () => {
    setRefreshing(true);
    await loadAuthenticatedState("current", selectedSiteId, trafficInterval);
  }, [loadAuthenticatedState, selectedSiteId, trafficInterval]);

  if (status === "checking" || theme.loading) {
    return (
      <SafeAreaProvider>
        <SafeAreaView style={styles.loadingScreen}>
          <StatusBar style={theme.appearance === "dark" ? "light" : "dark"} />
          <ActivityIndicator size="large" color={colors.teal} />
          <Text style={styles.loadingText}>Loading LoopAware</Text>
        </SafeAreaView>
      </SafeAreaProvider>
    );
  }

  return (
    <SafeAreaProvider>
      <SafeAreaView style={styles.safeArea}>
        <StatusBar style={theme.appearance === "dark" ? "light" : "dark"} />
        {status === "signedOut" ? (
          <SignedOutScreen busy={busy} errorMessage={errorMessage ?? theme.error} onSignIn={handleSignIn} runtimeHost={runtimeConfig.apiBaseUrl} />
        ) : screen === "settings" ? (
          <SettingsScreen account={account!} sites={sites} busy={busy} errorMessage={errorMessage}
            onBack={() => setScreen("dashboard")} onSignOut={handleSignOut} />
        ) : screen === "statistics" ? (
          <StatisticsScreen key={account!.email} apiClient={apiClient} days={statisticsPreferences.days} sort={statisticsPreferences.sort}
            onDaysChange={days => updateStatisticsPreferences(() => ({ days }))}
            onSortSelect={selectStatisticsSort}
            header={<Header account={account!} apiClient={apiClient} screen="statistics"
              onStatistics={() => setScreen("dashboard")} onSettings={() => {
                setScreen("settings");
                void loadAuthenticatedState("current", selectedSiteId, trafficInterval);
              }} />}
            onSelectSite={site => {
              setSites(current => current?.some(value => value.id === site.id) ? current.map(value => value.id === site.id ? site : value) : [...(current ?? []), site]);
              setScreen("dashboard");
              setActiveTab("overview");
              setOverviewDestination(null);
              setSiteDashboard(null);
              void handleSelectSite(site);
            }} />
        ) : (
          <ScrollView
            ref={dashboardScroll}
            contentContainerStyle={styles.scrollContent}
            keyboardShouldPersistTaps="handled"
            keyboardDismissMode="on-drag"
            automaticallyAdjustKeyboardInsets
            refreshControl={<RefreshControl refreshing={refreshing} onRefresh={handleRefresh} tintColor={colors.teal} />}
          >
            <Header account={account!} apiClient={apiClient} screen="dashboard" onStatistics={() => { Keyboard.dismiss(); setScreen("statistics"); }} onSettings={() => {
              setScreen("settings");
              void loadAuthenticatedState("current", selectedSiteId, trafficInterval);
            }} />
            {errorMessage ? <StatusBanner message={errorMessage} /> : null}
            {theme.error ? <StatusBanner message={theme.error} /> : null}
            {sites ? <SitesRail key={account!.email} apiClient={apiClient} sites={sites} selectedSiteId={selectedSiteId} onSelectSite={handleSelectSite} /> : null}
            {selectedSite ? (
              selectedSiteDashboard ? (
                <>
                  <View onLayout={event => { tabBarTop.current = event.nativeEvent.layout.y; }}>
                    <TabBar activeTab={activeTab} onChange={tab => { setOverviewDestination(null); setActiveTab(tab); }} />
                  </View>
                  {busy ? <InlineLoading /> : null}
                  <DashboardTabContent
                    activeTab={activeTab}
                    interval={trafficInterval}
                    onIntervalChange={handleSelectInterval}
                    site={selectedSite}
                    siteDashboard={selectedSiteDashboard}
                    onNavigate={openOverviewTab}
                    headingFocus={{ requested: overviewDestination === activeTab, onFocused: () => setOverviewDestination(null) }}
                  />
                </>
              ) : busy ? (
                <InlineLoading />
              ) : (
                <EmptyState title="Site unavailable" detail="This site's dashboard data could not be loaded." />
              )
            ) : sites === null ? (
              busy ? <InlineLoading /> : <EmptyState title="Sites unavailable" detail="Your sites could not be loaded." />
            ) : (
              <EmptyState title="No sites" detail="Visible sites will appear here after the web dashboard has data for this account." />
            )}
          </ScrollView>
        )}
      </SafeAreaView>
    </SafeAreaProvider>
  );
}

function SignedOutScreen(props: { busy: boolean; errorMessage: string | null; onSignIn: () => void; runtimeHost: string }) {
  const { styles, colors } = useAppStyles();
  return (
    <View style={styles.signedOutScreen}>
      <View style={styles.brandRow}>
        <Image source={require("./assets/icon.png")} style={styles.brandIcon} />
        <View>
          <Text style={styles.brandName}>LoopAware</Text>
          <Text style={styles.brandSubtle}>{props.runtimeHost.replace(/^https?:\/\//, "")}</Text>
        </View>
      </View>
      <View style={styles.signInPanel}>
        <Text style={styles.signInTitle}>Operator dashboard</Text>
        <Text style={styles.signInCopy}>Sign in with the Google account you use on LoopAware web.</Text>
        {props.errorMessage ? <StatusBanner message={props.errorMessage} /> : null}
        <PrimaryButton label={props.busy ? "Opening Google" : "Sign in with Google"} disabled={props.busy} onPress={props.onSignIn} />
      </View>
    </View>
  );
}

function focusNative(element: View | Text | null) {
  if (!element) return;
  const tag = findNodeHandle(element);
  if (tag !== null) AccessibilityInfo.setAccessibilityFocus(tag);
}

function Header(props: { account: Account; apiClient: LoopAwareApiClient; onSettings: () => void; onStatistics: () => void; screen: "dashboard" | "statistics" }) {
  const { styles, colors } = useAppStyles();
  const avatar = useRef<View>(null);
  const menuItem = useRef<View>(null);
  const menu = useModalMenu<"avatar" | "settings">(destination => {
    if (destination === "settings") props.onSettings();
    else focusNative(avatar.current);
  });
  return (
    <View style={styles.header}>
      <View style={styles.brandRowCompact}>
        <Image source={require("./assets/icon.png")} style={styles.headerIcon} />
        <Text style={styles.headerTitle} numberOfLines={1} adjustsFontSizeToFit minimumFontScale={0.7}>LoopAware</Text>
      </View>
      <View style={styles.headerActions}>
      <Pressable accessibilityRole="button" accessibilityLabel={props.screen === "statistics" ? "Dashboard" : "Statistics"}
        accessibilityHint={props.screen === "statistics" ? "View the selected site dashboard" : "View reports across all accessible sites"}
        style={styles.statisticsButton} onPress={props.onStatistics}>
        {props.screen === "statistics" ? <FaviconImage source={require("./assets/bootstrap-house.svg")} style={{ width: 26, height: 26 }} tintColor={colors.tealDark} contentFit="contain" accessible={false} /> :
          <View style={styles.statisticsIcon} accessibilityElementsHidden importantForAccessibility="no-hide-descendants">
            {[10, 22, 16].map((height, index) => <View key={index} style={[styles.statisticsBar, { height }]} />)}
          </View>}
      </Pressable>
      <Pressable ref={avatar} accessibilityRole="button" accessibilityLabel="Account menu"
        accessibilityHint="Open account options" accessibilityState={{ expanded: menu.visible }}
        style={styles.avatar} onPress={menu.open}>
        <AccountAvatar key={`${props.account.email}:${props.account.avatar?.url ?? ""}`} account={props.account} apiClient={props.apiClient} />
      </Pressable>
      </View>
      <Modal visible={menu.visible} transparent animationType="none" onRequestClose={() => menu.close("avatar")}
        onShow={() => focusNative(menuItem.current)} onDismiss={menu.onDismiss}>
        <SafeAreaView style={styles.menuOverlay} accessibilityViewIsModal onAccessibilityEscape={() => menu.close("avatar")}>
          <Pressable accessibilityRole="button" accessibilityLabel="Close account menu" style={styles.menuBackdrop} onPress={() => menu.close("avatar")} />
          <View style={styles.accountMenu}>
            <Pressable ref={menuItem} accessibilityRole="button" style={styles.menuItem} onPress={() => menu.close("settings")}>
              <Text style={styles.secondaryButtonText}>Settings</Text>
            </Pressable>
          </View>
        </SafeAreaView>
      </Modal>
    </View>
  );
}

function SettingsScreen(props: { account: Account; sites: Site[] | null; busy: boolean; errorMessage: string | null; onBack: () => void; onSignOut: () => void }) {
  const { styles, colors } = useAppStyles();
  const theme = useTheme();
  const heading = useRef<Text>(null);
  const focused = useRef(false);
  return <ScrollView contentContainerStyle={styles.scrollContent} accessibilityLabel="Account settings">
    <Pressable accessibilityRole="button" accessibilityLabel="Close settings" onPress={props.onBack} style={styles.statisticsButton}>
      <Text style={styles.secondaryButtonText} accessibilityElementsHidden importantForAccessibility="no-hide-descendants">✕</Text>
    </Pressable>
    <Text ref={heading} accessibilityRole="header" style={styles.settingsTitle} onLayout={() => {
      if (!focused.current) { focused.current = true; focusNative(heading.current); }
    }}>Settings</Text>
    {props.errorMessage ? <StatusBanner message={props.errorMessage} /> : null}
    <Section title="Account">
      <Text style={styles.labelText}>Email</Text><Text selectable style={styles.valueText}>{props.account.email}</Text>
      <Text style={styles.labelText}>Account role</Text><Text style={styles.valueText}>{sentenceCase(props.account.role)}</Text>
    </Section>
    <Section title="Site access">
      {props.sites === null ? <Text style={styles.helperText}>{props.busy ? "Loading site roles" : "Site roles could not be loaded."}</Text>
        : props.sites.length ? props.sites.map(site => <View key={site.id} style={styles.settingsRole}>
          <Text style={styles.valueText}>{site.name}</Text><Text style={styles.helperText}>Site role: {sentenceCase(site.access_role)}</Text>
        </View>) : <Text style={styles.helperText}>No site access</Text>}
    </Section>
    <Section title="Appearance">
      <Text style={styles.helperText}>Choose a theme. System follows your device appearance.</Text>
      <View accessibilityRole="radiogroup" style={styles.themeChoices}>
        {(["light", "dark", "system"] as const).map(choice => <Pressable key={choice} accessibilityRole="radio"
          accessibilityLabel={sentenceCase(choice)} accessibilityState={{ selected: theme.preference === choice, checked: theme.preference === choice }}
          onPress={() => theme.select(choice)} style={[styles.themeChoice, theme.preference === choice && styles.themeChoiceSelected]}>
          <Text style={[styles.secondaryButtonText, theme.preference === choice && styles.themeChoiceTextSelected]}>{sentenceCase(choice)}</Text>
        </Pressable>)}
      </View>
      <Text accessibilityLiveRegion="polite" style={styles.helperText}>{theme.saving ? "Saving theme…" : theme.error ? theme.error : "Changes save automatically"}</Text>
    </Section>
    {props.busy ? <InlineLoading /> : null}
    <Pressable accessibilityRole="button" disabled={props.busy} style={[styles.secondaryButton, props.busy && styles.disabledButton]} onPress={props.onSignOut}>
      <Text style={styles.secondaryButtonText}>Sign out</Text>
    </Pressable>
  </ScrollView>;
}

function AccountAvatar(props: { account: Account; apiClient: LoopAwareApiClient }) {
  const photo = useAccountPhoto(props.account, props.apiClient);
  return <AvatarImage key={photo.status === "loaded" ? photo.generation : "unavailable"}
    email={props.account.email} uri={photo.status === "loaded" ? photo.uri : undefined} />;
}

function AvatarImage(props: { email: string; uri?: string }) {
  const { styles } = useAppStyles();
  const [imageState, setImageState] = useState<"loading" | "ready" | "unavailable">(props.uri ? "loading" : "unavailable");
  return (
    <View style={styles.avatarContent} pointerEvents="none" accessible={false}>
      {imageState !== "ready" ? <Text style={styles.avatarInitial}>{Array.from(props.email)[0].toUpperCase()}</Text> : null}
      {props.uri && imageState !== "unavailable" ? <Image source={{ uri: props.uri }}
        style={[styles.avatarImage, imageState !== "ready" && styles.avatarImageLoading]}
        accessible={false} onLoad={() => setImageState("ready")} onError={() => setImageState("unavailable")} /> : null}
    </View>
  );
}

function SitesRail(props: SitePickerProps) {
  const { styles, colors } = useAppStyles();
  const { fontScale } = useWindowDimensions();
  const [filterOpen, setFilterOpen] = useState(false);
  const [query, setQuery] = useState("");
  const searchInput = useRef<TextInput>(null);
  const searchButton = useRef<View>(null);
  const searchText = query.trim().toLowerCase();
  const matchingSites = props.sites.filter(site => site.name.toLowerCase().includes(searchText) || site.allowed_origin.toLowerCase().includes(searchText));
  const hiddenSelection = props.sites.find(site => site.id === props.selectedSiteId && !matchingSites.includes(site));
  const closeFilter = () => {
    setFilterOpen(false);
    setQuery("");
    Keyboard.dismiss();
    focusNative(searchButton.current);
  };
  if (!props.sites.length) {
    return null;
  }
  return (
    <View style={styles.sitesSection} onAccessibilityEscape={filterOpen ? closeFilter : undefined}>
      <View style={{ ...styles.sitesHeading, minHeight: Math.max(siteFilterTouchSize, Math.ceil(siteFilterLineHeight * fontScale) + siteFilterVerticalPadding * 2) + 2 }}>
        <Text style={styles.sectionLabel}>Sites</Text>
        {filterOpen ? <View style={styles.siteFilterField}>
          <TextInput ref={searchInput} accessibilityRole="search" accessibilityLabel="Filter sites" autoFocus
            value={query} onChangeText={setQuery} placeholder="Site name or domain" placeholderTextColor={colors.muted}
            autoCapitalize="none" autoCorrect={false} autoComplete="off" returnKeyType="search"
            onSubmitEditing={() => Keyboard.dismiss()} style={styles.siteFilterInput} />
          {query.length ? <Pressable accessibilityRole="button" accessibilityLabel="Clear site filter" style={styles.siteFilterButton}
            onPress={() => { setQuery(""); searchInput.current?.focus(); }}>
            <Text style={styles.siteFilterClear}>×</Text>
          </Pressable> : null}
        </View> : null}
        <Pressable ref={searchButton} accessibilityRole="button" accessibilityLabel="Find sites"
          accessibilityHint={filterOpen ? "Close the filter and show all sites" : "Filter sites by name or domain"}
          accessibilityState={{ expanded: filterOpen }} style={styles.siteFilterButton}
          onPress={() => filterOpen ? closeFilter() : setFilterOpen(true)}>
          <View style={styles.searchIcon} accessibilityElementsHidden importantForAccessibility="no-hide-descendants">
            <View style={styles.searchIconRing} />
            <View style={styles.searchIconHandle} />
          </View>
        </Pressable>
      </View>
      {matchingSites.length ? <SiteCardStrip {...props} sites={matchingSites} /> : <EmptyInline text="No sites match your filter." />}
      {hiddenSelection ? <Text style={styles.helperText} accessibilityLiveRegion="polite">{`Viewing ${hiddenSelection.name}`}</Text> : null}
    </View>
  );
}

function SiteCardStrip({ apiClient, sites, selectedSiteId, onSelectSite }: SitePickerProps) {
  const { styles } = useAppStyles();
  const { fontScale } = useWindowDimensions();
  const isRTL = I18nManager.isRTL;
  const scroll = useRef<ScrollView>(null);
  const offset = useRef<number | null>(null);
  const cardFrames = useRef(new Map<string, { x: number; width: number }>());
  const [viewportWidth, setViewportWidth] = useState(0);
  const [contentWidth, setContentWidth] = useState(0);
  const [canScrollLeft, setCanScrollLeft] = useState(false);
  const [canScrollRight, setCanScrollRight] = useState(false);
  const visibleSelectionId = sites.find(site => site.id === selectedSiteId)?.id;
  const preferredCardWidth = Math.round(siteCardWidth * Math.max(1, fontScale));
  const cardWidth = Math.min(preferredCardWidth, viewportWidth || siteCardWidth);
  const maxOffset = viewportWidth > 0 ? Math.max(0, contentWidth - viewportWidth) : 0;

  const updateIndicators = useCallback((x: number) => {
    const position = Math.max(0, Math.min(x, maxOffset));
    setCanScrollLeft(position > siteScrollEdgeTolerance);
    setCanScrollRight(maxOffset - position > siteScrollEdgeTolerance);
  }, [maxOffset]);

  const revealSelection = useCallback(() => {
    if (viewportWidth === 0 || contentWidth === 0) return;
    const current = offset.current ?? (isRTL ? maxOffset : 0);
    const frame = visibleSelectionId === undefined ? undefined : cardFrames.current.get(visibleSelectionId);
    let target = frame ? Math.min(frame.x, Math.max(current, frame.x + frame.width - viewportWidth)) : current;
    target = Math.max(0, Math.min(target, maxOffset));
    if (target !== current || (frame && offset.current === null)) {
      scroll.current?.scrollTo({ x: target, animated: false });
      offset.current = target;
    }
    updateIndicators(target);
  }, [contentWidth, isRTL, maxOffset, updateIndicators, viewportWidth, visibleSelectionId]);
  useEffect(revealSelection, [revealSelection]);

  const leftChevron = canScrollLeft ? <View testID="site-strip-left" style={[styles.siteStripChevron, styles.siteStripChevronLeft]} /> : null;
  const rightChevron = canScrollRight ? <View testID="site-strip-right" style={[styles.siteStripChevron, styles.siteStripChevronRight]} /> : null;

  return (
    <View style={styles.siteStrip}>
      <View style={styles.siteStripGutter} pointerEvents="none" accessibilityElementsHidden importantForAccessibility="no-hide-descendants">
        {isRTL ? rightChevron : leftChevron}
      </View>
      <ScrollView ref={scroll} horizontal style={styles.siteStripScroll} contentContainerStyle={styles.siteStripCards}
        keyboardShouldPersistTaps="handled" showsHorizontalScrollIndicator={false} scrollEventThrottle={16}
        onLayout={event => setViewportWidth(event.nativeEvent.layout.width)}
        onContentSizeChange={setContentWidth}
        onScroll={event => {
          const x = event.nativeEvent.contentOffset.x;
          offset.current = x;
          updateIndicators(x);
        }}>
        {sites.map(site => {
          const selected = site.id === visibleSelectionId;
          const role = sentenceCase(site.access_role);
          return (
            <Pressable key={site.id} accessibilityRole="button" accessibilityLabel={site.name} accessibilityState={{ selected }}
              accessibilityValue={{ text: `${site.allowed_origin}, ${role}` }}
              onLayout={event => {
                const { x, width } = event.nativeEvent.layout;
                const previous = cardFrames.current.get(site.id);
                if (previous?.x === x && previous.width === width) return;
                cardFrames.current.set(site.id, { x, width });
                if (selected) revealSelection();
              }}
              style={[styles.siteChip, { width: cardWidth }, selected && styles.siteChipSelected]} onPress={() => { Keyboard.dismiss(); onSelectSite(site); }}>
              <SiteBadgeTitle key={`${site.id}:${site.favicon_url}`} site={site} selected={selected} apiClient={apiClient} />
              <Text style={styles.siteChipOrigin} numberOfLines={1}>{site.allowed_origin}</Text>
              <Text style={[styles.siteChipMeta, selected && styles.siteChipMetaSelected]}>{role}</Text>
            </Pressable>
          );
        })}
      </ScrollView>
      <View style={styles.siteStripGutter} pointerEvents="none" accessibilityElementsHidden importantForAccessibility="no-hide-descendants">
        {isRTL ? leftChevron : rightChevron}
      </View>
    </View>
  );
}

function SiteBadgeTitle(props: { site: Site; selected: boolean; apiClient: LoopAwareApiClient }) {
  const load = useCallback((signal: AbortSignal) => props.apiClient.siteFavicon(props.site, signal), [props.apiClient, props.site.id, props.site.favicon_url]);
  const image = useResourceImage(load);
  return <SiteBadgeImage key={image.status === "loaded" ? image.generation : "unavailable"}
    site={props.site} selected={props.selected} uri={image.status === "loaded" ? image.uri : undefined} />;
}

function SiteBadgeImage(props: { site: Site; selected: boolean; uri?: string }) {
  const { styles } = useAppStyles();
  const [failed, setFailed] = useState(false);
  const showIcon = Boolean(props.uri) && !failed;
  return <View>
    <Text style={[styles.siteChipTitle, props.selected && styles.siteChipTitleSelected, showIcon && styles.siteChipIconTitle]} numberOfLines={1}>{props.site.name}</Text>
    {showIcon ? <FaviconImage source={{ uri: props.uri }} style={styles.siteChipIcon} accessible={false}
      contentFit="contain" cachePolicy="none" transition={0} onError={() => setFailed(true)} /> : null}
  </View>;
}

function TabBar(props: { activeTab: DashboardTab; onChange: (tab: DashboardTab) => void }) {
  const { styles, colors } = useAppStyles();
  const scroll = useRef<ScrollView>(null);
  const viewport = useRef(0);
  const offset = useRef(0);
  const frames = useRef(new Map<DashboardTab, { x: number; width: number }>());
  const revealSelected = useCallback(() => {
    const frame = frames.current.get(props.activeTab);
    if (!frame || viewport.current === 0) return;
    const nextOffset = frame.x < offset.current ? frame.x
      : frame.x + frame.width > offset.current + viewport.current ? frame.x + frame.width - viewport.current : offset.current;
    if (nextOffset !== offset.current) {
      offset.current = nextOffset;
      scroll.current?.scrollTo({ x: nextOffset, animated: false });
    }
  }, [props.activeTab]);
  useEffect(revealSelected, [revealSelected]);
  return (
    <ScrollView ref={scroll} horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.tabBar}
      onLayout={event => { viewport.current = event.nativeEvent.layout.width; revealSelected(); }}
      onContentSizeChange={revealSelected} onScroll={event => { offset.current = event.nativeEvent.contentOffset.x; }} scrollEventThrottle={16}>
      {dashboardTabs.map((tab) => {
        const active = tab.key === props.activeTab;
        return (
          <Pressable key={tab.key} accessibilityRole="tab" accessibilityLabel={tab.label} accessibilityState={{ selected: active }}
            onLayout={event => { frames.current.set(tab.key, event.nativeEvent.layout); if (active) revealSelected(); }}
            style={[styles.tabButton, active && styles.tabButtonActive]} onPress={() => props.onChange(tab.key)}>
            <Text style={[styles.tabButtonText, active && styles.tabButtonTextActive]}>{tab.label}</Text>
          </Pressable>
        );
      })}
    </ScrollView>
  );
}

function DashboardTabContent(props: {
  activeTab: DashboardTab;
  interval: TrafficInterval;
  onIntervalChange: (interval: TrafficInterval) => void;
  site: Site;
  siteDashboard: SiteDashboard;
  onNavigate: (tab: DashboardTab) => void;
  headingFocus: HeadingFocus;
}) {
  const { styles, colors } = useAppStyles();
  switch (props.activeTab) {
    case "feedback":
      return <FeedbackSection messages={props.siteDashboard.messages} headingFocus={props.headingFocus} />;
    case "traffic":
      return <TrafficSection dashboard={props.siteDashboard} interval={props.interval} onIntervalChange={props.onIntervalChange} headingFocus={props.headingFocus} />;
    case "subscribers":
      return <SubscribersSection subscribers={props.siteDashboard.subscribers} headingFocus={props.headingFocus} />;
    case "health":
      return <HealthSection monitor={props.siteDashboard.healthMonitor} headingFocus={props.headingFocus} />;
    case "sentry":
      return <SentrySection issues={props.siteDashboard.sentryIssues} site={props.site} headingFocus={props.headingFocus} />;
    case "reports":
      return <ReportsSection siteDashboard={props.siteDashboard} site={props.site} />;
    case "overview":
    default:
      return <OverviewSection dashboard={props.siteDashboard} site={props.site} onNavigate={props.onNavigate} />;
  }
}

function OverviewSection(props: { dashboard: SiteDashboard; site: Site; onNavigate: (tab: DashboardTab) => void }) {
  const { styles, colors } = useAppStyles();
  return (
    <View style={styles.sectionStack}>
      <StatGrid
        onNavigate={props.onNavigate}
        items={[
          { destination: "feedback", actionLabel: "View feedback", label: "Feedback", value: formatCount(props.site.feedback_count), detail: `${formatCount(props.dashboard.messages.length)} loaded` },
          { destination: "subscribers", actionLabel: "View subscribers", label: "Subscribers", value: formatCount(props.site.subscriber_count), detail: `${formatCount(props.dashboard.subscribers.length)} loaded` },
          { destination: "traffic", actionLabel: "View traffic", label: props.site.traffic_profile === "detailed" ? "Unique visitors" : "Requests", value: formatCount(props.site.traffic_profile === "detailed" ? props.dashboard.stats.unique_visitor_count : props.dashboard.stats.visit_count), detail: props.site.traffic_profile === "detailed" ? `${formatCount(props.dashboard.stats.visit_count)} page views` : "Daily counts" },
          { destination: "health", actionLabel: "View health", label: "Health", value: sentenceCase(props.dashboard.healthMonitor?.status || "unknown"), detail: props.dashboard.healthMonitor?.enabled ? "Checks enabled" : "Checks off" },
          { destination: "sentry", actionLabel: "View Sentry", label: "Sentry", value: formatCount(props.dashboard.sentryIssues.length), detail: props.site.sentry_token_configured ? "Token configured" : "Token missing" },
        ]}
      />
      <Section title="Site settings">
        <InfoRow label="Owner" value={props.site.owner_email} />
        <InfoRow label="Widget origins" value={compactText(props.site.widget_allowed_origins || props.site.allowed_origin)} />
        <InfoRow label="Subscribe origins" value={compactText(props.site.subscribe_allowed_origins || props.site.allowed_origin)} />
        <InfoRow label="Traffic origins" value={compactText(props.site.traffic_allowed_origins || props.site.allowed_origin)} />
        <InfoRow label="Created" value={formatDate(props.site.created_at)} />
      </Section>
      <Section title="Native apps">
        {props.dashboard.mobileApps.length ? (
          props.dashboard.mobileApps.map((mobileApp) => (
            <ListItem
              key={mobileApp.id}
              title={mobileApp.display_name}
              meta={`${sentenceCase(mobileApp.platform)} · ${mobileApp.app_identifier}`}
              right={mobileApp.enabled ? "Enabled" : "Disabled"}
            />
          ))
        ) : (
          <EmptyInline text="No registered mobile feedback clients." />
        )}
      </Section>
      {props.site.access_role === "admin" ? (
        <Section title="Team">
          {props.dashboard.teamMembers.length ? (
            props.dashboard.teamMembers.map((member) => <ListItem key={member.id} title={member.email} meta={`Added ${formatDate(member.created_at)}`} />)
          ) : (
            <EmptyInline text="No team members assigned." />
          )}
        </Section>
      ) : null}
    </View>
  );
}

function TrafficSection(props: { dashboard: SiteDashboard; interval: TrafficInterval; onIntervalChange: (interval: TrafficInterval) => void; headingFocus: HeadingFocus }) {
  const { styles, colors } = useAppStyles();
  const { engagement, attribution, devices, locations } = props.dashboard;
  if (engagement === null || attribution === null || devices === null || locations === null) {
    return (
      <View style={styles.sectionStack}>
        <DashboardHeading title="Traffic" focus={props.headingFocus} />
        <SegmentedControl items={trafficIntervals} selectedKey={props.interval} onChange={props.onIntervalChange} />
        <StatGrid items={[{ label: "Accepted requests", value: formatCount(props.dashboard.stats.visit_count), detail: "Daily totals in UTC" }]} />
        <EmptyInline text="Unique visitors, individual visits, pages, devices, and locations are unavailable for daily counts." />
        <Section title="Daily counts"><TrendGraph trend={props.dashboard.trend.trend} measure="requests" /></Section>
      </View>
    );
  }
  return (
    <View style={styles.sectionStack}>
      <DashboardHeading title="Traffic" focus={props.headingFocus} />
      <SegmentedControl items={trafficIntervals} selectedKey={props.interval} onChange={props.onIntervalChange} />
      <StatGrid
        items={[
          { label: "Unique visitors", value: formatCount(props.dashboard.stats.unique_visitor_count), detail: "Distinct visitors in this window" },
          { label: "Page views", value: formatCount(props.dashboard.stats.visit_count), detail: "Includes repeat views" },
          { label: "Returning", value: formatPercent(engagement.returning_visitor_rate), detail: `${formatCount(engagement.returning_visitor_count)} returning visitors` },
          { label: "Pages/visitor", value: engagement.average_pages_per_visitor.toFixed(1), detail: `${formatCount(engagement.tracked_visitor_count)} tracked` },
        ]}
      />
      <Section title="Top pages">
        <Bars items={props.dashboard.stats.top_pages} labelFor={(item) => item.path || "/"} valueFor={(item) => item.unique_visitor_count} detailFor={item => `${formatCount(item.visit_count)} page views`} />
      </Section>
      <Section title="Attribution">
        <Bars items={attribution.sources} labelFor={(item) => item.value || "Direct"} valueFor={(item) => item.unique_visitor_count} detailFor={item => `${formatCount(item.visit_count)} page views`} />
      </Section>
      <Section title="Devices">
        <Bars items={devices.device_types} labelFor={(item) => sentenceCase(item.device_type)} valueFor={(item) => item.unique_visitor_count} detailFor={item => `${formatCount(item.visit_count)} page views`} />
      </Section>
      <Section title="Locations">
        <LocationBreakdown report={locations} />
      </Section>
      <Section title="Trend">
        <TrendGraph trend={props.dashboard.trend.trend} measure="unique_visitors" />
      </Section>
    </View>
  );
}

const locationMapTouchSize = 44;
const locationAttributionURL = "https://db-ip.com";
const locationAttributionLabel = "IP geolocation by DB-IP";
const locationSourceViewLabels: Record<LocationEvidenceSource, string> = {
  edge_geo: "edge", ip_geo: "IP-estimated", timezone: "time zone", locale: "browser language", network: "network", unknown: "unknown source",
};
type LocationSelection = { kind: "row" | "point"; id: string };

function isGeographicLocation({ source }: LocationRow): boolean {
  return source === "edge_geo" || source === "ip_geo" || source === "mixed_geo";
}

function locationRowIdentity(location: LocationRow): string {
  return isGeographicLocation(location) ? JSON.stringify(["area", location.country, location.region])
    : JSON.stringify([location.source, location.signal, location.label]);
}

function locationPointIdentity(point: LocationPoint): string {
  return JSON.stringify([point.latitude, point.longitude]);
}

function pointHasArea(point: LocationPoint, area: LocationArea): boolean {
  return point.areas.some(association => association.country === area.country && association.region === area.region);
}

function locationCountSummary(location: LocationCounts): string {
  return `${formatCount(location.unique_visitor_count)} unique visitors, ${formatCount(location.visit_count)} page views`;
}

function locationContextNote({ source }: LocationRow): string {
  if (source === "timezone") return "Browser time zone";
  if (source === "locale") return "Browser language region";
  return "";
}

function locationPointEvidence(point: LocationPoint): string {
  switch (point.source) {
    case "edge_geo": return `edge confidence ${point.confidence}`;
    case "ip_geo": return "IP estimate";
    case "mixed_geo": return `edge and IP estimate · edge confidence ${point.confidence}`;
  }
}

function locationRowDetail(location: LocationRow, point?: LocationPoint): string {
  if (point) return `${point.label} · ${locationPointEvidence(point)}`;
  switch (location.source) {
    case "edge_geo": return "Reported by the trusted edge.";
    case "ip_geo": return location.region ? "Region estimated from public IP." : "Country estimated from public IP.";
    case "mixed_geo": return "Based on trusted edge observations and public IP estimates.";
    case "timezone": return "Reported by the visitor’s browser.";
    case "locale": return "Region from the browser’s preferred language.";
    case "network": return "The visit came from a local or private network.";
    case "unknown":
      if (location.signal === "edge_country_unresolved") return "Trusted edge coordinates with an unresolved country.";
      if (location.signal === "timezone_unknown") return "Unrecognized browser time zone.";
      return "No geographic information was available.";
  }
}

function LocationAttribution() {
  const { styles } = useAppStyles();
  const [failed, setFailed] = useState(false);

  async function openCredit() {
    try {
      await Linking.openURL(locationAttributionURL);
      setFailed(false);
    } catch {
      setFailed(true);
    }
  }

  return <View>
    <Pressable accessibilityRole="link" onPress={() => void openCredit()} style={styles.locationAttributionLink}>
      <Text style={styles.locationAttribution}>{locationAttributionLabel}</Text>
    </Pressable>
    {failed ? <Text accessibilityRole="alert" style={styles.locationMetadata}>Could not open the DB-IP website.</Text> : null}
  </View>;
}

function LocationTableHeading({ title }: { title: string }) {
  const { styles } = useAppStyles();
  return <View style={[styles.locationColumns, styles.locationTableHeading]}>
    <Text accessibilityRole="header" style={[styles.locationNameColumn, styles.locationColumnLabel]}>{title}</Text>
    <Text style={[styles.locationCountColumn, styles.locationColumnLabel]}>Unique visitors</Text>
    <Text style={[styles.locationCountColumn, styles.locationColumnLabel]}>Page views</Text>
  </View>;
}

function LocationTableValues({ label, counts, note }: { label: string; counts: LocationCounts; note?: string }) {
  const { styles } = useAppStyles();
  return <View style={styles.locationColumns}>
    <View style={styles.locationNameColumn}>
      <Text style={styles.locationName}>{label}</Text>
      {note ? <Text style={styles.locationMetadata}>{note}</Text> : null}
    </View>
    <Text style={[styles.locationCountColumn, styles.locationNumber]}>{formatCount(counts.unique_visitor_count)}</Text>
    <Text style={[styles.locationCountColumn, styles.locationNumber]}>{formatCount(counts.visit_count)}</Text>
  </View>;
}

function LocationBreakdown({ report }: { report: LocationDistribution }) {
  const { colors, styles } = useAppStyles();
  const { locations, country_totals: countries, points, uses_ip_geolocation: usesIPGeolocation } = report;
  const rankedRows = useMemo(() => [...locations].sort((a, b) =>
    Number(isGeographicLocation(b)) - Number(isGeographicLocation(a)) ||
    b.unique_visitor_count - a.unique_visitor_count || b.visit_count - a.visit_count), [locations]);
  const markers = useMemo(() => locationMapMarkers(points), [points]);
  const [selection, setSelection] = useState<LocationSelection | null>(null);
  const [frameWidth, setFrameWidth] = useState<number | null>(null);
  const requestedRow = selection?.kind === "row" ? locations.find(location => locationRowIdentity(location) === selection.id) : undefined;
  // A selected area highlights its highest-ranked point; the report lists points in rank order.
  const selectedMarker = markers.find(({ location }) => {
    if (selection?.kind === "point") return locationPointIdentity(location) === selection.id;
    return requestedRow !== undefined && isGeographicLocation(requestedRow) && pointHasArea(location, requestedRow);
  });
  const selectedRow = requestedRow ?? (selectedMarker && locations.find(location =>
    isGeographicLocation(location) && pointHasArea(selectedMarker.location, location)));
  const canvasWidth = frameWidth === null ? null : Math.min(locationMapWidth, frameWidth);
  const labelWidth = selectedMarker && canvasWidth ? canvasWidth : locationMapWidth;
  const image = useMemo(() => locationMapImage(countries, markers, colors, labelWidth, selectedMarker), [countries, markers, colors, labelWidth, selectedMarker]);
  const [failedImage, setFailedImage] = useState<string | null>(null);
  const mapFailed = image !== null && failedImage === image;

  const hasCounts = locations.length > 0 || countries.length > 0;
  const locationMapCaption = points.some(point => point.source !== "edge_geo")
    ? "Country shading shows page views. Bubble size shows unique visitors at trusted edge locations and IP-estimated cities. Cities from IP addresses are estimates."
    : "Country shading shows page views. Bubble size shows unique visitors at trusted edge locations.";

  function selectMarker(marker: typeof markers[number], event: GestureResponderEvent) {
    const touch = event?.nativeEvent;
    if (!canvasWidth || !touch || !Number.isFinite(touch.locationX) || !Number.isFinite(touch.locationY)) {
      setSelection({ kind: "point", id: locationPointIdentity(marker.location) });
      return;
    }
    // Neighboring 44-point targets overlap on narrow screens. Use the closest bubble to the tap.
    const scale = locationMapWidth / canvasWidth;
    const x = marker.x + (touch.locationX - locationMapTouchSize / 2) * scale;
    const y = marker.y + (touch.locationY - locationMapTouchSize / 2) * scale;
    const distance = (point: typeof marker) => (point.x - x) ** 2 + (point.y - y) ** 2;
    const nearest = markers.reduce((closest, point) => distance(point) < distance(closest) ? point : closest, marker);
    setSelection({ kind: "point", id: locationPointIdentity(nearest.location) });
  }

  function renderLocationRow(location: LocationRow) {
    const id = locationRowIdentity(location);
    const selected = selectedRow === location;
    const label = location.source === "timezone" ? location.signal : location.label;
    const context = locationContextNote(location);
    const note = isGeographicLocation(location) ? location.source_counts.map(count =>
      `${formatCount(count.visit_count)} ${locationSourceViewLabels[count.source]} ${count.visit_count === 1 ? "view" : "views"}`).join(" · ") : context;
    const detail = selected ? locationRowDetail(location, selectedMarker?.location) : "";
    const subject = location.source === "unknown" ? label : `${label} location`;
    return (
      <Pressable key={id} accessibilityRole="button"
        accessibilityLabel={`Select ${subject}${context ? `, ${context.toLowerCase()}` : ""}`}
        accessibilityValue={{ text: [locationCountSummary(location), note, detail].filter(Boolean).join(". ") }}
        accessibilityState={{ selected, expanded: selected }}
        onPress={() => setSelection(selected ? null : { kind: "row", id })}
        style={[styles.locationRow, selected && styles.locationRowSelected]}>
        <LocationTableValues label={label} counts={location} note={note} />
        {detail ? <Text style={styles.locationMetadata}>{detail}</Text> : null}
      </Pressable>
    );
  }

  return <View style={styles.sectionStack}>
    {image !== null ? <>
      <View testID="location-map-frame" style={styles.locationMapFrame}
        onLayout={event => setFrameWidth(event.nativeEvent.layout.width)}>
        <View testID="location-map-canvas" style={[styles.locationMapCanvas, canvasWidth === null ? null : { width: canvasWidth }]}>
          <FaviconImage source={{ uri: image }} contentFit="contain" accessible accessibilityLabel={`Visitor location map. ${locationMapCaption}`}
            style={{ width: "100%", aspectRatio: locationMapWidth / locationMapHeight, borderRadius: 12 }}
            onError={() => setFailedImage(image)} onLoad={() => setFailedImage(current => current === image ? null : current)} />
          {!mapFailed && markers.map(marker => (
            <Pressable key={locationPointIdentity(marker.location)} accessibilityRole="button"
              accessibilityLabel={`Show ${marker.location.label} on map`}
              accessibilityValue={{ text: locationCountSummary(marker.location) }}
              accessibilityState={{ selected: marker === selectedMarker }}
              onPress={event => selectMarker(marker, event)}
              style={[styles.locationMapMarker, { left: `${marker.x / locationMapWidth * 100}%`, top: `${marker.y / locationMapHeight * 100}%` }]} />
          ))}
        </View>
      </View>
      {mapFailed
        ? <EmptyInline text={hasCounts ? "Location map image unavailable. Location counts appear below." : "Location map image unavailable."} />
        : <Text style={styles.locationMetadata}>{locationMapCaption}</Text>}
    </> : null}
    {!hasCounts && points.length === 0 ? <EmptyInline text="No location data yet." /> : null}
    {usesIPGeolocation ? <LocationAttribution /> : null}
    {rankedRows.length > 0 ? <View>
      <LocationTableHeading title="Location" />
      {rankedRows.map(renderLocationRow)}
    </View> : null}
    {countries.length > 0 ? <View>
      <LocationTableHeading title="Country totals" />
      {countries.map(country => <View key={country.country} accessible accessibilityLabel={`${country.label}. ${locationCountSummary(country)}`} style={styles.locationRow}>
        <LocationTableValues label={country.label} counts={country} />
      </View>)}
    </View> : null}
  </View>;
}

function FeedbackSection(props: { messages: FeedbackMessage[]; headingFocus: HeadingFocus }) {
  return (
    <Section title="Feedback" headingFocus={props.headingFocus}>
      {props.messages.length ? (
        props.messages.map((message) => (
          <ListItem
            key={message.id}
            title={compactText(message.message || message.sentiment, "No message")}
            meta={`${compactText(message.contact)} · ${formatDateTime(message.created_at)}`}
            detail={
              message.source_kind === mobileFeedbackSourceKind
                ? `${compactText(message.app_platform)} · ${compactText(message.screen_name || message.screen_path)}`
                : "Web widget"
            }
            right={sentenceCase(message.delivery)}
          />
        ))
      ) : (
        <EmptyInline text="No feedback yet." />
      )}
    </Section>
  );
}

function SubscribersSection(props: { subscribers: Subscriber[]; headingFocus: HeadingFocus }) {
  return (
    <Section title="Subscribers" headingFocus={props.headingFocus}>
      {props.subscribers.length ? (
        props.subscribers.map((subscriber) => (
          <ListItem
            key={subscriber.id}
            title={subscriber.email}
            meta={`${compactText(subscriber.name, "No name")} · ${formatDateTime(subscriber.created_at)}`}
            right={sentenceCase(subscriber.status)}
          />
        ))
      ) : (
        <EmptyInline text="No subscribers yet." />
      )}
    </Section>
  );
}

function HealthSection(props: { monitor: SiteDashboard["healthMonitor"]; headingFocus: HeadingFocus }) {
  const { styles, colors } = useAppStyles();
  const monitor = props.monitor;
  if (!monitor) {
    return <View style={styles.sectionStack}><DashboardHeading title="Health" focus={props.headingFocus} /><EmptyInline text="Health monitor is not available." /></View>;
  }
  return (
    <View style={styles.sectionStack}>
      <DashboardHeading title="Health" focus={props.headingFocus} />
      <StatGrid
        items={[
          { label: "Status", value: sentenceCase(monitor.status), detail: monitor.enabled ? "Checks enabled" : "Checks off" },
          { label: "Failures", value: formatCount(monitor.consecutive_failures), detail: `Threshold ${formatCount(monitor.failure_threshold)}` },
          { label: "Response", value: monitor.last_duration_ms ? `${formatCount(monitor.last_duration_ms)} ms` : "No check", detail: monitor.last_status_code ? `HTTP ${monitor.last_status_code}` : "No status" },
        ]}
      />
      <Section title="Monitor">
        <InfoRow label="Target" value={compactText(monitor.target_url)} />
        <InfoRow label="Interval" value={`${formatCount(monitor.interval_seconds)} seconds`} />
        <InfoRow label="Timeout" value={`${formatCount(monitor.timeout_seconds)} seconds`} />
        <InfoRow label="Recipients" value={healthRecipientLabel(monitor)} />
      </Section>
      <Section title="Checks">
        <InfoRow label="Next check" value={formatDateTime(monitor.next_check_at)} />
        <InfoRow label="Last checked" value={formatDateTime(monitor.last_checked_at)} />
        <InfoRow label="Last up" value={formatDateTime(monitor.last_success_at)} />
        <InfoRow label="Last failure" value={formatDateTime(monitor.last_failure_at)} />
        <InfoRow label="Last error" value={compactText(monitor.last_error_message || monitor.last_error_code, "None")} />
      </Section>
    </View>
  );
}

function healthRecipientLabel(monitor: SiteDashboard["healthMonitor"]): string {
  if (!monitor) {
    return "";
  }
  if (monitor.recipient_mode === "selected") {
    return monitor.recipient_emails.join(", ");
  }
  return sentenceCase(monitor.recipient_mode);
}

function SentrySection(props: { issues: SentryIssue[]; site: Site; headingFocus: HeadingFocus }) {
  const { styles, colors } = useAppStyles();
  return (
    <View style={styles.sectionStack}>
      <DashboardHeading title="LA Sentry" focus={props.headingFocus} />
      <StatGrid
        items={[
          { label: "Issues", value: formatCount(props.issues.length), detail: props.site.sentry_token_configured ? "Ingest ready" : "No token" },
          { label: "Open", value: formatCount(props.issues.filter((issue) => issue.status === "unresolved").length), detail: "Unresolved" },
        ]}
      />
      <Section title="Issues">
        {props.issues.length ? (
          props.issues.map((issue) => (
            <ListItem
              key={issue.id}
              title={issue.title}
              meta={`${sentenceCase(issue.level)} · ${compactText(issue.environment)} · ${compactText(issue.release)}`}
              detail={`Last seen ${formatDateTime(issue.last_seen_at)}`}
              right={formatCount(issue.occurrence_count)}
            />
          ))
        ) : (
          <EmptyInline text="No LA Sentry issues." />
        )}
      </Section>
    </View>
  );
}

function StatisticsScreen(props: {
  apiClient: LoopAwareApiClient;
  days: PortfolioTrafficDays;
  sort: StatisticsSort;
  header: React.ReactNode;
  onDaysChange: (days: PortfolioTrafficDays) => void;
  onSortSelect: (key: StatisticsSort["key"]) => void;
  onSelectSite: (site: Site) => void;
}) {
  const { styles } = useAppStyles();
  const { width, fontScale } = useWindowDimensions();
  const useColumns = width >= statisticsMinWidthForColumns * fontScale;
  const [report, setReport] = useState<VisibleTrafficReport | null>(null);
  const selectedReport = report?.days === props.days ? report : null;
  const sortedSites = useMemo(() => {
    if (!selectedReport) return [];
    const { key, direction } = props.sort;
    const sign = direction === "ascending" ? 1 : -1;
    return [...selectedReport.sites].sort((left, right) => {
      const nameOrder = reportSiteNameCollator.compare(left.site_name, right.site_name);
      const order = key === "site_name" ? nameOrder : left[key] - right[key];
      return sign * order || nameOrder || left.site_id.localeCompare(right.site_id);
    });
  }, [selectedReport, props.sort]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [openingSite, setOpeningSite] = useState<string | null>(null);
  const [focusHeading, setFocusHeading] = useState(true);
  const generation = useRef(0);
  const mounted = useRef(false);
  useEffect(() => {
    mounted.current = true;
    let previousState = AppState.currentState;
    let synchronizationTimer: ReturnType<typeof setTimeout> | undefined;
    let inFlight = false;
    let pending = false;
    const load = async () => {
      if (inFlight) { pending = true; return; }
      clearTimeout(synchronizationTimer);
      inFlight = true;
      const request = ++generation.current;
      setLoading(true);
      try {
        const nextReport = await props.apiClient.visibleTrafficReport(props.days);
        if (mounted.current && request === generation.current) { setReport(nextReport); setError(null); }
      } catch (error) {
        if (mounted.current && request === generation.current) setError(errorToMessage(error));
      } finally {
        inFlight = false;
        if (mounted.current && request === generation.current) {
          setLoading(false);
          if (AppState.currentState === "active") {
            if (pending) { pending = false; void load(); }
            else synchronizationTimer = setTimeout(() => void load(), statisticsSyncIntervalMs);
          }
        }
      }
    };
    void load();
    const subscription = AppState.addEventListener("change", state => {
      if (state === "active" && previousState !== "active") void load();
      else if (state !== "active") clearTimeout(synchronizationTimer);
      previousState = state;
    });
    return () => {
      mounted.current = false;
      generation.current += 1;
      clearTimeout(synchronizationTimer);
      subscription.remove();
    };
  }, [props.apiClient, props.days]);
  const selectDays = (days: PortfolioTrafficDays) => {
    if (days === props.days) return;
    setLoading(true);
    setError(null);
    props.onDaysChange(days);
  };
  const openSite = async (siteID: string) => {
    setOpeningSite(siteID);
    setError(null);
    try {
      const currentSites = await props.apiClient.sites();
      if (!mounted.current) return;
      const site = currentSites.sites.find(value => value.id === siteID);
      if (!site) throw new Error("Site access is no longer available.");
      props.onSelectSite(site);
    } catch (error) {
      if (mounted.current) setError(errorToMessage(error));
    } finally {
      if (mounted.current) setOpeningSite(null);
    }
  };
  return <ScrollView contentContainerStyle={styles.scrollContent} accessibilityLabel="Statistics">
    {props.header}
    {/* React Native can retain stale text measurements after a system font-scale change. */}
    <Section key={fontScale} title="All-sites traffic" headingFocus={{ requested: focusHeading, onFocused: () => setFocusHeading(false) }}>
      <SegmentedControl items={statisticsIntervals} selectedKey={props.days} onChange={selectDays} />
      {error ? <StatusBanner message={error} /> : null}
      {loading ? <InlineLoading /> : null}
      {selectedReport ? <>
        <StatisticsTotals report={selectedReport} allowColumns={useColumns} sort={props.sort} onSortSelect={props.onSortSelect} />
        {sortedSites.length ? <View>
          {sortedSites.map(site => {
            const counts = `${formatCount(site.visit_count)} visits · ${formatCount(site.unique_visitor_count)} unique`;
            return <Pressable key={site.site_id} accessibilityRole="button" accessibilityLabel={`Open site ${site.site_name}`}
              accessibilityHint="Open this site's overview" accessibilityValue={{ text: counts }} disabled={openingSite !== null}
              accessibilityState={{ disabled: openingSite !== null, busy: openingSite === site.site_id }}
              style={styles.reportSite} onPress={() => void openSite(site.site_id)}>
              <View style={useColumns ? styles.reportSiteColumns : styles.reportSiteStack}>
                <Text style={[styles.listItemTitle, useColumns && styles.reportSiteNameColumn]}>{site.site_name}</Text>
                <Text style={[styles.listItemMeta, styles.reportSiteCounts, useColumns && styles.reportSiteCountsColumn]}>{counts}</Text>
              </View>
              {openingSite === site.site_id ? <InlineLoading /> : null}
            </Pressable>;
          })}
        </View> : <EmptyInline text="No accessible sites." />}
      </> : !loading ? <EmptyInline text="All-sites report data unavailable." /> : null}
    </Section>
  </ScrollView>;
}

function StatisticsTotals({ report, allowColumns, sort, onSortSelect }: {
  report: VisibleTrafficReport;
  allowColumns: boolean;
  sort: StatisticsSort;
  onSortSelect: (key: StatisticsSort["key"]) => void;
}) {
  const { styles } = useAppStyles();
  const [summaryWidth, setSummaryWidth] = useState(0);
  const [measurement, setMeasurement] = useState<{ key: string; width: number } | null>(null);
  const totals: Array<StatItem & { sortKey: StatisticsSort["key"] }> = [
    { sortKey: "unique_visitor_count", label: "Visitors", value: formatCount(report.unique_visitor_count), detail: "Recorded unique" },
    { sortKey: "visit_count", label: "Visits", value: formatCount(report.visit_count), detail: `Last ${report.days} ${report.days === 1 ? "day" : "days"}` },
    { sortKey: "site_name", label: "Sites", value: formatCount(report.site_count) },
  ];
  const ascending = sort.direction === "ascending";
  const order = sort.key === "site_name" ? (ascending ? "A–Z" : "Z–A") : (ascending ? "Lowest first" : "Highest first");
  const arrow = ascending ? "↑" : "↓";

  const largestCount = Math.max(report.unique_visitor_count, report.visit_count, report.site_count);
  // Tabular digits let values with the same grouping reuse the native measurement.
  const probeValue = formatCount(largestCount).replace(/[0-9]/g, "0");
  const probeKey = `${summaryWidth}:${probeValue}`;
  const cardWidth = (summaryWidth - statisticsTotalGap * (totals.length - 1)) / totals.length;
  const valueWidth = Math.floor(cardWidth - 2 * (statisticsTotalPadding + statisticsTotalBorderWidth));
  const useColumns = allowColumns && measurement?.key === probeKey && measurement.width <= valueWidth;
  const columnStyle = useColumns && { width: cardWidth };

  return <View testID="statistics-totals" style={[styles.reportTotals, useColumns && styles.reportTotalsRow]}
    onLayout={event => setSummaryWidth(event.nativeEvent.layout.width)}>
    {totals.map(item => {
      const selected = item.sortKey === sort.key;
      const label = selected ? `${item.label} ${arrow}` : item.label;
      return <Pressable key={item.sortKey} accessibilityRole="button" accessibilityLabel={`Sort by ${item.label}`}
        accessibilityState={{ selected }} accessibilityHint={selected ? "Reverse sort order" : undefined}
        accessibilityValue={{ text: [item.value, item.detail, selected && order].filter(Boolean).join(", ") }}
        style={({ pressed }) => [styles.reportTotal, columnStyle, pressed && styles.statTilePressed]}
        onPress={() => onSortSelect(item.sortKey)}>
        <StatContents item={{ ...item, label }} valueStyle={styles.reportTotalValue} />
      </Pressable>;
    })}
    {allowColumns && summaryWidth > 0 ? <View key={probeKey} style={styles.reportTotalProbe} pointerEvents="none"
      accessibilityElementsHidden importantForAccessibility="no-hide-descendants">
      <Text testID="statistics-total-probe" style={[styles.statValue, styles.reportTotalValue]} onTextLayout={event => {
        const { lines } = event.nativeEvent;
        setMeasurement({ key: probeKey, width: lines.length === 1 ? lines[0].width : Infinity });
      }}>{probeValue}</Text>
    </View> : null}
  </View>;
}

function ReportsSection(props: { siteDashboard: SiteDashboard; site: Site }) {
  const { styles, colors } = useAppStyles();
  const schedule = props.siteDashboard.trafficReportSchedule;
  return (
    <View style={styles.sectionStack}>
      <Section title="Selected-site report">
        {schedule ? (
          <>
            <InfoRow label="Enabled" value={schedule.enabled ? "Yes" : "No"} />
            <InfoRow label="Frequency" value={sentenceCase(schedule.frequency)} />
            <InfoRow label="Recipients" value={schedule.recipient_mode === "selected" ? schedule.recipient_emails.join(", ") : sentenceCase(schedule.recipient_mode)} />
            <InfoRow label="Next email" value={formatDateTime(schedule.next_send_at)} />
          </>
        ) : (
          <EmptyInline text={props.site.access_role === "admin" ? "Schedule not configured." : "Schedule is visible to site admins."} />
        )}
      </Section>

    </View>
  );
}

function TrendGraph(props: { trend: VisitTrendPoint[]; measure: TrafficMeasure }) {
  const { styles, colors } = useAppStyles();
  const [width, setWidth] = useState(0);
  const { fontScale } = useWindowDimensions();
  if (!props.trend.length) {
    return <EmptyInline text="No trend data yet." />;
  }
  const valueFor = (point: VisitTrendPoint) => props.measure === "unique_visitors" ? point.unique_visitors! : point.page_views;
  const axisLabel = props.measure === "unique_visitors" ? "Unique visitors" : "Requests";
  const maximum = Math.max(4, Math.ceil(Math.max(...props.trend.map(valueFor)) / 4) * 4);
  const height = Math.max(160, 80 * fontScale);
  const firstDate = Date.parse(props.trend[0].date);
  const lastDate = Date.parse(props.trend[props.trend.length - 1].date);
  const points = props.trend.map(point => ({
    ...point,
    x: firstDate === lastDate ? width / 2 : (Date.parse(point.date) - firstDate) / (lastDate - firstDate) * width,
    y: height * (1 - valueFor(point) / maximum),
  }));
  const ticks = [4, 3, 2, 1, 0].map(step => step * maximum / 4);
  const labelWidth = Math.max(...ticks.map(tick => formatCount(tick).length)) * 8 * fontScale + 12;
  const dates = props.trend.length === 1 ? [props.trend[0]] : [props.trend[0], props.trend[props.trend.length - 1]];
  return (
    <View testID="traffic-trend-graph" accessibilityLabel={axisLabel}>
      <Text style={styles.labelText}>{axisLabel}</Text>
      <View style={{ flexDirection: "row", marginTop: 16 * fontScale, marginBottom: 12 }}>
        <View style={{ width: labelWidth, height }}>
          {ticks.map((tick, index) => <Text key={tick} style={[styles.trendTick, {
            position: "absolute", right: 10, top: index * height / 4 - 8 * fontScale,
          }]}>{formatCount(tick)}</Text>)}
        </View>
        <View style={{ flex: 1, marginRight: 4 }}>
          <View testID="trend-plot" onLayout={event => setWidth(event.nativeEvent.layout.width)}
            style={{ height, borderLeftWidth: 1, borderBottomWidth: 1, borderColor: colors.muted }}>
            {ticks.map((tick, index) => <View key={tick} style={{
              position: "absolute", top: index * height / 4, left: 0, right: 0,
              height: StyleSheet.hairlineWidth, backgroundColor: colors.border,
            }} />)}
            {width > 0 ? points.slice(1).map((point, index) => {
              const previous = points[index];
              const dx = point.x - previous.x;
              const dy = point.y - previous.y;
              return <View key={point.date} testID="trend-line-segment" style={{
                position: "absolute", left: previous.x, top: previous.y - 1,
                width: Math.hypot(dx, dy), height: 2, backgroundColor: colors.teal,
                transformOrigin: "left center", transform: [{ rotate: `${Math.atan2(dy, dx)}rad` }],
              }} />;
            }) : null}
            {points.map(point => <View key={point.date} testID="trend-point" accessible accessibilityRole="image"
              accessibilityLabel={`${point.date}, ${point.page_views} ${props.measure === "requests" ? "requests" : "page views"}${props.measure === "unique_visitors" ? `, ${point.unique_visitors} unique visitors` : ""}`}
              style={{ position: "absolute", left: point.x - 3, top: point.y - 3,
                width: 6, height: 6, borderRadius: 3, backgroundColor: colors.tealDark }} />)}
          </View>
          <View style={{ flexDirection: "row", justifyContent: dates.length === 1 ? "center" : "space-between", marginTop: 10 * fontScale }}>
            {dates.map((point, index) => <Text key={point.date} style={[styles.trendTick, {
              maxWidth: dates.length === 1 ? "100%" : "48%", textAlign: index === 0 && dates.length > 1 ? "left" : "right",
            }]}>{point.date}</Text>)}
          </View>
          <Text style={[styles.labelText, { textAlign: "center", marginTop: 8 }]}>Date (UTC)</Text>
        </View>
      </View>
    </View>
  );
}

function Bars<T>(props: { items: T[]; labelFor: (item: T) => string; valueFor: (item: T) => number; detailFor: (item: T) => string }) {
  if (!props.items.length) {
    return <EmptyInline text="No data yet." />;
  }
  const maxValue = Math.max(1, ...props.items.map(props.valueFor));
  return (
    <>
      {props.items.map((item, index) => (
        <DataBar key={`${props.labelFor(item)}-${index}`} label={props.labelFor(item)} value={props.valueFor(item)} maxValue={maxValue} measure="unique_visitors" detail={props.detailFor(item)} />
      ))}
    </>
  );
}

function StatGrid(props: { items: StatItem[] } | { items: OverviewStatItem[]; onNavigate: (tab: DashboardTab) => void }) {
  const { styles, colors } = useAppStyles();
  return (
    <View style={styles.statGrid}>
      {"onNavigate" in props ? props.items.map(item => (
        <Pressable key={item.label} accessibilityRole="button" accessibilityLabel={item.actionLabel}
          accessibilityValue={{ text: [item.label, item.value, item.detail].filter(Boolean).join(", ") }}
          style={({ pressed }) => [styles.statTile, pressed && styles.statTilePressed]} onPress={() => props.onNavigate(item.destination)}>
          <StatContents item={item} />
        </Pressable>
      )) : props.items.map(item => <View key={item.label} style={styles.statTile}><StatContents item={item} /></View>)}
    </View>
  );
}

function StatContents(props: { item: StatItem; valueStyle?: TextStyle }) {
  const { styles } = useAppStyles();
  return <><Text style={styles.statLabel}>{props.item.label}</Text><Text style={[styles.statValue, props.valueStyle]}>{props.item.value}</Text>
    {props.item.detail ? <Text style={styles.statDetail}>{props.item.detail}</Text> : null}</>;
}

function DashboardHeading(props: { title: string; focus?: HeadingFocus }) {
  const { styles } = useAppStyles();
  const heading = useRef<Text>(null);
  return <Text ref={heading} accessibilityRole="header" style={styles.sectionTitle} onLayout={() => {
    if (props.focus?.requested) { focusNative(heading.current); props.focus.onFocused(); }
  }}>{props.title}</Text>;
}

function Section(props: { title: string; children: React.ReactNode; headingFocus?: HeadingFocus }) {
  const { styles, colors } = useAppStyles();
  return (
    <View style={styles.section}>
      <DashboardHeading title={props.title} focus={props.headingFocus} />
      {props.children}
    </View>
  );
}

function InfoRow(props: { label: string; value: string }) {
  const { styles, colors } = useAppStyles();
  return (
    <View style={styles.infoRow}>
      <Text style={styles.infoLabel}>{props.label}</Text>
      <Text style={styles.infoValue}>{props.value}</Text>
    </View>
  );
}

function ListItem(props: { title: string; meta?: string; detail?: string; right?: string }) {
  const { styles, colors } = useAppStyles();
  return (
    <View style={styles.listItem}>
      <View style={styles.listItemMain}>
        <Text style={styles.listItemTitle} numberOfLines={2}>
          {props.title}
        </Text>
        {props.meta ? <Text style={styles.listItemMeta}>{props.meta}</Text> : null}
        {props.detail ? <Text style={styles.listItemDetail}>{props.detail}</Text> : null}
      </View>
      {props.right ? <Text style={styles.listItemRight}>{props.right}</Text> : null}
    </View>
  );
}

function DataBar(props: { label: string; value: number; maxValue: number; measure: TrafficMeasure; detail?: string }) {
  const { styles, colors } = useAppStyles();
  const widthPercentage = `${Math.round((props.value / props.maxValue) * 100)}%` as DimensionValue;
  const unit = props.measure === "unique_visitors" ? "unique visitors" : "requests";
  return (
    <View style={styles.dataBarRow} accessible accessibilityLabel={props.label}
      accessibilityValue={{ text: `${formatCount(props.value)} ${unit}${props.detail ? `, ${props.detail}` : ""}` }}>
      <View style={styles.dataBarHeader}>
        <Text style={styles.dataBarLabel} numberOfLines={1}>
          {compactText(props.label)}
        </Text>
        <Text style={styles.dataBarValue}>{formatCount(props.value)} {props.measure === "unique_visitors" ? "unique" : "requests"}</Text>
      </View>
      <View style={styles.dataBarTrack}>
        <View style={[styles.dataBarFill, { width: widthPercentage }]} />
      </View>
      {props.detail ? <Text style={styles.dataBarDetail}>{props.detail}</Text> : null}
    </View>
  );
}

function SegmentedControl<T extends string | number>(props: {
  items: Array<{ key: T; label: string; accessibilityLabel?: string }>;
  selectedKey: T;
  onChange: (key: T) => void;
}) {
  const { styles, colors } = useAppStyles();
  return (
    <View style={styles.segmentedControl}>
      {props.items.map((item) => {
        const selected = item.key === props.selectedKey;
        return (
          <Pressable key={item.key} accessibilityRole="button" accessibilityLabel={item.accessibilityLabel} accessibilityState={{ selected }}
            style={[styles.segmentButton, selected && styles.segmentButtonActive]} onPress={() => props.onChange(item.key)}>
            <Text style={[styles.segmentButtonText, selected && styles.segmentButtonTextActive]}>{item.label}</Text>
          </Pressable>
        );
      })}
    </View>
  );
}

function PrimaryButton(props: { label: string; disabled?: boolean; onPress: () => void }) {
  const { styles, colors } = useAppStyles();
  return (
    <Pressable
      disabled={props.disabled}
      style={({ pressed }) => [styles.primaryButton, props.disabled && styles.disabledButton, pressed && styles.pressedButton]}
      onPress={props.onPress}
    >
      <Text style={styles.primaryButtonText}>{props.label}</Text>
    </Pressable>
  );
}

function StatusBanner(props: { message: string }) {
  const { styles, colors } = useAppStyles();
  return (
    <View style={styles.statusBanner}>
      <Text style={styles.statusBannerText}>{props.message}</Text>
    </View>
  );
}

function EmptyState(props: { title: string; detail: string }) {
  const { styles, colors } = useAppStyles();
  return (
    <View style={styles.emptyState}>
      <Text style={styles.emptyStateTitle}>{props.title}</Text>
      <Text style={styles.emptyStateDetail}>{props.detail}</Text>
    </View>
  );
}

function EmptyInline(props: { text: string }) {
  const { styles, colors } = useAppStyles();
  return <Text style={styles.emptyInline}>{props.text}</Text>;
}

function InlineLoading() {
  const { styles, colors } = useAppStyles();
  return (
    <View style={styles.inlineLoading}>
      <ActivityIndicator color={colors.teal} />
      <Text style={styles.inlineLoadingText}>Refreshing data</Text>
    </View>
  );
}

function resolveSelectedSiteId(sites: Site[], preferredSiteId?: string | null, persistedSiteId?: string | null): string | null {
  const candidates = [preferredSiteId, persistedSiteId].filter(Boolean);
  for (const candidate of candidates) {
    if (sites.some((site) => site.id === candidate)) {
      return candidate || null;
    }
  }
  return sites[0]?.id || null;
}

function errorToMessage(error: unknown): string {
  if (error instanceof LoopAwareApiError && error.code === "native_google_platform_not_configured") {
    return "Native Google sign-in is not configured for LoopAware in TAuth yet.";
  }
  if (error instanceof Error) {
    return error.message;
  }
  return "Request failed";
}

function createStyles(colors: ThemeColors) { return StyleSheet.create({
  trendTick: { color: colors.muted, fontSize: 11 },
  labelText: { color: colors.muted, fontSize: 13, fontWeight: "700" },
  valueText: { color: colors.ink, fontSize: 16 },
  helperText: { color: colors.muted, fontSize: 14, lineHeight: 20 },
  headerActions: { flexDirection: "row", alignItems: "center", gap: 8 },
  statisticsButton: { width: 44, height: 44, borderRadius: 22, alignItems: "center", justifyContent: "center" },
  statisticsIcon: { flexDirection: "row", alignItems: "flex-end", gap: 4, width: 26, height: 24, borderBottomWidth: 2, borderColor: colors.tealDark },
  statisticsBar: { width: 5, backgroundColor: colors.tealDark, borderTopLeftRadius: 2, borderTopRightRadius: 2 },
  reportTotals: { gap: statisticsTotalGap },
  reportTotalsRow: { flexDirection: "row" },
  reportTotal: { minWidth: 0, borderWidth: statisticsTotalBorderWidth, borderColor: colors.border, borderRadius: 8, padding: statisticsTotalPadding },
  reportTotalValue: { fontSize: 22, marginTop: 4, fontVariant: ["tabular-nums"] },
  reportTotalProbe: { position: "absolute", top: 0, left: 0, right: 0, opacity: 0 },
  reportSite: { minHeight: 48, justifyContent: "center", borderBottomWidth: StyleSheet.hairlineWidth, borderBottomColor: colors.border, paddingVertical: 8, gap: 5 },
  reportSiteColumns: { flexDirection: "row", alignItems: "center", gap: 10 },
  reportSiteStack: { gap: 4 },
  reportSiteNameColumn: { flex: 1 },
  reportSiteCounts: { fontVariant: ["tabular-nums"] },
  reportSiteCountsColumn: { flexShrink: 1, maxWidth: "58%", textAlign: "right" },
  avatar: { width: 44, height: 44, borderRadius: 22, alignItems: "center", justifyContent: "center", backgroundColor: colors.roleSurface, borderWidth: 1, borderColor: colors.teal },
  avatarContent: { width: 42, height: 42, alignItems: "center", justifyContent: "center" },
  avatarImage: { position: "absolute", width: 42, height: 42, borderRadius: 21 },
  avatarImageLoading: { opacity: 0 },
  avatarInitial: { fontSize: 20, fontWeight: "800", color: colors.tealDark },
  menuOverlay: { flex: 1, padding: 16, alignItems: "flex-end" },
  menuBackdrop: { position: "absolute", top: 0, bottom: 0, left: 0, right: 0, backgroundColor: "rgba(0,0,0,0.25)" },
  accountMenu: { marginTop: 58, minWidth: 180, borderRadius: 12, borderWidth: 1, borderColor: colors.border, backgroundColor: colors.surface },
  menuItem: { padding: 18, minHeight: 48, justifyContent: "center" },
  settingsTitle: { color: colors.ink, fontSize: 28, fontWeight: "800" },
  settingsRole: { paddingVertical: 8, gap: 4 },
  themeChoices: { gap: 10 },
  themeChoice: { minHeight: 48, borderRadius: 8, borderWidth: 1, borderColor: colors.border, padding: 14, backgroundColor: colors.surface },
  themeChoiceSelected: { backgroundColor: colors.accentSurface, borderColor: colors.teal },
  themeChoiceTextSelected: { color: colors.tealDark },

  safeArea: {
    flex: 1,
    backgroundColor: colors.background,
  },
  loadingScreen: {
    flex: 1,
    alignItems: "center",
    justifyContent: "center",
    backgroundColor: colors.background,
  },
  loadingText: {
    marginTop: 12,
    color: colors.muted,
    fontSize: 15,
  },
  scrollContent: {
    padding: 16,
    paddingBottom: 40,
    gap: 14,
  },
  signedOutScreen: {
    flex: 1,
    justifyContent: "space-between",
    padding: 22,
    backgroundColor: colors.background,
  },
  brandRow: {
    flexDirection: "row",
    alignItems: "center",
    gap: 14,
    marginTop: 20,
  },
  brandRowCompact: {
    minWidth: 0,
    flexShrink: 1,
    flexDirection: "row",
    alignItems: "center",
    gap: 10,
    flex: 1,
  },
  brandIcon: {
    width: 56,
    height: 56,
    borderRadius: 14,
  },
  headerIcon: {
    width: 38,
    height: 38,
    borderRadius: 10,
  },
  brandName: {
    color: colors.ink,
    fontSize: 30,
    fontWeight: "800",
  },
  brandSubtle: {
    color: colors.muted,
    fontSize: 14,
    marginTop: 2,
  },
  signInPanel: {
    gap: 14,
    marginBottom: 24,
  },
  signInTitle: {
    color: colors.ink,
    fontSize: 28,
    fontWeight: "800",
  },
  signInCopy: {
    color: colors.muted,
    fontSize: 16,
    lineHeight: 22,
  },
  header: {
    flexDirection: "row",
    alignItems: "center",
    gap: 12,
  },
  headerTitle: {
    color: colors.ink,
    fontSize: 20,
    fontWeight: "800",
  },
  headerSubtitle: {
    color: colors.muted,
    fontSize: 12,
    marginTop: 1,
  },
  primaryButton: {
    alignItems: "center",
    justifyContent: "center",
    borderRadius: 8,
    minHeight: 50,
    paddingHorizontal: 16,
    backgroundColor: colors.teal,
  },
  primaryButtonText: {
    color: colors.onAccent,
    fontSize: 16,
    fontWeight: "800",
  },
  secondaryButton: {
    alignItems: "center",
    justifyContent: "center",
    borderRadius: 8,
    minHeight: 38,
    paddingHorizontal: 12,
    borderWidth: 1,
    borderColor: colors.border,
    backgroundColor: colors.surface,
  },
  secondaryButtonText: {
    color: colors.ink,
    fontSize: 13,
    fontWeight: "700",
  },
  disabledButton: {
    opacity: 0.6,
  },
  pressedButton: {
    opacity: 0.82,
  },
  statusBanner: {
    borderWidth: 1,
    borderColor: colors.errorBorder,
    borderRadius: 8,
    padding: 12,
    backgroundColor: colors.errorSurface,
  },
  statusBannerText: {
    color: colors.red,
    fontSize: 13,
    lineHeight: 18,
  },
  sitesSection: {
    gap: 8,
  },
  sitesHeading: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    gap: 8,
  },
  siteFilterButton: {
    minWidth: siteFilterTouchSize,
    minHeight: siteFilterTouchSize,
    alignItems: "center",
    justifyContent: "center",
  },
  searchIcon: {
    width: siteSelectorLabelSize,
    height: siteSelectorLabelSize,
  },
  searchIconRing: {
    width: 9,
    height: 9,
    borderWidth: 1.5,
    borderRadius: 5,
    borderColor: colors.muted,
  },
  searchIconHandle: {
    position: "absolute",
    width: 6,
    height: 1.5,
    top: 9,
    left: 7,
    backgroundColor: colors.muted,
    transform: [{ rotate: "45deg" }],
  },
  siteFilterField: {
    flex: 1,
    minWidth: 0,
    flexDirection: "row",
    alignItems: "center",
    borderWidth: 1,
    borderColor: colors.border,
    borderRadius: 8,
    backgroundColor: colors.surface,
  },
  siteFilterInput: {
    flex: 1,
    minWidth: 0,
    minHeight: siteFilterTouchSize,
    paddingHorizontal: 12,
    paddingVertical: siteFilterVerticalPadding,
    fontSize: siteFilterTextSize,
    lineHeight: siteFilterLineHeight,
    color: colors.ink,
  },
  siteFilterClear: {
    fontSize: 22,
    color: colors.muted,
  },
  sectionLabel: {
    color: colors.muted,
    fontSize: siteSelectorLabelSize,
    fontWeight: "800",
    textTransform: "uppercase",
  },
  siteStrip: {
    flexDirection: "row",
    alignItems: "center",
    marginHorizontal: -12,
  },
  siteStripScroll: { flex: 1 },
  siteStripCards: { gap: siteCardGap },
  siteStripGutter: { width: 12, alignItems: "center" },
  siteStripChevron: {
    width: 7,
    height: 7,
    borderTopWidth: 2,
    borderRightWidth: 2,
    borderColor: colors.tealDark,
  },
  siteStripChevronLeft: { transform: [{ rotate: "-135deg" }] },
  siteStripChevronRight: { transform: [{ rotate: "45deg" }] },
  siteChip: {
    borderRadius: 8,
    borderWidth: 1,
    borderColor: colors.border,
    padding: 12,
    backgroundColor: colors.surface,
  },
  siteChipIcon: { position: "absolute", left: 0, top: "50%", transform: [{ translateY: -8 }], width: 16, height: 16 },
  siteChipIconTitle: { paddingLeft: 22 },
  siteChipSelected: {
    borderColor: colors.teal,
    backgroundColor: colors.accentSurface,
  },
  siteChipTitle: {
    color: colors.ink,
    fontSize: 15,
    fontWeight: "800",
  },
  siteChipTitleSelected: {
    color: colors.tealDark,
  },
  siteChipOrigin: {
    color: colors.muted,
    fontSize: 12,
    marginTop: 3,
  },
  siteChipMeta: {
    color: colors.muted,
    fontSize: 12,
    marginTop: 5,
  },
  siteChipMetaSelected: {
    color: colors.tealDark,
  },
  tabBar: {
    gap: 8,
    paddingVertical: 2,
  },
  tabButton: {
    minHeight: 38,
    justifyContent: "center",
    borderRadius: 8,
    borderWidth: 1,
    borderColor: colors.border,
    paddingHorizontal: 13,
    backgroundColor: colors.surface,
  },
  tabButtonActive: {
    borderColor: colors.ink,
    backgroundColor: colors.ink,
  },
  tabButtonText: {
    color: colors.muted,
    fontSize: 13,
    fontWeight: "800",
  },
  tabButtonTextActive: {
    color: colors.surface,
  },
  sectionStack: {
    gap: 14,
  },
  section: {
    borderWidth: 1,
    borderColor: colors.border,
    borderRadius: 8,
    padding: 14,
    backgroundColor: colors.surface,
    gap: 10,
  },
  sectionTitle: {
    color: colors.ink,
    fontSize: 17,
    fontWeight: "800",
  },
  locationMapFrame: {
    width: "100%",
    alignItems: "center",
  },
  locationMapCanvas: {
    width: "100%",
    maxWidth: locationMapWidth,
    aspectRatio: locationMapWidth / locationMapHeight,
    borderRadius: 10,
    backgroundColor: colors.surfaceAlt,
  },
  locationMapMarker: {
    position: "absolute",
    width: locationMapTouchSize,
    height: locationMapTouchSize,
    alignItems: "center",
    justifyContent: "center",
    transform: [{ translateX: -locationMapTouchSize / 2 }, { translateY: -locationMapTouchSize / 2 }],
  },
  locationColumns: {
    flexDirection: "row",
    alignItems: "baseline",
    gap: 8,
  },
  locationTableHeading: {
    alignItems: "flex-end",
    paddingHorizontal: 8,
    paddingBottom: 8,
  },
  locationNameColumn: {
    flex: 1,
  },
  locationCountColumn: {
    width: "24%",
    textAlign: "right",
  },
  locationColumnLabel: {
    color: colors.muted,
    fontSize: 12,
    fontWeight: "600",
  },
  locationRow: {
    minHeight: locationMapTouchSize,
    justifyContent: "center",
    paddingHorizontal: 8,
    paddingVertical: 8,
    gap: 4,
    borderTopWidth: StyleSheet.hairlineWidth,
    borderTopColor: colors.border,
  },
  locationRowSelected: {
    backgroundColor: colors.accentSurface,
  },
  locationName: {
    color: colors.ink,
    fontSize: 14,
    fontWeight: "600",
  },
  locationNumber: {
    color: colors.ink,
    fontSize: 14,
    fontVariant: ["tabular-nums"],
  },
  locationMetadata: {
    color: colors.muted,
    fontSize: 12,
    lineHeight: 17,
  },
  locationAttributionLink: {
    alignSelf: "flex-start",
    justifyContent: "center",
    minHeight: locationMapTouchSize,
  },
  locationAttribution: {
    color: colors.muted,
    fontSize: 10,
    lineHeight: 14,
    textDecorationLine: "underline",
  },
  statGrid: {
    flexDirection: "row",
    flexWrap: "wrap",
    gap: 10,
  },
  statTile: {
    flexGrow: 1,
    flexBasis: "47%",
    borderWidth: 1,
    borderColor: colors.border,
    borderRadius: 8,
    padding: 12,
    backgroundColor: colors.surface,
  },
  statTilePressed: { borderColor: colors.teal, opacity: 0.8 },
  statLabel: {
    color: colors.muted,
    fontSize: 12,
    fontWeight: "800",
    textTransform: "uppercase",
  },
  statValue: {
    color: colors.ink,
    fontSize: 26,
    fontWeight: "800",
    marginTop: 8,
  },
  statDetail: {
    color: colors.muted,
    fontSize: 12,
    marginTop: 4,
  },
  infoRow: {
    flexDirection: "row",
    justifyContent: "space-between",
    gap: 14,
    paddingVertical: 4,
  },
  infoLabel: {
    color: colors.muted,
    fontSize: 13,
    fontWeight: "700",
    flex: 0.4,
  },
  infoValue: {
    color: colors.ink,
    fontSize: 13,
    flex: 0.6,
    textAlign: "right",
  },
  listItem: {
    flexDirection: "row",
    alignItems: "flex-start",
    gap: 10,
    borderTopWidth: 1,
    borderTopColor: colors.surfaceAlt,
    paddingTop: 10,
  },
  listItemMain: {
    flex: 1,
    gap: 4,
  },
  listItemTitle: {
    color: colors.ink,
    fontSize: 14,
    fontWeight: "800",
  },
  listItemMeta: {
    color: colors.muted,
    fontSize: 12,
  },
  listItemDetail: {
    color: colors.muted,
    fontSize: 12,
    lineHeight: 17,
  },
  listItemRight: {
    color: colors.tealDark,
    fontSize: 12,
    fontWeight: "800",
  },
  segmentedControl: {
    flexDirection: "row",
    borderRadius: 8,
    borderWidth: 1,
    borderColor: colors.border,
    overflow: "hidden",
    backgroundColor: colors.surface,
  },
  segmentButton: {
    flex: 1,
    minHeight: 38,
    justifyContent: "center",
    alignItems: "center",
  },
  segmentButtonActive: {
    backgroundColor: colors.teal,
  },
  segmentButtonText: {
    color: colors.muted,
    fontSize: 13,
    fontWeight: "800",
  },
  segmentButtonTextActive: {
    color: colors.surface,
  },
  dataBarRow: {
    gap: 6,
  },
  dataBarHeader: {
    flexDirection: "row",
    justifyContent: "space-between",
    gap: 12,
  },
  dataBarLabel: {
    color: colors.ink,
    fontSize: 13,
    fontWeight: "700",
    flex: 1,
  },
  dataBarValue: {
    color: colors.muted,
    fontSize: 12,
    fontWeight: "800",
  },
  dataBarTrack: {
    height: 8,
    borderRadius: 999,
    backgroundColor: colors.surfaceAlt,
    overflow: "hidden",
  },
  dataBarFill: {
    height: 8,
    borderRadius: 999,
    backgroundColor: colors.teal,
  },
  dataBarDetail: {
    color: colors.muted,
    fontSize: 12,
  },
  emptyInline: {
    color: colors.muted,
    fontSize: 13,
    lineHeight: 18,
  },
  emptyState: {
    alignItems: "center",
    justifyContent: "center",
    borderWidth: 1,
    borderColor: colors.border,
    borderRadius: 8,
    padding: 26,
    backgroundColor: colors.surface,
  },
  emptyStateTitle: {
    color: colors.ink,
    fontSize: 18,
    fontWeight: "800",
  },
  emptyStateDetail: {
    color: colors.muted,
    fontSize: 13,
    lineHeight: 18,
    textAlign: "center",
    marginTop: 8,
  },
  inlineLoading: {
    flexDirection: "row",
    alignItems: "center",
    gap: 8,
    borderRadius: 8,
    padding: 10,
    backgroundColor: colors.accentSurface,
  },
  inlineLoadingText: {
    color: colors.tealDark,
    fontSize: 13,
    fontWeight: "700",
  },
}); }

const themeStyles = { light: createStyles(palettes.light), dark: createStyles(palettes.dark) };
function useAppStyles() {
  const theme = useTheme();
  return { styles: themeStyles[theme.appearance], colors: theme.colors };
}
