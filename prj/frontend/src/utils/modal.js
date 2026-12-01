import {ElMessageBox} from 'element-plus'

const options = {closeOnClickModal: false, closeOnPressEscape: false}

export const modal = {
  confirm(message, title, settings) {
    return ElMessageBox.confirm(message, title, {...settings, ...options})
  },
  prompt(message, title, settings) {
    return ElMessageBox.prompt(message, title, {...settings, ...options})
  }
}
