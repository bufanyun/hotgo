<template>
  <div>
    <n-drawer v-model:show="showModal" :width="dialogWidth">
      <n-drawer-content closable :title="data.id ? '登录日志详情 ID：' + data.id : '登录日志详情'">
        <n-spin :show="loading" description="请稍候...">
          <n-card :bordered="false" size="small" :segmented="{ content: true }">
            <n-descriptions
              label-placement="left"
              class="py-2"
              :column="settingStore.isMobile ? 1 : 3"
            >
              <n-descriptions-item label="用户名">{{ data.username }}</n-descriptions-item>
              <n-descriptions-item label="请求方式">{{ data.method }}</n-descriptions-item>
              <n-descriptions-item label="请求地址">{{ data.url }}</n-descriptions-item>
              <n-descriptions-item label="登录IP">{{ data.loginIp }}</n-descriptions-item>
              <n-descriptions-item label="IP归属地">{{ data.cityLabel }}</n-descriptions-item>
              <n-descriptions-item label="链路ID">{{ data.reqId }}</n-descriptions-item>
              <n-descriptions-item label="登录时间">{{ data.loginAt }}</n-descriptions-item>
              <n-descriptions-item label="错误码">{{ data.errorCode }}</n-descriptions-item>
              <n-descriptions-item label="提示信息">{{
                data.errMsg || (data.status === 1 ? '登录成功' : '--')
              }}</n-descriptions-item>
            </n-descriptions>
          </n-card>
          <n-card :bordered="false" size="small" :segmented="{ content: true }" title="访问代理">
            {{ data.userAgent }}
          </n-card>
          <n-card :bordered="false" size="small" :segmented="{ content: true }" title="请求头">
            <JsonViewer
              :value="data.headerData"
              :expand-depth="5"
              copyable
              boxed
              sort
              class="json-width"
            />
          </n-card>
          <n-card :bordered="false" size="small" :segmented="{ content: true }" title="POST参数">
            <JsonViewer
              :value="data.postData"
              :expand-depth="5"
              copyable
              boxed
              sort
              class="json-width"
            />
          </n-card>
          <n-card :bordered="false" size="small" :segmented="{ content: true }" title="响应数据">
            <JsonViewer
              :value="data.response"
              :expand-depth="5"
              copyable
              boxed
              sort
              class="json-width"
            />
          </n-card>
        </n-spin>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { computed, ref } from 'vue';
  import { JsonViewer } from 'vue3-json-viewer';
  import 'vue3-json-viewer/dist/vue3-json-viewer.css';
  import { useMessage } from 'naive-ui';
  import { View } from '@/api/loginLog';
  import { adaModalWidth } from '@/utils/hotgo';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';

  const message = useMessage();
  const settingStore = useProjectSettingStore();
  const showModal = ref(false);
  const loading = ref(false);
  const data = ref<Record<string, any>>({});
  const dialogWidth = computed(() => adaModalWidth(1280));

  function openModal(id: number) {
    if (!id) {
      message.error('日志ID不正确，请检查！');
      return;
    }
    loading.value = true;
    showModal.value = true;
    View({ id })
      .then((res) => {
        data.value = res || {};
      })
      .finally(() => {
        loading.value = false;
      });
  }

  defineExpose({
    openModal,
  });
</script>

<style lang="less" scoped>
  ::v-deep(.json-width) {
    width: 100%;
    min-width: 3.125rem;
  }
</style>
