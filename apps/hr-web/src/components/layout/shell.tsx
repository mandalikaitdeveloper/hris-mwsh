/** The signed-in frame of DESIGN.md → Shell of hr-web. It has no menu search until the first module page. */
import { Button } from "@hris/ui/button";
import { cn } from "@hris/ui/cn";
import { SearchChoice } from "@hris/ui/search-choice";
import { Sheet } from "@hris/ui/sheet";
import { Tooltip } from "@hris/ui/tooltip";
import { Link, useNavigate, useRouterState } from "@tanstack/react-router";
import { Building2, House, Layers, Menu, PanelLeftClose, PanelLeftOpen } from "lucide-react";
import { type ReactNode, useEffect, useRef, useState } from "react";
import { SHELL_TEXT } from "#/features/session/current-session.labels";
import type { CurrentSession } from "#/features/session/current-session.functions";
import { AccountMenu } from "./account-menu";
import { GROUP, useShownContext } from "./use-shown-context";

type Props = {
    session: CurrentSession;
    appName: string;
    environment: string;
    collapsed: boolean;
    onCollapsedChange: (collapsed: boolean) => void;
    onSignOut: () => void;
    signingOut: boolean;
    children: ReactNode;
};

type Context = ReturnType<typeof useShownContext>;

type SidebarProps = Omit<Props, "children" | "collapsed"> & { collapsed?: boolean; context: Context };

function Sidebar({ collapsed = false, context, ...props }: SidebarProps) {
    const { session, appName } = props;
    const navigate = useNavigate();
    const { active, unknown, shown } = context;
    // Without a context in the address, `/` chooses it.
    const home = !active ? "/" : active === GROUP ? "/group" : `/c/${active}`;
    const item = (
        <Link
            to={home}
            activeOptions={{ exact: true }}
            activeProps={{
                className:
                    "bg-sidebar-accent/15 font-semibold text-sidebar-foreground shadow-[inset_2px_0_0_var(--sidebar-accent)] [&>svg]:text-sidebar-accent",
            }}
            inactiveProps={{
                className: "text-sidebar-muted hover:bg-sidebar-foreground/5 hover:text-sidebar-foreground",
            }}
            className="flex items-center gap-3 rounded-md px-3 py-2 text-[0.8125rem]"
        >
            <House aria-hidden className="size-4 shrink-0" />
            <span className={collapsed ? "sr-only" : undefined}>{SHELL_TEXT.home}</span>
        </Link>
    );
    return (
        <div className="flex h-full w-full flex-col gap-3 bg-sidebar p-2 text-sidebar-foreground">
            <div className="flex h-10 items-center gap-2 px-1">
                <img src="/bff/icon/192" alt="" width={32} height={32} className="size-8 shrink-0 rounded-md" />
                <span className={collapsed ? "sr-only" : "truncate text-body font-bold"}>{appName}</span>
            </div>
            <SearchChoice
                label={SHELL_TEXT.company}
                searchLabel={SHELL_TEXT.searchCompany}
                emptyText={SHELL_TEXT.noCompany}
                value={shown?.value ?? ""}
                placeholder={unknown ? SHELL_TEXT.pickCompany : undefined}
                onChange={(value) =>
                    void (value === GROUP
                        ? navigate({ to: "/group" })
                        : navigate({ to: "/c/$companyId", params: { companyId: value } }))
                }
                options={session.companies.map(({ id, name }) => ({ value: id, label: name, icon: Building2 }))}
                pinned={
                    session.group_keys.length > 0 ? { value: GROUP, label: SHELL_TEXT.group, icon: Layers } : undefined
                }
                // Collapsed, only the arrows show; the button keeps its name for a screen reader.
                className={cn("w-full text-foreground", collapsed && "justify-center px-0 [&>span]:sr-only")}
                plainClassName="text-sidebar-foreground"
            />
            <nav className="flex-1 overflow-y-auto">
                {collapsed ? (
                    <Tooltip label={SHELL_TEXT.home} side="right">
                        {item}
                    </Tooltip>
                ) : (
                    item
                )}
            </nav>
            <div className="border-t border-sidebar-muted/30 pt-2">
                <AccountMenu
                    name={session.name}
                    username={session.username}
                    onSignOut={props.onSignOut}
                    signingOut={props.signingOut}
                    compact={collapsed}
                    className="w-full hover:bg-sidebar-foreground/5"
                />
            </div>
        </div>
    );
}

