<template>
  <div>
    <n-drawer v-model:show="showModal" :width="dialogWidth">
      <n-drawer-content closable :title="data.id ? '日志详情 ID：' + data.id : '日志详情'">
        <n-spin :show="loading" description="请稍候...">
          <n-card :bordered="false" size="small" :segmented="{ content: true }">
            <n-descriptions
              label-placement="left"
              class="py-2"
              :column="settingStore.isMobile ? 1 : 3"
            >
              <n-descriptions-item label="请求方式">{{ data.method }}</n-descriptions-item>
              <n-descriptions-item>
                <template #label>请求地址</template>
                {{ data.url }}
              </n-descriptions-item>
              <n-descriptions-item label="接口名称"
                >{{ data.tags }} / {{ data.summary }}</n-descriptions-item
              >
              <n-descriptions-item label="访问IP">{{ data.ip }}</n-descriptions-item>
              <n-descriptions-item label="IP归属地">{{ data.cityLabel }}</n-descriptions-item>
              <n-descriptions-item label="链路ID">{{ data.reqId }}</n-descriptions-item>
              <n-descriptions-item label="请求耗时">{{ data.takeUpTime }} ms</n-descriptions-item>
              <n-descriptions-item label="响应时间">{{
                data.timestamp > 0 ? timestampToTime(data.timestamp) : '--'
              }}</n-descriptions-item>
              <n-descriptions-item label="访问时间">{{ data.createdAt }}</n-descriptions-item>
            </n-descriptions>
          </n-card>
          <n-card :bordered="false" size="small" :segmented="{ content: true }" title="访问代理">
            {{ data.userAgent }}
          </n-card>
          <n-card :bordered="false" size="small" :segmented="{ content: true }" title="报错信息">
            <n-descriptions label-placement="left" class="py-2">
              <n-descriptions-item label="错误状态码"> {{ data.errorCode }} </n-descriptions-item>
              <n-descriptions-item label="错误提示">
                <n-tag type="error"> {{ data.errorMsg }} </n-tag>
              </n-descriptions-item>
            </n-descriptions>
          </n-card>

          <n-card :bordered="false" size="small" :segmented="{ content: true }" title="堆栈打印">
            <JsonViewer
              :value="data.errorData"
              :expand-depth="5"
              copyable
              boxed
              sort
              class="json-width"
            />
          </n-card>

          <n-card
            :bordered="false"
            size="small"
            :segmented="{ content: true }"
            title="Header请求头"
          >
            <JsonViewer
              :value="data.headerData"
              :expand-depth="5"
              copyable
              boxed
              sort
              class="json-width"
            />
          </n-card>

          <n-card :bordered="false" size="small" :segmented="{ content: true }" title="GET参数">
            <JsonViewer
              :value="data.getData"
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
  import { View } from '@/api/log/log';
  import { timestampToTime } from '@/utils/dateUtil';
  import { adaModalWidth } from '@/utils/hotgo';
  import { State } from '@/views/log/log/model';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';

  const message = useMessage();
  const settingStore = useProjectSettingStore();
  const showModal = ref(false);
  const loading = ref(false);
  const data = ref<State>(new State());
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
        data.value = res as unknown as State;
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
