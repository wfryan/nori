<template>
  <div :class="{'bg-nori-50 h-screen max-h-screen w-screen overflow-y-scroll': true}">
    <h1 :class="{'p-4': true}">
      Good afternoon, Ethan
    </h1>
    <div :class="{'flex max-h-[calc(100vh-80px)] flex-col': true}">
      <div :class="{'flex overflow-x-scroll': true}">
        <div
          v-for="account in accounts"
          :key="account.id"
          :class="{
            'bg-nori-200 border-border text-text-soft animate-fade-in m-2 h-60 w-80 shrink-0 cursor-pointer rounded border p-2 opacity-0 transition-[background-color,opacity]': true,
            'bg-nori-400': account.enabled,
          }"
          :style="{
            animationDelay: `calc(100ms * ${account.index})`
          }"

          @click="toggleAccount(account.id)"
          @click.right.prevent="toggleAccount(account.id, true)"
        >
          <h2>{{ account.org.name }}</h2>
          <h5>{{ account.name }}</h5>
          <p>Balance: {{ account.balance }} {{ account.currency }}</p>
        </div>
      </div>

      <div :class="{'flex min-h-0 justify-center': true}">
        <Line
          ref="lineChart"
          :class="{'animate-fade-in animate-rise-in': true}"
          :options="chartOptions"
          :data="chartData"
          update="active"
        />
      </div>

      <div :class="{'mb-2 ml-2 flex w-max overflow-hidden rounded-xs select-none': true}">
        <span
          :class="{
            'w-max p-1': true,
            'bg-nori-100 cursor-pointer': bucketMode !== 'day',
            'bg-nori-400': bucketMode === 'day',
          }"
          @click="bucketMode = 'day'"
        >
          Daily
        </span>
        <span
          :class="{
            'w-max p-1': true,
            'bg-nori-100 cursor-pointer': bucketMode !== 'month',
            'bg-nori-400': bucketMode === 'month',
          }"
          @click="bucketMode = 'month'"
        >
          Monthly
        </span>
      </div>
    </div>


    <div :class="{'mt-4 mb-20 flex max-h-96 flex-col': true}">
      <h3>Transactions</h3>
      <div :class="{'overflow-y-scroll': true}">
        <div
          v-for="transaction in transactions"
          :key="transaction.id"
          :class="{'even:bg-nori-100 hover:bg-nori-200 flex px-2': true}"
        >
          <span :class="{'mr-4 block w-20': true}">
            {{ new Date(transaction.transacted_at * 1000).toLocaleDateString() }}
          </span>
          <span
            :class="{
              'text-nori-500': true,
              'text-error-500!': Number(transaction.amount) < 0,
            }"
          >
            ${{ transaction.amount }}
          </span>
          <span :class="{'text-muted ml-auto': true}">
            {{ transaction.description }}
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Line } from 'vue-chartjs'
import { Chart, Title, Tooltip, Legend, BarElement, CategoryScale, LinearScale, PointElement, LineElement, type ChartOptions} from 'chart.js'
import { cssVar } from '~/util/style'
import { simplefin } from '~/util/data'
import zoomPlugin from 'chartjs-plugin-zoom';
import annotationPlugin from 'chartjs-plugin-annotation';
import axios from 'axios';

Chart.register(Title, Tooltip, Legend, BarElement, CategoryScale, LinearScale, PointElement, LineElement, zoomPlugin, annotationPlugin);

const lineChart = ref<InstanceType<typeof Line> | null>(null)
const accounts = ref(
    simplefin.accounts.reduce((obj, account, i) => {
        obj[account.id] = {...account, enabled: true, index: i}
        return obj
    }, {} as Record<string, typeof simplefin.accounts[number] & { enabled: boolean, index: number }>))
const bucketMode: Ref<'month' | 'day'> = ref('day')

const gradient = computed(() => {
    if (!lineChart.value?.chart?.canvas) {
        return cssVar('--nori')
    }

    const chart = lineChart.value.chart.canvas.getContext('2d')
    const gradient = chart.createLinearGradient(0, 0, 0, 450)

    gradient.addColorStop(0, 'rgba(255, 0,0, 0.5)');
    gradient.addColorStop(0.5, 'rgba(255, 0, 0, 0.25)');
    gradient.addColorStop(1, 'rgba(255, 0, 0, 0)');

    return gradient
})

function daysIntoYear(date: Date){
    return (Date.UTC(date.getFullYear(), date.getMonth(), date.getDate()) - Date.UTC(date.getFullYear(), 0, 0)) / 24 / 60 / 60 / 1000;
}

const year = 2025

type Bucket = {
    label: string
    startDate: Date
    value: number | null
}

