import { BriefcaseBusinessIcon, type LucideIcon } from '@lucide/vue'

export interface NavigationRouteItem {
  icon: LucideIcon
  labelKey: string
  routeName: string
}

export interface NavigationGroup {
  labelKey: string
  items: NavigationRouteItem[]
}

export const navigationGroups: NavigationGroup[] = [
  {
    labelKey: 'app.menu.groups.main.title',
    items: [{ icon: BriefcaseBusinessIcon, labelKey: 'app.menu.groups.main.jobs', routeName: 'jobs' }],
  },
]