export function Shell({ children, ...props }: Props) {
    const { session, environment, collapsed, onCollapsedChange } = props;
    const [menuOpen, setMenuOpen] = useState(false);
    const context = useShownContext(session);
    const path = useRouterState({ select: ({ location }) => location.pathname });
    const main = useRef<HTMLElement>(null);
    const shownPath = useRef(path);
    const titleWaits = useRef(false);

    const focusTitle = () => main.current?.querySelector("h1")?.focus();

    // A navigation closes the Sheet and puts the focus on the title of the new page (DS-A07).
    useEffect(() => {
        if (shownPath.current === path) return;
        shownPath.current = path;
        titleWaits.current = menuOpen;
        setMenuOpen(false);
        if (!menuOpen) focusTitle();
    }, [path, menuOpen]);

    useEffect(() => {
        const toggle = (event: KeyboardEvent) => {
            if (event.key.toLowerCase() !== "b" || !(event.ctrlKey || event.metaKey)) return;
            event.preventDefault();
            onCollapsedChange(!collapsed);
        };
        window.addEventListener("keydown", toggle);
        return () => window.removeEventListener("keydown", toggle);
    }, [collapsed, onCollapsedChange]);

    const CollapseIcon = collapsed ? PanelLeftOpen : PanelLeftClose;
    const collapseLabel = collapsed ? SHELL_TEXT.expandMenu : SHELL_TEXT.collapseMenu;
    return (
        <div className="flex h-dvh w-full overflow-hidden bg-background">
            <aside
                className={cn(
                    "hidden shrink-0 transition-[width] duration-200 motion-reduce:transition-none lg:block",
                    collapsed ? "w-16" : "w-64",
                )}
            >
                <Sidebar {...props} context={context} collapsed={collapsed} />
            </aside>
            <Sheet
                open={menuOpen}
                onOpenChange={setMenuOpen}
                title={SHELL_TEXT.menu}
                titleSrOnly
                className="bg-sidebar text-sidebar-foreground"
            >
                <Sidebar {...props} context={context} />
            </Sheet>
            <div className="flex min-w-0 flex-1 flex-col">
                <header className="flex h-14 shrink-0 items-center gap-2 border-b border-border bg-background/80 px-4 backdrop-blur-sm md:px-6">
                    <Button
                        variant="ghost"
                        size="icon"
                        className="lg:hidden"
                        aria-label={SHELL_TEXT.openMenu}
                        // A closing Sheet gives the focus back to this button. After a navigation it goes on to the title.
                        onFocus={() => {
                            if (!titleWaits.current) return;
                            titleWaits.current = false;
                            focusTitle();
                        }}
                        onClick={() => setMenuOpen(true)}
                    >
                        <Menu aria-hidden className="size-4" />
                    </Button>
                    <Tooltip label={collapseLabel} side="bottom">
                        <Button
                            variant="ghost"
                            size="icon"
                            className="hidden lg:inline-flex"
                            aria-label={collapseLabel}
                            onClick={() => onCollapsedChange(!collapsed)}
                        >
                            <CollapseIcon aria-hidden className="size-4" />
                        </Button>
                    </Tooltip>
                    <div data-testid="breadcrumb" className="flex min-w-0 flex-1 items-center gap-2 text-body">
                        {context.shown && (
                            <>
                                <span className="truncate font-semibold">{context.shown.name}</span>
                                <span aria-hidden className="text-muted-foreground">
                                    ›
                                </span>
                                <span className="truncate text-muted-foreground">
                                    {path === "/recovery-codes" ? SHELL_TEXT.recoveryCodes : SHELL_TEXT.home}
                                </span>
                            </>
                        )}
                    </div>
                    {environment !== "production" && (
                        <span className="rounded-full border border-warning/25 bg-warning/10 px-2 py-0.5 text-[0.6875rem] font-black tracking-widest text-warning">
                            {environment}
                        </span>
                    )}
                    <AccountMenu
                        name={session.name}
                        username={session.username}
                        onSignOut={props.onSignOut}
                        signingOut={props.signingOut}
                        compact
                    />
                </header>
                <main ref={main} className="flex-1 overflow-auto p-4 md:p-6">
                    {children}
                </main>
            </div>
        </div>
    );
}