function getBuckets() {
    if (bucketMode.value === 'month') {
        return [
            {label: 'Jan', startDate: new Date(year, 0, 1), value: 0},
            {label: 'Feb', startDate: new Date(year, 1, 1), value: 0},
            {label: 'Mar', startDate: new Date(year, 2, 1), value: 0},
            {label: 'Apr', startDate: new Date(year, 3, 1), value: 0},
            {label: 'May', startDate: new Date(year, 4, 1), value: 0},
            {label: 'Jun', startDate: new Date(year, 5, 1), value: 0},
            {label: 'Jul', startDate: new Date(year, 6, 1), value: 0},
            {label: 'Aug', startDate: new Date(year, 7, 1), value: 0},
            {label: 'Sep', startDate: new Date(year, 8, 1), value: 0},
            {label: 'Oct', startDate: new Date(year, 9, 1), value: 0},
            {label: 'Nov', startDate: new Date(year, 10, 1), value: 0},
            {label: 'Dec', startDate: new Date(year, 11, 1), value: 0}
        ]
    }

    const startDate = new Date(year, 0, 1)

    const things = Array.from({ length: 365 }, (_, i) => {
        const date = new Date(startDate)
        date.setDate(startDate.getDate() + i)
        return {label: date.toLocaleDateString(undefined, { month: 'short', day: 'numeric' }), startDate: date, value: 0}
    })

    return things
}

type Transaction = {
    id: string
    amount: string
    transacted_at: number
    description: string
}

const spending = computed(() => {
    if (!transactions.value) {
        return getBuckets()
    }

    let spending: Bucket[] = transactions.value.reduce((monthsSum, transaction: Transaction) => {
        if (Number(transaction.amount) >= 0) {
            return monthsSum
        }
        const d = new Date(transaction.transacted_at * 1000)

        if (d.getFullYear() !== year) {
            return monthsSum
        }

        const index = bucketMode.value === 'month' ? d.getMonth() : daysIntoYear(d) - 1

        monthsSum[index]!.value -= Number(transaction.amount)
        return monthsSum
    }, getBuckets())

    spending = spending.map((bucket) => {
        if (bucket.startDate <= new Date()) {
            return bucket
        }

        return { ...bucket, value: null }
    })

    return spending
})

const chartData = computed(() => {
    const bucketLabels = spending.value.map(bucket => bucket.label)
    const bucketValues = spending.value.map(bucket => bucket.value)

    return {
        labels: bucketLabels,
        datasets: [
            {
                label: `Spending ${year}`,
                backgroundColor: gradient.value,
                data: bucketValues,
                tension: 0.1,
            }
        ]
    }
})

watchEffect(() => {
    if (lineChart.value?.chart) {
        (lineChart.value?.chart as Chart).update()
    }
})

function toggleAccount(accountId: string, inverse = false) {
    if (inverse) {
        const newAccounts = { ...accounts.value }
        Object.values(newAccounts).forEach((account) => {
            if (account.id !== accountId) {
                newAccounts[account.id]!.enabled = !newAccounts[accountId]!.enabled
            }
        })

        accounts.value = newAccounts
        return
    }

    const newAccounts = { ...accounts.value }

    newAccounts[accountId]!.enabled = !newAccounts[accountId]!.enabled
    accounts.value = newAccounts
}

const { data: transactions } = useAsyncData('loadData', async () => {
    const startDate = new Date(year, 6, 1).getTime()
    return axios.get(`/api/v1/transactions?startDate=${startDate}`).then((response) => {
        return response.data
    })
})

const chartOptions = computed(() => {
    return {
        responsive: true,
        hover: {
            mode: 'x' as const, // 'index' or 'x' or 'y' or 'point'
            intersect: false, // if true, only considers points directly under the mouse
        },
        borderColor: cssVar('--nori'),
        animation: false as const,
        elements: {
            point:{
                radius: 0
            }
        },
        transitions: {
            zoom: {
                animation: {
                    duration: 150,
                    easing: 'easeOutCubic'
                }
            }
        },
        plugins: {
            tooltip: {
                mode: 'x' as const, // 'nearest' or 'x' or 'y' or 'point'
                intersect: false, // if true, only considers points directly under the mouse
            },
            zoom: {
                pan: {
                    enabled: true,
                    // pan options and/or events
                    mode: 'x' as const,
                },
                zoom: {
                    wheel: {
                        enabled: true,
                        speed: 0.05,
                        modifierKey: 'ctrl'
                    },
                    pinch: {
                        enabled: true
                    },
                    mode: 'x' as const,
                    // zoom options and/or events
                }
            },
            annotation: {
                annotations: [
                    {
                        type: 'line',
                        id: 'a-line-1',
                        scaleID: 'x',
                        mode: 'vertical',
                        value: bucketMode.value === 'day' ? new Date().toLocaleDateString('en-US', { month: 'short', day: 'numeric' }) : new Date().toLocaleDateString('en-US', { month: 'short' }),
                        borderColor: 'red',
                        borderWidth: 2,
                        drawTime: 'afterDraw',
                    },
                ],
            },
        }
    } as ChartOptions<'line'>
})
</script>
