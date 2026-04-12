# autoReply 功能
该功能为自动回复功能的描述
## UI 功能
此部分描述前端 页面和对应的后端接口功能
### 列表查询 功能
点击菜单，显示一个列表页，查询条件有SxFy,  Engine，用户（下拉框）， 操作按钮有查询和新增
列表页，分页查询，展示有序号， SXFy, Engine, 回复内容， 操作栏有三个按钮Copy, Edit, Delete, 均为 图标n按钮
###  新增/编辑 AutoReply
1.  为弹框展示，弹框标题根据新增或者编辑功能变化
2.  弹框表单有， SxFy（输入框，必填）， Match （输入框，可选条件 ），Engine （下拉框，为当前可用的engine），Variables（输入框，可选），SML （树形下拉框，支持筛选）， SML Tempalate（文本框，显示选择的SML内容，）， Reply（文本框）
3.  操作按钮，保存，取消
4.  表单项特殊说明，Match：提示文案为“index1, index2.... = Value, 多个条件用;分割"， Variables ：提示文案为“index1, index2 ...> Variables =  index1, index2, 多个条件用;分割"。SML Tempalate 字段仅根据SML 的值做显示，不做保存。
##  通信功能
当engine受到Secs报文时，应检查该engien收到的消息SxFy在AutoReply 表中是否存在， 如存在，则进行进行自动回复功能，
假设engine收到以下SML， 
     ```
     S6F11 W
        <L
            <U4 112>
            <U4 1429>
            <L
                <L
                    <U4 3001>
                    <L
                        <A "2025020715093421">
                        <U1 5>
                    >
                >
                <L
                    <U4 8701>
                    <L
                        <U1 1>
                    >
                >
                <L
                    <U4 8702>
                    <L
                        <A "PPME0009">
                    >
                >
            >
        >.
     ```
处理流程如下
1. 应检查该engien收到的消息SxFy在AutoReply 表中是否配置，如收到的消息为S6F11,  而S6F11 消息类型在该engine已配置则继续后续
2. 检查下Match中的条件是否满足， Matche的格式为index1, index2.... = Value,  index...在List中的下标， 例如1=1429, 判断 下标1的节点值是否等于1429, 判断对应节点的值是否等于PPME0009， atch设定了 1=1429,  既下标第一个节点的值为1429,则满足条件，进行后续流程
3. 如配置了Variables，则对Variable 复制， 例如配置了CarrierID=2,2,1,0, 则取PPME0009 为变量CarrierID的值
4. 替换Reply中的宏值， 如果没有配置Reply， 取SML字段做为要替换的源。 要替换的宏被{}包围，比如定义的Reply 为
   ```
   <L
    {CarrierID}
   >
   .
   ```
   则会回复
      ```
   <L
    PPME0009
   >
   .
   ```
      {CarrierID} 被上一步取到的值替换
## 测试
修改完成，在两个engine间通信，测试自动回复功能是否可用
