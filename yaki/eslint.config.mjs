import pluginVue from 'eslint-plugin-vue'
import pluginTailwind from 'eslint-plugin-tailwindcss'
import withNuxt from './.nuxt/eslint.config.mjs'
import globals from 'globals'

export default withNuxt(
    [
        // add more generic rulesets here, such as:
        // js.configs.recommended,
        ...pluginVue.configs['flat/recommended'],
        ...pluginTailwind.configs['flat/recommended'],
        // ...pluginVue.configs['flat/vue2-recommended'], // Use this if you are using Vue.js 2.x.
        {
            rules: {
                "vue/multi-word-component-names": "off",
                "tailwindcss/no-custom-classname": "off"
                // override/add rules settings here, such as:
                // 'vue/no-unused-vars': 'error'
            },
            languageOptions: {
                sourceType: 'module',
                globals: {
                    ...globals.browser
                }
            }
        }

    ]
    // Your custom configs here
)
